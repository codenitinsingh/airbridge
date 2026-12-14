# AirBridge — System Architecture & R&D Blueprint

> Researched, Architected & Built by Nitin Singh (`rnd-agent`)

## 1. Zero-Bloat Tech Stack & Resource Budget
| Layer | Technology | Binary / Bundle | Idle RAM | Why Chosen |
| :--- | :--- | :--- | :--- | :--- |
| **Windows Daemon & Tray** | Go 1.24 + Win32 syscalls (`golang.org/x/sys/windows`) | ~8–12 MB static `.exe` | ~8–14 MB | Zero Electron, zero CGO, native clipboard hook (`AddClipboardFormatListener`) + `Shell_NotifyIconW` |
| **Android App** | Native Kotlin + Material 3 + Coroutines | ~3–5 MB `.apk` | ~18–25 MB | Direct access to `NsdManager`, `BluetoothGatt`, `MediaStore`, `TileService`, and `ClipboardManager` |
| **Web Companion & E2EE Relay** | Vite + React + TypeScript + Tailwind + WebCrypto | < 180 KB gzipped | Browser tab | Deployed on Vercel; client-side AES-256-GCM before touching Supabase |
| **Optional Cross-Network Relay** | Supabase Postgres + Realtime | 0 MB local RAM | Managed | Zero-knowledge ciphertext-only bridge when LAN mDNS is unavailable |

---

## 2. Transport & Discovery Protocol
1. **Primary Transport — Local Wi-Fi LAN (`_airbridge._tcp.local`):**
   - Windows daemon and Android app advertise and browse `_airbridge._tcp.local` via mDNS / `NsdManager` on port `47777`.
   - Connection upgrades to **TLS / AES-256-GCM** framed packets (`MAGIC(4B) | VERSION(1B) | TYPE(1B) | IV(12B) | LEN(4B) | CIPHERTEXT | TAG(16B)`).
   - Pairing uses a **6-digit SAS / QR pairing token** + HKDF-SHA256 key derivation (`room_key = HKDF(token, "airbridge-v1")`).
2. **Fallback 1 — Bluetooth BLE / RFCOMM SPP:**
   - When AP Isolation or captive Wi-Fi blocks mDNS multicast, Android advertises BLE GATT Service UUID `7A6F0001-9B1E-4C2D-8A11-414952425249` with its LAN IP/port or opens an RFCOMM SPP channel (`00001101-0000-1000-8000-00805F9B34FB`) for small text/clipboard frames.
3. **Fallback 2 — Zero-Knowledge Supabase Relay:**
   - Devices derive `room_hash = SHA256(pairing_token)` and `aes_key = HKDF-SHA256(pairing_token)`.
   - Only `room_hash` and `AES-256-GCM(plaintext)` are sent to Supabase `encrypted_drops`; Supabase never sees plaintext or the pairing token.

---

## 3. Solving Android 10+ Background Clipboard Restrictions
Android 10 (API 29+) blocks background apps from reading `ClipboardManager.getPrimaryClip()` unless the app currently holds input focus or is the default IME. AirBridge solves this cleanly with a **3-tier zero-root strategy**:
1. **Tier 1 — Quick Settings Tile (`QuickSyncTileService`) + Focus Trampoline:** Tapping the AirBridge Quick Settings tile launches a transparent 1×1 `ClipboardTrampolineActivity` for < 120 ms, gains window focus, reads the clipboard, encrypts & pushes to Windows, and finishes immediately.
2. **Tier 2 — Persistent Foreground Notification Action:** A silent foreground service (`ClipboardSyncService`) maintains the LAN socket and shows a "Push Clipboard to PC" notification action button.
3. **Tier 3 — Native Share Sheet & Screenshot Observer:** `ShareReceiverActivity` (`ACTION_SEND` / `ACTION_SEND_MULTIPLE`) handles instant text/file/screenshot sharing, while a `MediaStore.Images` `ContentObserver` detects new screenshots automatically for 1-tap or auto-push.
4. *(Optional Power-User Mode)*: Granting `android.permission.READ_LOGS` via `adb shell pm grant` enables zero-tap background clipboard reads when the user opts in.

---

## 4. End-to-End Architecture Diagram
```mermaid
flowchart TD
    W["Windows Daemon (Go + Win32 Tray)"] <-->|"mDNS + AES-256-GCM TCP :47777"| A["Android App (Kotlin + NsdManager)"]
    W <-.->|"BLE GATT / RFCOMM Fallback"| A
    W <-->|"Optional E2EE Ciphertext (TLS)"| S[("Supabase Postgres + Realtime")]
    A <-->|"Optional E2EE Ciphertext (TLS)"| S
    V["Vercel Web Companion (WebCrypto AES-256-GCM)"] <-->|"Optional E2EE Ciphertext"| S
```
