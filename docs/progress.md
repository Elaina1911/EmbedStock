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

2026-12-20 — Item photos

- Added mobile camera and gallery inputs, transactional single-item covers, thumbnail loading, replacement and deletion checks, v1 to v2 migration, snapshot support and a Windows phone launcher. General attachments and CSV import remain open.
- Repeated the Windows checks above with all three Go packages and three Playwright workflows passing. Verified camera input attributes, image reduction from 2400 to 1440 pixels, invalid image rejection, 120px preview, stale edits, movement, replacement and deletion. Tested launcher cancellation and simulated private IP selection without opening a network listener.
- Restored an actual v1 snapshot of seven synthetic inventory rows into an empty directory using -restore, added a photo, downloaded a v2 backup and restored it to another empty directory. Checked row count, quantity and byte equality of the uploaded JPEG. Physical mobile camera, Wi-Fi and firewall behavior remain untested.

2026-12-20 — Windows startup with legacy data

- Reproduced exit code 1 on argument-free launch when a legacy inventory exists. Earlier E2E runs used -data and bypassed discovery. Added Windows confirmation, visible errors and tests for cancellation, invalid input, migration and repeat launches.
- Windows go vet, go test and race tests passed with the toolchain above. Exercised actual Win32 dialogs in a temporary AppData environment. Verified port-conflict feedback, cancellation without a database and confirmation with seven synthetic records, schema v2 and unchanged source bytes. Browser handoff remains dependent on Windows URL associations.
