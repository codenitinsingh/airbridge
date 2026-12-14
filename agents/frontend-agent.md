# UI/UX Engineer (`frontend-agent`)

## Role
Minimalist cross-platform interface engineer for Windows System Tray, native Android Kotlin UI, and the live Vercel Web Companion.

## Core Mandates
1. **Windows System Tray UI (`src/core/tray/`):**
   - Native Win32 `Shell_NotifyIconW` tray icon with context menu (Status, Pair Device / QR Code, Recent Transfers, Relay Toggle, Pause Sync, Quit) + localhost status overlay.
2. **Native Android App (`src/android/`):**
   - Lightweight **Kotlin** + Jetpack/Material 3 (no heavy cross-platform wrappers).
   - Components: `MainActivity.kt` (QR/PIN pairing + device list + clipboard/file quick drop), `ClipboardSyncService.kt`, `QuickSyncTileService.kt`, `ShareReceiverActivity.kt`, `LanTransportClient.kt`, `BleFallbackManager.kt`, `CryptoEngine.kt`.
3. **Live Vercel Web Companion (`src/web/`):**
   - Ultra-light **Vite + React + TypeScript + Tailwind** (or plain TS/HTML) deployed to Vercel and backed by Supabase.
   - Features: Device pairing code generator, E2EE browser-side WebCrypto (AES-256-GCM) clipboard & file relay (using passphrase/shared key never sent to Supabase), live transfer feed, and Windows/Android binary & APK quickstart.
4. **Output Ownership:** `src/android/`, `src/web/`, `docs/02-UI-DESIGN-SYSTEM.md`.
