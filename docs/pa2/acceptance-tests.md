# Planned acceptance checks (not executed)
AT-01: register same email in two letter cases; second request 409 and one stored password hash.
AT-02: expired/reused email and reset tokens rejected; valid token single-use; controlled clock 30 minutes for reset.
AT-04: dedicated reauthentication refreshes recent-auth clock; older than five minutes denied for sensitive action. Current login-age test covers only the existing subset.
AT-05: GET /me for each account returns only its own nonsecret metadata.
AT-10: password change/recovery invalidates sessions and public link according to agreed policy; old password fails.
AT-11: deletion immediately denies session/public access; primary data purged within 24 hours; restore replay prevents resurrection.
AT-12: readiness fails with unavailable database; metrics are not anonymously reachable.
AT-14: owner history excludes medical values and raw tokens; retention clock purges at 30 days.
These IDs make planned SRS traceability explicit; they do not represent completed tests.
