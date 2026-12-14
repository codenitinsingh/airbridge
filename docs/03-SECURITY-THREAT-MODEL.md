# 03 — Security Threat Model (STRIDE & Zero-Trust Controls)

| Threat | Vector | Mitigation |
| :--- | :--- | :--- |
| **Spoofing** | Rogue LAN device joins `_airbridge._tcp.local` | Mutual pairing token + HKDF-SHA256 derived AES-256-GCM key; packets failing GCM tag verification are dropped immediately |
| **Tampering** | MITM modifies clipboard text or file chunks | Authenticated encryption (AES-256-GCM) + per-file SHA-256 digest verification |
| **Repudiation / Replay** | Replaying captured LAN frames | Unique random 96-bit (12-byte) CSPRNG nonce per frame + monotonic sequence/timestamp validation |
| **Information Disclosure** | Supabase/Relay reads user clipboard | Zero-Knowledge E2EE: `room_hash = SHA256(token)` and `AES-256-GCM` encryption happen strictly on-device; Supabase only stores ciphertext |
| **Path Traversal** | Malicious filename (`../../Windows/System32/evil.exe`) | `filepath.Base` + `filepath.Clean` + strict `filepath.Rel` jail check confined to `~/Downloads/AirBridge` |
| **Local Port Exposure** | External LAN scan hits local control API | Daemon HTTP control API binds strictly to `127.0.0.1` only |
