const enc = new TextEncoder();
const dec = new TextDecoder();

function toBase64(bytes: Uint8Array): string {
  let bin = '';
  for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
  return btoa(bin);
}

function fromBase64(b64: string): Uint8Array {
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

export async function roomHashHex(secret: string): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', enc.encode(`airbridge-room-v1:${secret}`));
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

export async function deriveAesKey(secret: string): Promise<CryptoKey> {
  const saltKey = await crypto.subtle.importKey(
    'raw',
    enc.encode('airbridge-salt-v1'),
    { name: 'HMAC', hash: 'SHA-256' },
    false,
    ['sign']
  );
  const prk = await crypto.subtle.sign('HMAC', saltKey, enc.encode(secret));
  const prkKey = await crypto.subtle.importKey(
    'raw',
    prk,
    { name: 'HMAC', hash: 'SHA-256' },
    false,
    ['sign']
  );
  const info = new Uint8Array([...enc.encode('airbridge-aes256gcm-key-v1'), 0x01]);
  const rawAes = await crypto.subtle.sign('HMAC', prkKey, info);
  return crypto.subtle.importKey('raw', rawAes, { name: 'AES-GCM' }, false, ['encrypt', 'decrypt']);
}

export async function encryptPayload(
  secret: string,
  plaintext: string
): Promise<{ ciphertext_b64: string; iv_b64: string; sha256: string }> {
  const key = await deriveAesKey(secret);
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const plainBytes = enc.encode(plaintext);
  const cipherBuf = await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, key, plainBytes);
  const hashBuf = await crypto.subtle.digest('SHA-256', plainBytes);
  const sha256 = Array.from(new Uint8Array(hashBuf))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
  return {
    ciphertext_b64: toBase64(new Uint8Array(cipherBuf)),
    iv_b64: toBase64(iv),
    sha256,
  };
}

export async function decryptPayload(
  secret: string,
  ciphertext_b64: string,
  iv_b64: string
): Promise<string> {
  const key = await deriveAesKey(secret);
  const iv = fromBase64(iv_b64);
  const cipherBytes = fromBase64(ciphertext_b64);
  const plainBuf = await crypto.subtle.decrypt(
    { name: 'AES-GCM', iv: iv.buffer as ArrayBuffer },
    key,
    cipherBytes.buffer as ArrayBuffer
  );
  return dec.decode(plainBuf);
}
