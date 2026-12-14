# Security Policy

## Zero-Trust Guarantees
- **Local-First Encryption:** All LAN packets and optional Supabase relay payloads are encrypted client-side with **AES-256-GCM** using keys derived via **HKDF-SHA256**.
- **No Plaintext Cloud Storage:** Pairing secrets never leave the device; only `SHA-256(secret)` room identifiers and authenticated ciphertext are stored when the optional relay is enabled.
- **Path Traversal Protection:** Incoming files are strictly jailed inside the user's `Downloads/AirBridge` folder.
- **Loopback Isolation:** Local HTTP status/control endpoints bind exclusively to `127.0.0.1`.

## Reporting a Vulnerability
Please report security issues privately via GitHub Security Advisories at `https://github.com/codenitinsingh/airbridge/security`.
