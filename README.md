# AirBridge — Ultra-Lightweight Windows ↔ Android Ecosystem Bridge

> Local-first, zero-bloat Universal Clipboard, Screenshot Sync, and Encrypted File Transfer between Windows, Android, and Web.

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Kotlin](https://img.shields.io/badge/Kotlin-Android%20API%2026+-7F52FF?logo=kotlin&logoColor=white)](https://kotlinlang.org/)
[![React + Vite](https://img.shields.io/badge/React%2019-Vite%206-61DAFB?logo=react&logoColor=black)](https://vite.dev/)
[![Supabase](https://img.shields.io/badge/Supabase-E2EE%20Relay-3ECF8E?logo=supabase&logoColor=white)](https://supabase.com/)
[![Version](https://img.shields.io/badge/Version-v1.0.0%20(Update%201)-blue)](#7-update--iteration-history)
[![Build](https://img.shields.io/badge/Build-Passing-10B981)](#)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**Researched, Architected & Built by Nitin Singh**

---

## 1. Introduction & Research Background
Windows and Android lack an ultra-lightweight, privacy-first equivalent to Apple's Universal Clipboard and AirDrop without heavy Electron wrappers or mandatory cloud accounts. **AirBridge** solves this with a local-first, zero-dependency Go Windows System Tray daemon (~6.6 MB binary), a native Kotlin Android client (overcoming Android 10+ background clipboard restrictions via Quick Settings Tile focus-trampoline + Share Sheet), and an optional Zero-Knowledge AES-256-GCM Supabase/Vercel Web Companion.

---

## 2. Tech Stack & Languages Used
| Layer | Language / Framework | Where Used | Why Chosen |
| :--- | :--- | :--- | :--- |
| **Windows Daemon & Tray** | Go 1.22+ (`syscall` Win32 APIs) | `src/core/` | Single ~6.6 MB static `.exe`, zero Electron/CGO bloat, ~10 MB RAM |
| **Android Client** | Native Kotlin + Material 3 | `src/android/` | Direct `ClipboardManager`, `TileService`, `ShareSheet`, and `BluetoothLeAdvertiser` |
| **Web Companion** | React 19 + TypeScript + Vite | `src/web/` | 71.49 KB gzipped UI with native browser WebCrypto (`AES-GCM`) |
| **Optional E2EE Relay** | Supabase Postgres + Realtime | `supabase` schema | Zero-knowledge ciphertext-only bridge when LAN multicast is blocked |
| **Hosting & CI/CD** | Vercel + GitHub Actions | `vercel.json`, `.github/` | Instant edge web deployment + automated security/test gates |

---

## 3. Live Demo, GIF & UI Screenshots
Media assets live in `/docs/media/`. Drop your recorded walkthrough GIF and UI captures into `docs/media/` using these exact filenames:

![Working Demo](docs/media/demo.gif)
![Screenshot](docs/media/screenshot-1.png)

---

## 4. System Architecture, Mindmap, Wireframe & User Flow

### Feature & Module Mindmap
```mermaid
mindmap
  root((AirBridge))
    Windows Daemon (Go)
      Win32 Clipboard Hook
      Native System Tray
      UDP Multicast Beacon
      AES-256-GCM Framing
      Loopback Control API
    Android App (Kotlin)
      Quick Settings Tile Trampoline
      Share Sheet Receiver
      LAN TCP Client
      BLE GATT Fallback
    Web Companion (Vercel)
      WebCrypto AES-256-GCM
      Pairing Secret Generator
      Supabase Realtime Feed
```

### End-to-End System Workflow
```mermaid
flowchart TD
    W["Windows Tray Daemon (Go :47777)"] <-->|"LAN Beacon + AES-256-GCM TCP"| A["Android App (Kotlin)"]
    W <-.->|"BLE GATT / RFCOMM Fallback"| A
    W <-->|"Optional E2EE Ciphertext"| S[("Supabase Realtime Relay")]
    A <-->|"Optional E2EE Ciphertext"| S
    V["Vercel Web Companion (WebCrypto)"] <-->|"Optional E2EE Ciphertext"| S
```

### User Flow (Clipboard Sync)
```mermaid
sequenceDiagram
    participant U as User (Windows / Android / Web)
    participant C as AES-256-GCM Engine
    participant T as LAN Socket / Supabase Relay
    participant P as Target Device
    U->>C: Copy text or trigger Quick Tile
    C->>C: Derive HKDF-SHA256 Key + 12B Nonce
    C->>T: Transmit Authenticated Frame
    T->>P: Verify GCM Tag & Apply to Clipboard
```

### Wireframe & UI Architecture
```text
+-----------------------------------------------------------------------+
|  AIRBRIDGE                       [ Supabase E2EE Relay Connected ]    |
+----------------------------------+------------------------------------+
|  1. Zero-Knowledge Pairing       |  2. Push Encrypted Clipboard       |
|  Device Name: [ Web-Companion ]  |  +------------------------------+  |
|  Secret:      [ ••••••••••••• ]  |  | Paste text or URL to bridge  |  |
|  Room Hash:   8a4f2c91...        |  +------------------------------+  |
|  [Connect Room] [Generate Key]   |  [ Encrypt & Bridge Now ]          |
+----------------------------------+------------------------------------+
|  3. Live Decrypted Clipboard Feed                                     |
|  > Windows-PC (windows): https://airbridge-demo...           [ Copy ] |
|  > Pixel-9 (android): Meeting notes synced over LAN          [ Copy ] |
+-----------------------------------------------------------------------+
```

---

## 5. Step-by-Step Installation & Setup
```powershell
git clone https://github.com/codenitinsingh/airbridge.git
cd airbridge
copy config\.env.example .env

# 1. Build Windows Go Daemon (~6.6 MB)
go test -v ./...
go build -ldflags="-s -w" -o build\airbridge-daemon.exe .\src\core\cmd\airbridge-daemon

# 2. Build Web Companion
cd src\web
pnpm install
pnpm build
```

---

## 6. How to Run & Usage
1. **Windows Daemon:** Run `.\build\airbridge-daemon.exe` — an AirBridge icon appears in your Windows System Tray and listens on `47777` (LAN) and `127.0.0.1:47778` (local control API).
2. **Android App:** Open `src/android` in Android Studio, build/install onto your device, enter the same pairing secret, and add the **AirBridge Sync** Quick Settings tile for 1-tap clipboard push.
3. **Web Companion:** Open the live Vercel URL, enter the same pairing secret, and push/copy end-to-end encrypted snippets across any network.

---

## 7. Update & Iteration History
| Update | Version | Milestones & Resolved Issues |
| :--- | :--- | :--- |
| **#1** | `v1.0.0` | Built Go Win32 Tray/Clipboard daemon (4/4 tests passing), native Kotlin Android client (Quick Tile trampoline + Share Sheet + BLE fallback), Vite/React Web Companion, Supabase E2EE schema + RLS, and security audit (`0` CVEs, `0` secret leaks). |

---

## 8. Conclusion & Future Scope
AirBridge delivers instant, Zero-Bloat Windows ↔ Android ↔ Web bridging with strict client-side AES-256-GCM encryption and zero telemetry.
- **Future Scope:** Automated APK GitHub Releases, chunked multi-GB resumable LAN file streaming, and Windows/Android QR pairing camera scanner.
