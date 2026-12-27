EMIS PA2 FINAL SUBMISSION
Group SE-2403, 27 December 2026

Submit before 23:59 Astana time. Defence: 28 December at 15:00.

1. Open your Capstone Project course in Moodle and the PA2 submission activity.
2. Choose Add submission / Edit submission (the wording depends on the course).
3. Upload EMIS_PA2_Final_Report.pdf and EMIS_PA2_Final_Submission.zip. If only one file is accepted, the ZIP contains both report formats and supporting evidence. Use the editable DOCX if requested by the instructor.
4. Include this repository snapshot link in the submission text/comment if the activity provides one:
https://github.com/BekbolatSE2403/EMIS/tree/PA2-2026-12-27
5. Save changes. If Moodle shows Submit assignment, complete that step, then verify the final submission status and timestamp. Keep your Moodle receipt/screenshot.

The assistant has not submitted anything through Moodle.

CONTENTS
- Report in PDF/DOCX, with all six assignment areas and authentic screenshots.
- Defence guide in PDF/DOCX, with speaking roles, terms and commission questions.
- source/: integrated frontend/backend, original PoC, requirements/backlog/risks/ADRs/diagrams, exact test/audit logs, and root reproduction README. See source/docs/pa2 for current PA2 material; other diploma documents are historical.
- local-ci-workflow/: the locally prepared workflow, not uploaded or executed remotely because workflow permission is unavailable.

VERIFIED
21 backend tests passed, zero failed/skipped, race detector enabled. go vet, frontend lint and build passed. Runtime audit: zero reported vulnerabilities. Full audit: seven moderate development-package findings, zero high/critical. Browser flow verified public/private filtering and revocation.

BOUNDARIES
Disk-backed PGlite PostgreSQL WASM, not native PostgreSQL validation. JSONB runtime adapter; nine-table DDL/constraints tested separately. No physical NFC writing, production/clinical readiness, remote CI success, supervisor approval or human study result is claimed. Supervisor national-applicability discussion and individual contribution verification remain external items.

RUN SOFTWARE
Follow source/README.md. Install locked npm/Go dependencies. Keep test and demonstration database processes separate. Local credentials/databases and node_modules are deliberately excluded. Use fictional medical information only.

LAYOUT
DOCX rendered with bundled LibreOffice; delivered PDFs are the exports of those checked DOCX files. Tables have repeated headers and prevent row splitting. Exact source revisions and audit manifests are included.
