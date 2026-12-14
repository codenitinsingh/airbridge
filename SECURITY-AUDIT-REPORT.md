# Security Audit Report — AirBridge

- **Audit Date:** 2026-12-14
- **Scope:** Full repository (`go.mod`, `src/core/`, `src/android/`, `src/web/`, `docs/`, Supabase schema & RLS)

## Tool Results
| Scanner | Scope | Result |
| :--- | :--- | :--- |
| `go test -v ./...` | Crypto, Path Jail, Loopback Transfer, Clipboard Guard, Control API | **4/4 PASS** |
| `gitleaks detect --source . -v --no-git` | 309.41 KB scanned | **0 leaks found** |
| `trivy fs . --severity HIGH,CRITICAL` | `go.mod`, `src/web/pnpm-lock.yaml` | **0 HIGH/CRITICAL vulnerabilities** |
| `pnpm audit --audit-level=high` | Web Companion dependencies | **0 known vulnerabilities** |

## Implemented Zero-Trust Controls
- Client-side **AES-256-GCM** + **HKDF-SHA256** key derivation across Go, Kotlin, and WebCrypto.
- Strict filename canonicalization and directory jailing (`SafeJoin`) preventing path traversal.
- Loopback-only (`127.0.0.1`) HTTP control endpoint on the Windows daemon.
- Zero-knowledge Supabase schema storing only `SHA-256(secret)` room hashes and authenticated ciphertext.
