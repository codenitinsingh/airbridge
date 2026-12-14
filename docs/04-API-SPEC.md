# 04 — API & Wire Protocol Specification

## 1. LAN Binary Wire Frame (Port `47777`)
| Field | Size | Description |
| :--- | :--- | :--- |
| `Magic` | 4 bytes | `AB01` |
| `Type` | 1 byte | `0x01=CLIP_TEXT`, `0x02=CLIP_IMAGE`, `0x03=FILE_META`, `0x04=FILE_CHUNK`, `0x05=PING` |
| `IV` | 12 bytes | CSPRNG AES-GCM nonce |
| `Length` | 4 bytes | Big-endian uint32 ciphertext+tag byte length (max 16 MiB) |
| `Payload` | `Length` bytes | AES-256-GCM ciphertext + 16-byte authentication tag |

## 2. Local Daemon Control API (`http://127.0.0.1:47778`)
- `GET /health` → `200 {"status":"ok","device":"<name>","ram_kb":<int>,"peers":<int>}`
- `POST /api/clipboard` → `{"text":"..."}` encrypts and broadcasts to connected peers
- `GET /api/history` → recent local sync events (ring buffer, max 50)

## 3. Supabase E2EE Relay Tables
- `pairing_rooms(room_hash, display_hint, created_at, expires_at)`
- `devices(id, room_hash, device_name, platform, public_key, last_seen)`
- `encrypted_drops(id, room_hash, sender_name, sender_platform, drop_type, ciphertext_b64, iv_b64, sha256, created_at)`
