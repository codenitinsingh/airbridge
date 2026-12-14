# AirBridge

Ultra-lightweight Windows <-> Android local-first clipboard, screenshot, and file bridge

- **Workspace Folder:** `C:\Antigravity_Projects\12_2026-12-14_AirBridge`
- **Created:** 2026-12-14 (Project #12)

## Structure
- `src/` — Application source code (`src/server.py`, `src/public/`)
- `config/` — Lightweight settings & `.env.example`
- `docs/` — Lightweight GitHub Pages Cloudflare Tunnel bridge

## Run Locally & Publish Live Tunnel
```powershell
powershell -ExecutionPolicy Bypass -File "C:\Users\nick\.gemini\antigravity\scratch\devops-kit\scripts\start-tunnel.ps1" -ProjectPath "C:\Antigravity_Projects\12_2026-12-14_AirBridge" -Port 8080
```

## Link Heavy Media (Google Drive)
```powershell
python "C:\Users\nick\.gemini\antigravity\scratch\devops-kit\scripts\gdrive-media.py" add "<google-drive-share-url>" --name intro-video --type video --project "C:\Antigravity_Projects\12_2026-12-14_AirBridge"
```
