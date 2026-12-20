# Progress

2026-12-20: initial product scope and engineering rules established. No implementation or runtime verification yet.

- [ ] M1: Go/SQLite skeleton, migrations, core CRUD and stock transactions, tests.
- [ ] M2: Vue responsive search, box browsing, quick entry and moves.
- [ ] M3: photos, QR, CSV, backup/restore and LAN access protection.
- [ ] M4: CI builds, end-to-end verification and Windows/Linux packaging.

Record actual commands, results and remaining blockers here. Do not mark milestones complete on code inspection alone.

2026-12-20 — Box workflow and labels

- The original checklist predates the core implementation. Windows x64 verification covered the existing stock, backup and restore tests, desktop and mobile layouts, quick entry, partial moves and dark mode. Added optional single-item quantities, first-use guidance, stable printable labels, keyboard navigation and reduced-motion support.
- Passed npm run typecheck, npm run build, go vet, go test and go build with Go 1.23.12 (temporary tidy modfile). All three packages passed go test -race with external linking and -lsynchronization for the local MinGW 8.1 compiler. Its default link failed to resolve WaitOnAddress and WakeByAddress*.
- Playwright with installed Windows Chrome against the built executable passed both workflows including PNG decode, renaming, deletion and 360px layout. Inspected 375px and 1260px captures. Use only an empty temporary data directory on port 18080 for E2E. Real phone LAN and OS browser auto-launch still need device validation. CSV import and attachments remain open.
