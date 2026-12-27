# PA2 demonstration and speaking roles

Shugyla: Explain the privacy problem, stakeholders, scope, SRS priorities and risks. Show requirements.csv and risk-register.csv; distinguish measured results from future targets.

Bekbolat: Explain the previous static page and current Next.js/API integration. Login, save public allergy/private medication, consent, publish, issue QR, open emergency page, revoke and refresh. Show actual screenshots and build/lint output. Explain that QR encodes the same URL planned for NFC; physical NFC has not been tested.

Olzhas: Explain Go policy engine, sessions/CSRF, Argon2id, hashed links, optimistic versions and persistence transaction. Show 21 tests and target SQL constraints. Runtime uses a single JSONB snapshot; final nine-table handlers are still future work. PGlite is a disk-backed PostgreSQL WASM engine, not proof of native PostgreSQL concurrency.

Questions: Who can open the summary? Anyone with the active URL, only owner-selected fields. Does revocation erase copies? No, it prevents future server reads. Is this production ready? No, synthetic accounts, local HTTP, missing account/recovery/audit/deletion/backup and evaluation. Who wrote these changes? AI-assisted preparation; each teammate must review and explain their actual contribution.
