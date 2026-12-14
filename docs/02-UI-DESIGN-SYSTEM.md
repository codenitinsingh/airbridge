# 02 — UI & Design System

## Design Tokens
- **Palette (Obsidian Glass — Dark First):**
  - `--bg-canvas`: `#090B10`
  - `--bg-surface`: `#111622`
  - `--border-subtle`: `rgba(255, 255, 255, 0.08)`
  - `--accent-primary`: `#38BDF8` (Sky Cyan)
  - `--accent-success`: `#10B981` (Emerald)
  - `--text-primary`: `#F8FAFC`
  - `--text-muted`: `#94A3B8`
- **Typography:** `Inter` / system UI sans + `JetBrains Mono` for pairing codes, SHA-256 checksums, and LAN endpoints.
- **Accessibility (WCAG 2.2 AA):** All interactive buttons use >= 44px touch targets, visible focus rings, `aria-live="polite"` status announcements, and >= 4.5:1 contrast.

## Core Reusable Components
1. **Room Pairing Card:** Generates/joins a 6-word or alphanumeric pairing secret locally (hashed via SHA-256 before leaving the browser).
2. **Encrypted Drop Composer:** Text clipboard push + drag-and-drop file metadata/screenshot preview encrypted via WebCrypto `AES-GCM`.
3. **Live Peer Feed:** Real-time stream of decrypted clipboard items and connected devices with 1-click Copy and Clear actions.
