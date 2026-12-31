# Progress

2026-12-20: initial product scope and engineering rules established. No implementation or runtime verification yet.

- [x] M1: Go/SQLite skeleton, migrations, core CRUD and stock transactions, tests.
- [x] M2: Vue responsive search, box browsing, quick entry and moves.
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

2026-12-20 — Phone access inside the app

- The launcher script failed on the development machine: its filter found no address because Windows classifies the home Wi-Fi (192.168.1.4) as Public. It also required stopping the desktop app. Removed the script, -bind and EMBEDSTOCK_PASSWORD. One process now serves the desktop on loopback and paired phones on the private LAN addresses, switched from a new sidebar panel with a pairing QR code. See the design section "Phone access".
- Go 1.23.12 on Windows x64, toolchain and caches under the ignored .tools directory with a temporary tidy modfile: go vet and go test passed for all three packages, also with -race (MinGW 8.1, external linking, -lsynchronization). The listener test passed 300 consecutive runs at GOMAXPROCS=1. vue-tsc and vite build passed.
- Playwright with installed Chrome (PW_CHANNEL=chrome) against the built executable on port 18080 with an empty temporary data directory: all four specs passed. The new one decodes the pairing QR, pairs a second browser context through 192.168.1.4, checks the label default and that the paired context cannot reach /api/access, then revokes it.
- curl against 192.168.1.4:18080: unpaired requests got 401, pairing returned 303 with the cookie, the cookie still worked after a restart, a foreign Host or Origin got 403, a second instance on the same port exited before creating data, and turning access off closed the LAN listeners and deleted the token file. Inspected light and dark captures of the panel.
- An independent review confirmed eleven findings. Fixed: stale remembered label address, pairing network choice not carried to labels, QR style leaking to an icon, panel focus, pairing link logged on every start, listeners closed late when turning off, and address enumeration under the request lock. Documented instead of fixed: a second process on another port with the same data directory is not locked out.
- Not verified: a physical phone over Wi-Fi, the Windows Firewall prompt for the packaged executable, routers with client isolation, and Linux. All requests in the checks above originated on the development machine, where Windows Firewall does not apply. CI has not run on this branch. CSV import and general attachments remain open.

2026-12-29 — Windowless Windows launch

- Windows builds now use the GUI subsystem (-H=windowsgui), so a double-click creates no console window. A terminal launch still attaches to its terminal and keeps logs and Ctrl+C; redirected output is kept. A windowless launch writes data/embedstock.log, and startup errors always show a MessageBox when no console is attached. The page gained a "退出程序" button that posts to the loopback-only /api/quit, which shuts the HTTP server down gracefully.
- Go 1.23.12 on Windows x64, toolchain under .tools: go vet and go test passed for all three packages, also with -race. vue-tsc and vite build passed. Playwright with Chrome against the GUI-subsystem build on port 18080 with an empty temporary data directory: all four specs passed, including that a paired phone does not see the quit button.
- PE header of the release build reports subsystem 2 (GUI). A launch with no inherited handles (cmd start, like Explorer) served requests with no main window, wrote data/embedstock.log, and stopped with exit code 0 after POST /api/quit; the browser quit flow showed the exited screen and the process was gone. A launch with redirected output wrote its log to that file. The old console build reports subsystem 3.
- Not verified: a real double-click on an interactive desktop, Ctrl+C inside an interactive console after AttachConsole, and the startup error dialog for a second instance. CI has not run on this branch.

2026-12-29 — Stock lifecycle

- Reproduced the stale-save bug in a temporary database. The old PUT returned 200 and inserted a stock row after removal. Edits now only update an observed row. Removal, consumption and moves check the previous state as well. Explicit restock can create a new position for an existing item. Refresh older desktop and phone pages after upgrading. Schema v2 is unchanged.
- Added suggestions to single-item entry, per-position actions, filtered summaries and an out-of-stock view with explicit permanent deletion. Reusing an item preserves its ID, details and cover. Same-name items remain independent.
- Windows x64 with Go 1.23.12 and the local tidy modfile passed go vet, go test -count=1 ./... and race tests with external linking and -lsynchronization. TestCompetingAdjustments passed 30 consecutive runs. Tests include backup while empty, reopening and restocking that snapshot, ID conflicts, stale moves, rejected duplicate writes, upper bounds and photos.
- vue-tsc --noEmit, Vite production build and go build -ldflags "-H=windowsgui" passed. All five Playwright specs passed in installed Chrome on port 18080 with a fresh temporary directory. The new spec exercises two open pages, 360px layout, 10 + 20 units across boxes, consumption, transfer, stale editor rejection, exhaustion, re-entry, mixed modes and deletion.
- Real phone camera, Wi-Fi and Windows Firewall behavior remain unverified. CSV import and general attachments are still open. The stock check compares current values and does not track change history.

2026-12-30 — Inventory browsing and preview

