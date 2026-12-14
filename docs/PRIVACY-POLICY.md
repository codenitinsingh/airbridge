# Privacy Policy — AirBridge

**Effective Date:** December 14, 2026  
**Founder & Publisher:** Nitin Singh  
**Official Website:** https://airbridge-murex.vercel.app  
**Source Repository:** https://github.com/codenitinsingh/airbridge

---

## 1. Executive Privacy Commitment
AirBridge is engineered from the ground up as a **100% local-first, zero-cloud, zero-telemetry** ecosystem bridge between Windows and Android. Your clipboard text, screenshots, and files are yours alone.

## 2. Local-First Data Processing & Encryption
- **Zero Server Involvement on LAN/BLE:** When bridging between your Windows PC and Android device over Local Wi-Fi (LAN multicast + TCP `:47777`) or Bluetooth (BLE/RFCOMM fallback), no data ever touches external servers.
- **AES-256-GCM Encryption:** All payloads are encrypted on-device with **AES-256-GCM** using 256-bit keys derived locally via **HKDF-SHA256** from your private pairing secret, paired with a fresh CSPRNG 96-bit nonce per frame.
- **Loopback Control Isolation:** The Windows daemon's local companion API binds strictly to `127.0.0.1:47778`.

## 3. Zero Tracking, Zero Ads, Zero Telemetry
AirBridge collects **zero**:
- Personal identifiers, emails, or account profiles
- Advertising IDs, analytics cookies, or crash telemetry
- Plaintext clipboard history or filenames on any remote server

## 4. Optional Web Companion Relay (Supabase)
If you choose to use the optional cross-network Web Companion at `https://airbridge-murex.vercel.app`:
- Your browser encrypts text via **WebCrypto AES-256-GCM** before sending anything over HTTPS.
- Only `SHA-256(pairing_secret)` (a one-way room hash) and authenticated ciphertext are stored temporarily in Supabase Postgres. Neither AirBridge nor Supabase can read your content.

## 5. Contact
For privacy or security inquiries, contact **Nitin Singh** via GitHub Security Advisories at `https://github.com/codenitinsingh/airbridge/security`.
