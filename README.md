# Emergency Medical Information System

Design and Development of a Privacy-Aware QR/NFC-Based Emergency Medical Information System (EMIS).

## PA2 integrated prototype — 27 December 2026

The Next.js owner workspace now calls the Go API through same-origin rewrites. Owners save private-default fields, preview/publish a selected summary, create a QR URL and revoke it. Anonymous readers receive only the server-filtered projection. Passwords use Argon2id; session, CSRF and link secrets are stored as digests. Synthetic accounts only; this is not a clinical service.

| Component | Actual status |
|---|---|
| Frontend | Integrated Next.js/React/TypeScript; owner controls and dynamic emergency page |
| Backend | Runnable Go API, authorization, session expiry, CSRF/Origin, consent, versions, local QR, revocation |
| Persistence | Transactional PostgreSQL JSONB snapshot adapter; final normalized schema not yet used by handlers |
| Local database | PGlite PostgreSQL WASM, disk-backed via loopback socket; native PostgreSQL verification pending |
| Tests | 19 policy tests and 2 database integration tests; logs in docs/pa2 |
| Remaining | Registration/email/recovery, structured contacts/consent history, audit/deletion jobs, device/load/usability evaluation |

## Run locally

Requirements: Node 24, npm and Go 1.25 or later. Use three terminals from this repository. The local database has no authentication boundary: bind only to loopback and use fictional data.

Terminal 1 (database):
```sh
cd tools/local-db
npm ci
npm start
```

Terminal 2 (API):
```sh
cd backend
export DATABASE_URL='postgres://postgres@127.0.0.1:55432/postgres?sslmode=disable'
export EMIS_PUBLIC_ORIGIN='http://localhost:3000'
# Choose a local synthetic demo password, at least 15 characters; keep it out of Git.
read -s EMIS_DEMO_PASSWORD
export EMIS_DEMO_PASSWORD
go run ./cmd/api
```

Terminal 3 (frontend):
```sh
cd frontend
npm ci
npm run build
npm run start -- --hostname 127.0.0.1
```
Open http://localhost:3000 and log in as `owner-a@example.test` or `owner-b@example.test` using your local demo password. The original password remains in the database after restart; changing the environment does not reset an existing account. Use the same hostname (localhost) for the browser and EMIS_PUBLIC_ORIGIN.

Save an allergy with Public selected and a medication with Public clear; confirm consent; publish; create QR; open emergency view. Revoke in the owner tab, then reload the public tab. Existing copied information cannot be recalled. A localhost QR does not work from a different phone. NFC card writing is not implemented.

## Verify

Use a separate disposable database instance for tests (for example `EMIS_DB_PORT=55433 EMIS_DB_DIRECTORY=../../.local/test-db npm start` in tools/local-db). Never point tests at the live demonstration database. PGlite multiplexes clients into one underlying session; separate test and demo processes are required. The adapter uses one connection and simple protocol for local compatibility.

```sh
cd backend
EMIS_TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55433/postgres?sslmode=disable' go test -race -count=1 -v ./...
go vet ./...
# In frontend:
npm run lint
npm run build
npm audit --omit=dev
```
Database tests skip when the environment variable is absent. The local untracked GitHub Actions file proposes a native PostgreSQL 16 service. It was not uploaded because workflow permission is unavailable; no remote CI result is claimed. See [actual integrated evidence](docs/pa2/implementation-evidence.md).

## PA2 documents

[Requirements](docs/pa2/requirements.csv), [backlog](docs/pa2/backlog.csv), [risks](docs/pa2/risk-register.csv), [decisions](docs/pa2/decisions.md), [standards](docs/pa2/standards.md), [evaluation](docs/pa2/evaluation.md), [AI log](docs/pa2/ai-log.md). Earlier docs elsewhere in docs/ describe the previous Java/static baseline and must not be used as the current implementation specification. PA2 follows Olzhas's supplied Go backend draft, with experimental deviations recorded.

## Team and links

Bekbolat Yergaliuly — frontend/integration; Olzhas Omerzak Zhunisbekuly — backend; Shugyla Akhit Zhasulankyzy — UI/UX and QA. Group SE-2403. Supervisor: Yespenbetova Dana Altynbekqyzy. These are assigned responsibilities; new changes in this branch are AI-assisted and require human review before claiming individual credit.

[GitHub](https://github.com/BekbolatSE2403/EMIS) · [YouTrack](https://emergency-medical-system.youtrack.cloud/projects/EMIS/agiles/204-1/current)
