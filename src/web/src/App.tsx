import { useEffect, useState } from 'react';
import { decryptPayload, encryptPayload, roomHashHex } from './lib/crypto';
import { isRelayConfigured, supabase } from './lib/supabase';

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

export default function App() {
  const [secret, setSecret] = useState('airbridge-demo-room-2026');
  const [deviceName, setDeviceName] = useState('Web-Companion');
  const [roomHash, setRoomHash] = useState('');
  const [connected, setConnected] = useState(false);
  const [clipText, setClipText] = useState('');
  const [drops, setDrops] = useState<DropRow[]>([]);
  const [status, setStatus] = useState('Enter pairing passphrase and join room.');

  useEffect(() => {
    roomHashHex(secret).then(setRoomHash);
  }, [secret]);

  async function joinRoom() {
    if (!secret.trim()) return;
    const hash = await roomHashHex(secret);
    setRoomHash(hash);

    if (!supabase) {
      setConnected(true);
      setStatus('Local WebCrypto mode active (configure Supabase env vars for cross-network relay).');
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
    setStatus(`Joined E2EE room ${hash.slice(0, 12)}...`);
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
    setStatus('Encrypted & pushed to Supabase Realtime relay.');
  }

  return (
    <main className="shell">
      <header className="header">
        <div>
          <h1 style={{ margin: 0, fontSize: 28 }}>AirBridge</h1>
          <p className="muted" style={{ margin: '4px 0 0' }}>
            Zero-Bloat Windows ↔ Android Universal Clipboard &amp; File Bridge
          </p>
        </div>
        <span className="badge">
          {isRelayConfigured ? 'Supabase E2EE Relay Connected' : 'Local WebCrypto Mode'}
        </span>
      </header>

      <section className="grid">
        <div className="card">
          <h2>1. Zero-Knowledge Pairing</h2>
          <p className="muted">
            Your passphrase derives an AES-256-GCM key locally via HKDF-SHA256. Only the SHA-256 room hash leaves this browser.
          </p>
          <label className="muted" htmlFor="device">Device Name</label>
          <input id="device" value={deviceName} onChange={(e) => setDeviceName(e.target.value)} />
          <label className="muted" htmlFor="secret">Shared Pairing Secret</label>
          <input id="secret" type="password" value={secret} onChange={(e) => setSecret(e.target.value)} />
          <p className="mono muted" style={{ marginTop: 10 }}>
            Room Hash: {roomHash ? `${roomHash.slice(0, 20)}...` : '...'}
          </p>
          <div className="row">
            <button onClick={joinRoom}>{connected ? 'Refresh Room' : 'Connect Encrypted Room'}</button>
            <button onClick={() => setSecret(`ab-${Math.random().toString(36).slice(2, 10)}`)}>Generate Secret</button>
          </div>
          <p className="muted" role="status" aria-live="polite" style={{ marginTop: 10 }}>{status}</p>
        </div>

        <div className="card">
          <h2>2. Push Encrypted Clipboard</h2>
          <p className="muted">
            Paste text, links, or snippets to broadcast to Windows Tray &amp; Android Quick Tile peers.
          </p>
          <textarea
            rows={5}
            placeholder="Paste text or URL to bridge..."
            value={clipText}
            onChange={(e) => setClipText(e.target.value)}
          />
          <div className="row">
            <button onClick={pushClipboard}>Encrypt &amp; Bridge Now</button>
          </div>
        </div>
      </section>

      <section className="card" style={{ marginTop: 18 }}>
        <h2>3. Live Decrypted Clipboard Feed</h2>
        {drops.length === 0 ? (
          <p className="muted">No synced items yet. Connect a room and push a snippet.</p>
        ) : (
          drops.map((d) => (
            <div className="drop-item" key={d.id}>
              <div style={{ display: 'flex', justifyContent: 'space-between', gap: 12 }}>
                <span className="mono" style={{ color: '#38bdf8' }}>
                  {d.sender_name} ({d.sender_platform})
                </span>
                <button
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
      </section>

      <section className="stats">
        <div className="stat-box">
          <div className="muted">Windows Daemon</div>
          <strong>Go Win32 Tray (~10 MB RAM)</strong>
        </div>
        <div className="stat-box">
          <div className="muted">Android Client</div>
          <strong>Native Kotlin + Quick Tile</strong>
        </div>
        <div className="stat-box">
          <div className="muted">Transport Security</div>
          <strong>AES-256-GCM + HKDF-SHA256</strong>
        </div>
        <div className="stat-box">
          <div className="muted">Author</div>
          <strong>Nitin Singh</strong>
        </div>
      </section>
    </main>
  );
}
