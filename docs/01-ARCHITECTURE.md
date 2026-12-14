# 01 — System Architecture & Data Flow

## Mindmap
```mermaid
mindmap
  root((AirBridge))
    Windows Daemon (Go)
      Win32 Clipboard Listener
      System Tray UI
      mDNS Advertiser & Browser
      AES-256-GCM Frame Engine
      Local Control API 127.0.0.1
    Android App (Kotlin)
      NsdManager LAN Discovery
      BLE GATT / RFCOMM Fallback
      Quick Settings Tile Trampoline
      Share Sheet & Screenshot Observer
    Web Companion (Vercel + Vite)
      WebCrypto AES-256-GCM
      Pairing QR & Room Generator
      Supabase Realtime Feed
```

## Sequence Flow (Clipboard Sync)
```mermaid
sequenceDiagram
    participant Win as Windows Clipboard
    participant Daemon as Go Daemon (:47777)
    participant Crypto as AES-256-GCM Engine
    participant Peer as Android / Web Peer
    Win->>Daemon: WM_CLIPBOARDUPDATE
    Daemon->>Daemon: SHA-256 Loop Guard Check
    Daemon->>Crypto: Encrypt(CLIP_TEXT, 12B IV)
    Crypto->>Peer: Send Framed Packet (LAN or Relay)
    Peer->>Peer: Decrypt & Apply to Clipboard
```
