# Integrated implementation evidence — 27 December 2026

Integrated baseline: main 0149735, PR #23 merged; based on backend/olzhas 6cf502a. Final evidence branch: capstone/pa2-final-evidence. Initial standalone experiment remains in pa2-poc for history; the current runnable application is backend + frontend.

## Actual checks

- Go policy and database tests: backend-integrated-tests.txt. 19 policy cases plus persistence/revocation and nine-table target DDL constraints. Database tests use an isolated PostgreSQL WASM process; test and demo data directories are separate. Race detector enabled.
- Go vet: backend-vet.txt (empty output means no diagnostics).
- Next.js production build: frontend-build.txt; lint: frontend-lint.txt.
- Runtime dependency audit: npm-runtime-audit.json. Development tooling audit reported separately, not covered by runtime audit.
- Real browser flow through Next.js -> Go -> disk-backed PGlite: sign in, save public allergy/private medication, publish, create QR, open emergency view, revoke, reload unavailable. This is functional browser testing, not a participant usability study or physical scan test.

## Screenshot inventory

1. evidence/01-login.jpg — actual login page.
2. evidence/02-owner-qr.jpg — authenticated owner, private medication, selected allergy and generated QR.
3. evidence/03-public-summary.jpg — only the selected allergy appears; no medication or account controls.
4. evidence/04-revoked-link.jpg — same public URL after server revocation, unavailable.
5. evidence/05-vscode-workspace.jpg — repository opened in VS Code.

All screenshots show fictional fixtures. The pictured URL was revoked after capture; public screenshots are evidence, not active access to patient information. Browser completion was checked on the rendered page. Test logs are actual execution output; screenshots alone do not prove all security properties.

## Persistence boundary

API handlers persist to emis_pa2_state, one transactional JSONB document. pg_advisory_xact_lock serializes updates; responses are sent only after commit. Hashes, profiles, versions and revocation survive a new application instance. This adapter is a PA2 vertical slice, not the final nine-table architecture. The target DDL was separately executed and two uniqueness constraints verified; it is not used by the runtime handlers.

Native PostgreSQL could not start in this sandbox because shared-memory allocation was denied. PGlite 0.6.4 and socket 0.3.5 supplied an actual PostgreSQL WASM engine with disk persistence. It multiplexes sessions and cannot establish native PostgreSQL throughput, locking or multi-instance behavior. A native PostgreSQL 16 workflow exists locally but was not uploaded because the token lacks workflow permission. Remote CI is not claimed.

## Remaining boundaries

Synthetic seeded users only; no registration/email/recovery, immutable versioned consent history, audit/deletion worker or backup restoration. Medical data is plaintext in the local database; encryption at rest and production TLS are not demonstrated. Cookie Secure is conditional on HTTPS, so local HTTP stays on loopback. Rate limits are per-process and use the proxy connection address, so all local UI clients share a bucket; production trusted-proxy/client-key handling is pending. No performance, physical NFC, clinical validation or human usability success is claimed.

## Final verification refresh
All 21 tests rerun on 27 December against isolated test port 55433. Full logs saved; frontend lint/build rerun after dependency fixes. See dependency-review.md and verification-manifest.json. New screenshots 06-10 show the restarted persistent profile, current owner fields/QR, allowed public allergy and revocation. The private marker has zero matches in the rendered public page. CI remains local-only and untracked.
