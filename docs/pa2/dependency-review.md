# Dependency review, 27 December 2026

Fresh pre-fix audit: 24 affected packages after transitive propagation, 15 critical and 9 moderate (npm-audit-before.json). Earlier manually reported counts differed; the saved fresh scan is the evidence for this run.

Changed ESLint 10.17.0 to peer-compatible 9.39.5. Pinned compatible transitive fixes through npm overrides: cross-spawn 7.1.1, semver 6.3.2 and 7.8.6. No force fix or major minimatch override was used. Lint and production build rerun successfully.

Final full audit: 7 moderate affected development packages, zero high/critical; root remaining advisory is minimatch in TypeScript ESLint. Runtime audit: zero reported vulnerabilities. Counts reflect a point-in-time npm advisory scan, not a guarantee that dependencies are vulnerability-free. Files npm-audit-full.json and npm-runtime-audit.json retain exact findings.

Remaining mitigation: use trusted source trees and local lint inputs, review upstream compatible TypeScript ESLint updates next sprint; do not force minimatch across a major version without compatibility checks. Owner: Bekbolat. No production deployment during PA2.
