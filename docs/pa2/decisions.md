# PA2 decision baseline, 27 December 2026
Decisions accepted in chat by Bekbolat; teammate/supervisor review remains pending.

## ADR-PA2-01: modular monolith
Context: three students, one database, short delivery window. Decision: one Go backend with Auth/Profile/Identifier/Emergency modules; dependency boundaries via interfaces. Alternatives: unstructured monolith (fewer files, harder isolated policy testing), microservices (independent deploys, operational overhead). Consequence: one release, transactions remain local; modules cannot scale independently. Evidence: diagram, tests; existing experimental PoC intentionally compact, production extraction pending.

## ADR-PA2-02: stateful sessions
Decision: server-side random sessions, Argon2id password hashes, CSRF+Origin checks, private defaults. JWT alternative requires revocation state/short expiry; localStorage credentials increase exposure. Consequences: centralized session store required; immediate invalidation straightforward. Integrated API persists session/CSRF/link digests in a transactional PostgreSQL JSONB snapshot; normalized schema migration remains pending. Local HTTP cookie has HttpOnly and SameSite=Lax, Secure enabled only on HTTPS; loopback only.

## ADR-PA2-03: public-data minimization
Decision: allow selected allergies, conditions, medications, warnings and one contact; name/blood-type private for PA2. This is an explicit narrowing of TZ F11/12, accepted by requester; update DTO/UI accordingly. The integrated checkbox enforces permission confirmation for one public contact. Structured per-contact records remain planned.

## ADR-PA2-04: single link, consent and workload
One active identifier/profile, 32 random bytes stored as digest. PoC POST /me/identifiers replaces any prior link; final /{id}/rotate and GET status remain pending. Atomic profile update carries consent flag; publication consent is separate and requires recent login. Final versioned consent record pending. Use TZ 15-min idle/8-h absolute/24-h purge/30-day audit-backup targets. 100 concurrent public readers is a future controlled workload, distinct from PA1 50 VUs; numerical changes require recorded team review. Rate-limit test separate from throughput, with defined independent client keys; never count expected 429 as useful throughput.

## PA2-05: temporary durable adapter
Use a transactional single-document PostgreSQL adapter to prove durable owner/public behavior within PA2. Alternative normalized repositories better match the target nine-table design but need more implementation and review. Consequence: serialized requests, no production scale claim; replace with normalized repositories after PA2. Local evidence uses disk-backed PGlite because native shared memory was blocked. Native PostgreSQL validation remains a separate gate; the local workflow is untracked because workflow permission is unavailable.
