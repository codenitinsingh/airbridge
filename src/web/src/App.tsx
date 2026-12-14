import { useEffect, useState } from 'react';
import { decryptPayload, encryptPayload, roomHashHex } from './lib/crypto';
import { isRelayConfigured, supabase } from './lib/supabase';

const WIN_URL = 'https://github.com/codenitinsingh/airbridge/releases/latest/download/AirBridge-Windows-x64.exe';
const APK_URL = 'https://github.com/codenitinsingh/airbridge/releases/latest/download/AirBridge.apk';
const REPO_URL = 'https://github.com/codenitinsingh/airbridge';

interface DropRow {
  id: string;
  sender_name: string;
  sender_platform: string;
  drop_type: string;
  ciphertext_b64: string;
  iv_b64: string;
  created_at: string;
  plaintext?: string;
}

type RoutePath = '/' | '/privacy-policy' | '/terms-of-service';

function normalizePath(p: string): RoutePath {
  if (p === '/privacy-policy') return '/privacy-policy';
  if (p === '/terms-of-service') return '/terms-of-service';
  return '/';
}

export default function App() {
  const [route, setRoute] = useState<RoutePath>(() => normalizePath(window.location.pathname));
  const [secret, setSecret] = useState('airbridge-demo-room-2026');
  const [deviceName, setDeviceName] = useState('Web-Companion');
  const [roomHash, setRoomHash] = useState('');
  const [connected, setConnected] = useState(false);
  const [clipText, setClipText] = useState('');
  const [drops, setDrops] = useState<DropRow[]>([]);
  const [status, setStatus] = useState('Optional cross-network E2EE relay ready.');

  useEffect(() => {
    const onPop = () => setRoute(normalizePath(window.location.pathname));
    window.addEventListener('popstate', onPop);
    return () => window.removeEventListener('popstate', onPop);
  }, []);

  function navigate(target: RoutePath) {
    window.history.pushState({}, '', target);
    setRoute(target);
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  useEffect(() => {
    roomHashHex(secret).then(setRoomHash);
  }, [secret]);

  async function joinRoom() {
    if (!secret.trim()) return;
    const hash = await roomHashHex(secret);
    setRoomHash(hash);

    if (!supabase) {
      setConnected(true);
      setStatus('Local WebCrypto mode active.');
      return;
    }

    await supabase.from('pairing_rooms').upsert({ room_hash: hash, display_hint: 'AirBridge Room' });
    await supabase.from('devices').insert({
      room_hash: hash,
      device_name: deviceName,
      platform: 'web',
      public_key: 'e2ee-hkdf-v1',
    });

    const { data } = await supabase
      .from('encrypted_drops')
      .select('*')
      .eq('room_hash', hash)
      .order('created_at', { ascending: false })
      .limit(20);

    const decoded = await Promise.all(
      (data ?? []).map(async (row) => {
        try {
          const plaintext = await decryptPayload(secret, row.ciphertext_b64, row.iv_b64);
          return { ...row, plaintext };
        } catch {
          return { ...row, plaintext: '[Encrypted with different key]' };
        }
      })
    );
    setDrops(decoded);
    setConnected(true);
    setStatus(`Connected to zero-knowledge room ${hash.slice(0, 12)}...`);
  }

  useEffect(() => {
    const client = supabase;
    if (!client || !connected || !roomHash) return;
    const channel = client
      .channel(`room:${roomHash}`)
      .on(
        'postgres_changes',
        { event: 'INSERT', schema: 'public', table: 'encrypted_drops', filter: `room_hash=eq.${roomHash}` },
        async (payload) => {
          const row = payload.new as DropRow;
          let plaintext = '[Decrypt error]';
          try {
            plaintext = await decryptPayload(secret, row.ciphertext_b64, row.iv_b64);
          } catch {
            // Different pairing key
          }
          setDrops((prev) => [{ ...row, plaintext }, ...prev.slice(0, 19)]);
        }
      )
      .subscribe();

    return () => {
      client.removeChannel(channel);
    };
  }, [connected, roomHash, secret]);

  async function pushClipboard() {
    if (!clipText.trim()) return;
    const enc = await encryptPayload(secret, clipText);
    if (!supabase) {
      setDrops((prev) => [
        {
          id: crypto.randomUUID(),
          sender_name: deviceName,
          sender_platform: 'web',
          drop_type: 'clipboard_text',
          ciphertext_b64: enc.ciphertext_b64,
          iv_b64: enc.iv_b64,
          created_at: new Date().toISOString(),
          plaintext: clipText,
        },
        ...prev,
      ]);
      setClipText('');
      setStatus('Encrypted locally via WebCrypto AES-256-GCM.');
      return;
    }

    const { error } = await supabase.from('encrypted_drops').insert({
      room_hash: roomHash,
      sender_name: deviceName,
      sender_platform: 'web',
      drop_type: 'clipboard_text',
      ciphertext_b64: enc.ciphertext_b64,
      iv_b64: enc.iv_b64,
      sha256: enc.sha256,
    });
    if (error) {
      setStatus(`Relay error: ${error.message}`);
      return;
    }
    setClipText('');
    setStatus('Encrypted & beamed via Supabase Realtime.');
  }

  return (
    <>
      <nav className="nav">
        <button className="link-btn brand" onClick={() => navigate('/')}>
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <rect x="2" y="2" width="20" height="20" rx="6" stroke="#38BDF8" strokeWidth="1.8" />
            <path d="M7 14.5L12 8.5L17 14.5" stroke="#22C55E" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
            <circle cx="12" cy="15.5" r="1.4" fill="#38BDF8" />
          </svg>
          <span>AirBridge</span>
        </button>
        <div className="nav-links">
          <a href="#downloads" onClick={() => navigate('/')}>Downloads</a>
          <a href="#how-it-works" onClick={() => navigate('/')}>How It Works</a>
          <button className="link-btn" onClick={() => navigate('/privacy-policy')}>Privacy</button>
          <button className="link-btn" onClick={() => navigate('/terms-of-service')}>Terms</button>
          <a href={REPO_URL} target="_blank" rel="noreferrer">GitHub</a>
        </div>
      </nav>

      {route === '/privacy-policy' ? (
        <main className="container">
          <article className="card" style={{ maxWidth: 820, margin: '24px auto' }}>
            <h1>Privacy Policy</h1>
            <p className="muted">Effective Date: December 14, 2026 • Founder &amp; Publisher: Nitin Singh</p>
            <h3>1. Zero-Cloud, Local-First Architecture</h3>
            <p className="muted">
              AirBridge operates directly between your Windows PC and Android device over your local Wi-Fi network (LAN) or Bluetooth (BLE/RFCOMM). Your clipboard text, screenshots, and files are encrypted with AES-256-GCM using keys derived locally via HKDF-SHA256 from your private pairing secret.
            </p>
            <h3>2. Zero Tracking &amp; Zero Telemetry</h3>
            <p className="muted">
              AirBridge collects zero analytics, zero crash telemetry, zero advertising identifiers, and zero usage logs. The Windows daemon and Android client contain zero cloud SDKs.
            </p>
            <h3>3. Optional Web Companion Relay</h3>
            <p className="muted">
              If you opt into using the Web Companion over the internet, your browser encrypts payloads with WebCrypto AES-256-GCM before transmission. Only the SHA-256 hash of your pairing passphrase and authenticated ciphertext touch Supabase; plaintext never leaves your devices.
            </p>
            <div className="row">
              <button className="primary" onClick={() => navigate('/')}>Back to AirBridge Home</button>
            </div>
          </article>
        </main>
      ) : route === '/terms-of-service' ? (
        <main className="container">
          <article className="card" style={{ maxWidth: 820, margin: '24px auto' }}>
            <h1>Terms of Service &amp; EULA</h1>
            <p className="muted">Effective Date: December 14, 2026 • AirBridge by Nitin Singh</p>
            <h3>1. License Grant</h3>
            <p className="muted">
              AirBridge is open-source software licensed under the MIT License. You may download, install, and run the official Windows executable and Android APK for personal and commercial use free of charge.
            </p>
            <h3>2. Acceptable Use &amp; Responsibility</h3>
            <p className="muted">
              You are solely responsible for safeguarding your private pairing secret and ensuring you have authorization on any local network where AirBridge is used.
            </p>
            <h3>3. Disclaimer of Warranty</h3>
            <p className="muted">
              The software is provided &ldquo;AS IS&rdquo; without warranty of any kind, express or implied, as detailed in the repository MIT License.
            </p>
            <div className="row">
              <button className="primary" onClick={() => navigate('/')}>Back to AirBridge Home</button>
            </div>
          </article>
        </main>
      ) : (
        <main className="container">
          <section className="hero">
            <span className="pill">100% Local-First • Zero Cloud Required • AES-256-GCM</span>
            <h1>Universal Clipboard &amp; AirDrop between Windows and Android.</h1>
            <p>
              Copy on your Windows PC, paste on Android. Snap a screenshot on your phone, drop it straight onto your desktop. No Electron bloat, no accounts, pure LAN &amp; Bluetooth speed.
            </p>

            {/* Lightweight Pure CSS/SVG Animation */}
            <div className="beam-stage" aria-label="Visual demonstration of text, screenshot, and file syncing between Android and Windows">
              <div className="device-card">
                <svg width="36" height="36" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <rect x="6" y="2" width="12" height="20" rx="2.5" stroke="#22C55E" strokeWidth="1.7" />
                  <circle cx="12" cy="18.5" r="0.9" fill="#22C55E" />
                </svg>
                <span className="device-label">Android Phone</span>
                <span className="device-sub">Quick Tile &amp; Share Sheet</span>
              </div>

              <div className="beam-track">
                <div className="beam-line">
                  <span className="packet">Text + Screenshot.png</span>
                  <span className="packet reverse">File + Clipboard</span>
                </div>
                <span className="mono muted" style={{ marginTop: 22 }}>AES-256-GCM • LAN / BLE</span>
              </div>

              <div className="device-card">
                <svg width="36" height="36" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <rect x="3" y="4" width="18" height="12" rx="2" stroke="#38BDF8" strokeWidth="1.7" />
                  <path d="M2 19H22" stroke="#38BDF8" strokeWidth="1.7" strokeLinecap="round" />
                </svg>
                <span className="device-label">Windows 11 / 10 PC</span>
                <span className="device-sub">~6.6 MB Tray Daemon</span>
              </div>
            </div>

            {/* Direct Download Hub */}
            <div id="downloads" className="download-hub">
              <div className="dl-card">
                <div>
                  <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>Windows 11 / 10 (64-bit)</h2>
                  <p className="muted" style={{ margin: 0 }}>
                    Silent System Tray binary built in Go. Zero installer bloat, ~10 MB RAM footprint.
                  </p>
                </div>
                <a className="dl-btn" href={WIN_URL} download>
                  Download for Windows (.exe)
                </a>
              </div>

              <div className="dl-card">
                <div>
                  <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>Android (Latest / 2027 Ready)</h2>
                  <p className="muted" style={{ margin: 0 }}>
                    Native Kotlin client with Quick Settings Tile, Share Sheet, and BLE fallback.
                  </p>
                </div>
                <div>
                  <a className="dl-btn android" href={APK_URL} download>
                    Download Official APK (.apk)
                  </a>
                  <p className="muted" style={{ margin: '8px 0 0', fontSize: 12 }}>
                    Enable &ldquo;Install unknown apps&rdquo; to install directly.
                  </p>
                </div>
              </div>
            </div>

            <div className="play-banner">
              <span className="play-badge">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <path d="M4 3.5L19.5 12L4 20.5V3.5Z" stroke="#22C55E" strokeWidth="1.8" strokeLinejoin="round" />
                </svg>
                Google Play — Coming Soon
              </span>
              <span>Not on Google Play Store yet—download the official verified APK &amp; Windows installer directly above.</span>
            </div>
          </section>

          {/* 3-Step Guide */}
          <section id="how-it-works" className="section">
            <h2 className="section-title">How It Works in 3 Steps</h2>
            <p className="section-sub">Set up once in under 60 seconds—works 100% offline on your own Wi-Fi or Bluetooth.</p>
            <div className="steps-grid">
              <div className="step-card">
                <span className="step-num">1</span>
                <h3 style={{ margin: '0 0 8px', fontSize: 16 }}>Download on PC &amp; Phone</h3>
                <p className="muted" style={{ margin: 0 }}>
                  Run <code>AirBridge-Windows-x64.exe</code> on Windows and install <code>AirBridge.apk</code> on Android.
                </p>
              </div>
              <div className="step-card">
                <span className="step-num">2</span>
                <h3 style={{ margin: '0 0 8px', fontSize: 16 }}>Connect on Wi-Fi or Bluetooth</h3>
                <p className="muted" style={{ margin: 0 }}>
                  Enter your private pairing secret on both devices. Local multicast discovers your PC automatically, with BLE fallback.
                </p>
              </div>
              <div className="step-card">
                <span className="step-num">3</span>
                <h3 style={{ margin: '0 0 8px', fontSize: 16 }}>Copy, Screenshot, or Share</h3>
                <p className="muted" style={{ margin: 0 }}>
                  Copy text or screenshots on Windows, or tap the Android Quick Tile / Share Sheet to beam files instantly.
                </p>
              </div>
            </div>
          </section>

          {/* Optional Cross-Network Web Companion */}
          <section className="section">
            <h2 className="section-title">Optional Web Companion Relay</h2>
            <p className="section-sub">
              {isRelayConfigured
                ? 'Zero-Knowledge Supabase E2EE Relay active for cross-network browser drops.'
                : 'Local WebCrypto AES-256-GCM Sandbox active.'}
            </p>
            <div className="relay-grid">
              <div className="card">
                <h3 style={{ margin: '0 0 8px', fontSize: 16 }}>1. Zero-Knowledge Pairing</h3>
                <label className="muted" htmlFor="device">Device Name</label>
                <input id="device" value={deviceName} onChange={(e) => setDeviceName(e.target.value)} />
                <label className="muted" htmlFor="secret">Shared Pairing Secret</label>
                <input id="secret" type="password" value={secret} onChange={(e) => setSecret(e.target.value)} />
                <p className="mono muted" style={{ marginTop: 10 }}>
                  Room Hash: {roomHash ? `${roomHash.slice(0, 20)}...` : '...'}
                </p>
                <div className="row">
                  <button className="primary" onClick={joinRoom}>{connected ? 'Refresh Room' : 'Connect Encrypted Room'}</button>
                  <button className="primary" onClick={() => setSecret(`ab-${Math.random().toString(36).slice(2, 10)}`)}>Generate Key</button>
                </div>
                <p className="muted" role="status" aria-live="polite" style={{ marginTop: 10 }}>{status}</p>
              </div>

              <div className="card">
                <h3 style={{ margin: '0 0 8px', fontSize: 16 }}>2. Push Encrypted Clipboard</h3>
                <textarea
                  rows={5}
                  placeholder="Paste text or URL to encrypt and bridge..."
                  value={clipText}
                  onChange={(e) => setClipText(e.target.value)}
                />
                <div className="row">
                  <button className="primary" onClick={pushClipboard}>Encrypt &amp; Bridge Now</button>
                </div>
              </div>
            </div>

            <div className="card" style={{ marginTop: 16 }}>
              <h3 style={{ margin: '0 0 8px', fontSize: 16 }}>3. Live Decrypted Feed</h3>
              {drops.length === 0 ? (
                <p className="muted" style={{ margin: 0 }}>No synced items yet. Connect a room and push a snippet.</p>
              ) : (
                drops.map((d) => (
                  <div className="drop-item" key={d.id}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', gap: 12 }}>
                      <span className="mono" style={{ color: '#38bdf8' }}>
                        {d.sender_name} ({d.sender_platform})
                      </span>
                      <button
                        className="primary"
                        style={{ minHeight: 30, padding: '0 10px', fontSize: 12 }}
                        onClick={() => navigator.clipboard?.writeText(d.plaintext ?? '')}
                      >
                        Copy
                      </button>
                    </div>
                    <p style={{ margin: '8px 0 0', wordBreak: 'break-word' }}>{d.plaintext}</p>
                  </div>
                ))
              )}
            </div>
          </section>
        </main>
      )}

      <footer className="footer">
        <span>&copy; 2026 AirBridge • Researched, Architected &amp; Built by Nitin Singh</span>
        <div style={{ display: 'flex', gap: 16 }}>
          <button className="link-btn" onClick={() => navigate('/privacy-policy')}>Privacy Policy</button>
          <button className="link-btn" onClick={() => navigate('/terms-of-service')}>Terms of Service</button>
          <a href={REPO_URL} target="_blank" rel="noreferrer">Source Code (MIT)</a>
        </div>
      </footer>
    </>
  );
}
