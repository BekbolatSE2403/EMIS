# EMIS PA2 local experiment
A separate module so Olzhas's original backend is preserved. This is a security proof of concept, NOT the completed 40-task backend.

## Run
Install Go 1.25+; from this directory:
```
export EMIS_DEMO_PASSWORD='choose-your-local-demo-password'
go run .
```
Open http://127.0.0.1:8081 . Synthetic accounts: owner-a@example.test and owner-b@example.test, both use the chosen environment password. Do not reuse a personal password. All records disappear on restart. To run tests: `go test -race -count=1 -v ./...` and `go vet ./...`.

1. Login; enter a public allergy and a PRIVATE medication; Save.
2. Preview; tick publication consent; Publish.
3. Create/replace link; open the public page: allergy visible, private medication absent.
4. Revoke link; reload public page: unavailable/404.
5. Login as B: A's private profile is unavailable. Try stale version ->409 via tests.
QR generated locally; a loopback URL will not work on another phone. Same reachable HTTPS origin is needed before physical QR/NFC tests. No external QR provider is used.

## Known boundaries
In-memory store and preseeded synthetic users; no PostgreSQL persistence, email registration/recovery, audit event history, deletion worker, backup restoration or Next.js integration. Local HTTP intentionally lacks Secure cookie; HTTPS target enables it. No public hosting; no medical data. Consent flag is atomic for disclosed value updates; versioned legal-consent storage and structured contact records are future work; public contact requires the permission checkbox. `POST /me/identifiers` combines initial issue/rotation for the experiment; target TZ routes differ. No recent-password reauthentication endpoint: log in again for sensitive actions. No clinical or compliance claim. HTML is minimal for demonstrating flow, not final UI/UX.

Licences: Go BSD-3-Clause, x/crypto and x/sys BSD-3-Clause, skip2/go-qrcode MIT (see vendored LICENSE files). Generated project code has no blanket upstream project licence granted by this package; team to choose project licence. QR screenshots/physical devices/user research not claimed as tested.