- PR #6 passed Windows and Linux CI. A Windows package check used a synthetic item, backed up after consumption, restored with -restore into another empty directory and restocked into two boxes. The restored JPEG matched byte for byte.
- The inventory now defaults to one row per item with a keyboard-driven preview on desktop. Position view keeps individual rows available for selective export. Row focus and export selection are independent. Multi-position quantities require an explicit source. The design is documented in docs/design.md. No API or database changes.
- Passed vue-tsc --noEmit, Vite production build, Windows GUI build, go vet and Go race tests with the local Go 1.23.12 toolchain and external linking as above. All five Chrome Playwright workflows passed with temporary data on port 18080. Tests include preview navigation, explicit position choice, export of both matching positions, clearing selection on view change, full-size photo preview and narrow-screen actions.
- Inspected the empty state, 1366px light and dark views, 1000px layout and 360px layout with temporary sample data. The mobile layout was tested in Chrome on Windows. A physical phone remains unverified.

2026-12-30 — Compact inventory list

- Moved the two inventory views beside the title, grouped results by quantity mode and moved sorting and optional grouping into Display. The filter menu leaves applied conditions visible. Selection mode keeps checkboxes out of everyday browsing. Desktop search, export controls and the inspector stay visible while scrolling results.
- Repeated vue-tsc, Vite production build, Windows GUI build, go vet, Go race tests and all five Chrome workflows with temporary data. Added coverage for cross-section keyboard movement, ungrouped sorting, menu dismissal, export and single-line quantities on a 360px screen. Inspected light, dark, compact desktop, narrow and empty views.
- A separate local check with 1,000 synthetic items scrolled to the last result, checked the preview and export controls, then narrowed the search. In two instrumented Chrome runs, filtering to a single model took 46–51 ms from input to DOM update. Clearing the filter and rendering all rows took 221–507 ms through the second animation frame. These are local samples. The list still renders all matches and has no virtualization.

2026-12-30 — Windows desktop lifetime

- Reproduced the bind error with the older browser-based launcher still serving the loopback port after the browser closed. The default Windows launch now owns a frameless WebView2 window. The desktop and local quit paths stop the service and release listeners. Configured servers retain headless operation unless launched with -window.
- Measured the native window at 144 DPI and WebView2 at a pixel ratio of 1.5 on the 150% display. The opt-in native test passed both normally and under the race detector, covering page reload, maximize, restore, frame style and WM_CLOSE. Verified the compiled GUI executable with temporary inventory on Windows, including no-argument startup, controls with a drawer open, minimize, maximize, restore, close, relaunch on port 8080 and local API quit. No inventory migration was required.
- Go module verification, vet, unit and race tests, vue-tsc, production build and six Chrome workflows passed. Tests cover window startup failure, service shutdown, occupied port handling and releasing the phone port without revoking pairing. Inspected desktop layouts from 680 to 1440 CSS pixels with synthetic data. Moving between monitors with different scale settings and physical phone reconnection have not been tested.

2026-12-30 — Repeat Windows launches and window controls

- A second no-argument launch of the same executable now requests activation of the existing window before any port bind or database access. Restoring a minimized window preserves its previous maximized state and the current page. Separate paths and explicit launches retain the normal port checks.
- Reproduced intermittent missing WebView2 callbacks after the page sent window commands. The local HTTP service and native message loop remained responsive. Running the loop on the COM startup thread alone did not resolve this. Replaced the incoming callback with a window-specific authenticated loopback handler and verified that the phone routes exclude it. Fixed the missing module handle in window class cleanup exposed by repeated native tests.
- Passed vet, unit and race tests, vue-tsc, the production build and all six Chrome workflows. Three native race-test runs covered normal and maximized restoration, DPI at 150%, reload and close. In early Windows automation runs, requesting minimize immediately after native maximize occasionally failed. Waiting for the page to show the restore button before the next action gave 10 consecutive passes with the packaged executable, temporary data and an unsaved form. Each run checked duplicate exit, window restoration and app close. Port 8080 was free afterward. Very rapid consecutive control input and physical drag across monitors remain unverified.

2026-12-31 — Inventory workspace and box browsing

- Separated view and filter controls from the window header. Added sortable headings tied to the existing Display settings, compact component thumbnails, responsive model placement and previous/next controls in the preview. The box browser now provides direct navigation and a local search by name or code. Inventory storage, network endpoints and the native window lifetime are unchanged.
- Verified the production frontend with vue-tsc, Vite, the Windows GUI build and six Chrome workflows using disposable data. Added checks for cross-group preview movement, sort direction shared by the column and menu, keyboard box search, clearing and opening a box. Go vet and race tests passed. The native window tests passed three times at 144 DPI with WebView2 reporting a pixel ratio of 1.5.
- Inspected synthetic data in light and dark modes, including the empty state and narrow layouts. Checked for horizontal overflow with long labels, product codes and location names at eight widths from 320 to 1440 CSS pixels. The browser tests use a simulated frame for desktop actions. Native tests exercise the host independently. The packaged GUI was not driven through an end-to-end Windows automation session.
