# EmbedStock V1

## Product
Personal hardware inventory and physical location search. Desktop and mobile browsers share a local server. Chinese-first responsive UI. Required input: item name and location. Target search under 3 seconds and simple entry under 5 seconds (human workflow targets, not measured results).

## Workflows
Search name, model, category, tags, specs, notes and location code; browse boxes; create/edit/delete items and locations; batch add newline-separated names to selected box; move stock atomically; adjust counts; attach photos; generate stable location QR links; CSV import/export; full backup/restore.
No financial accounting, approvals, mandatory inventory counting or cloud dependency. BOM matching, project allocation and OCR are later features.

## Data
- items: immutable integer id, required nonblank name, optional model/category/tags/specs/notes/unit.
- locations: immutable id, unique human-readable code, optional name, parent_id FK, notes. Prevent parent cycles; reject deletion of nonempty locations.
- stock: item_id + location_id composite PK, quantity nullable, mode exact/estimated/presence, notes. Exact/estimated require positive integer quantity; presence requires NULL. No zero stock rows. Item identity is not inferred from name alone; duplicate names are allowed.
- Item covers are stored in SQLite. General file and location attachments remain future work.
Use foreign keys and CHECK constraints. Moves run in a single transaction; incompatible quantity modes require explicit resolution. Do not silently invent exact counts. Item and location deletion must not silently lose stock.
Stable QR routes use immutable location IDs, human-readable code is printed beside QR. LAN URL configurable; QR links depend on reachable host.

## Architecture
Go standard HTTP server, Vue 3 + TypeScript built into executable, SQLite with pure-Go driver to simplify cross compilation. Parameterized SQL; no ORM required. SQL substring search initially; normalize ASCII case and support Chinese substrings. Add indexes or FTS only with measured need. One local authoritative database. No offline multi-master sync.
Default bind loopback; explicit LAN mode with access protection and documented firewall setup. No public internet exposure. Browser camera scanning may require HTTPS; ordinary phone camera QR opening is fallback.
Use SQLite migrations and consistent snapshot backup, including attachments. Validate restore before replacing active data. CSV is interchange, not complete backup.
Data directory configurable, outside source control. Windows x64 first, Linux amd64/arm64 next.

## API and UI
Resource endpoints for items, locations and stock, explicit transactional move and batch entry endpoints. Search returns locations and quantity modes with item results. UI: search home, location browser, quick entry, settings. Mobile-first entry, keyboard-friendly desktop search. No dashboard-first design.
## Acceptance
Test multi-location stock, mixed quantities, atomic move, nested location cycles, deletion constraints, Chinese/model search, batch input, backup/restore, attachment validation and desktop/mobile layouts. Build and run on Windows; LAN access from phone is a separate real-device check.

## Box workflow
Windows launches without arguments use interactive startup. If the default portable database is absent and the old AppData database exists, require confirmation before copying it through the snapshot restore path. Declining or a failed copy must exit before opening SQLite. A portable database always takes precedence. Explicit data and restore arguments bypass discovery. Reserve the listening port first so an occupied port cannot trigger an unwanted migration.

Windows opens the desktop window on argument-free launch after binding the local port. The empty workspace leads directly from creating a box into quick entry. POST /api/batch accepts an optional positive safe integer quantity for exactly one nonblank name. Omitting it preserves presence mode. A mixed list with a single count is rejected atomically.

Location labels encode /?location=<id> on a user-specified origin. PNG rendering is local. Never encode credentials. The origin defaults to the computer's LAN address while phone access is on. The browser remembers the origin after download. Invalid or deleted IDs show a missing-location message instead of falling back to unrelated stock. The active box takes precedence over the last quick-entry destination. Tests use a fresh disposable database and decode the downloaded image before navigating.

## Stock lifecycle

An item survives the removal of its last stock row. No status column or zero quantity is stored. Search defaults to `scope=stock`. Use `scope=all` or `scope=empty` to include or isolate items without stock. For those items only, the response uses `location_id=0`, empty code, `mode=empty` and null quantity. A location filter never includes these entries. `item_id` loads one item across boxes. Quick entry uses `scope=all&suggest=...` to match names and models, limiting to eight IDs before joining their positions. Only explicit ID selection reuses an item. Batch entry still creates new items.

Search summaries group the matched rows by immutable item ID, sum known counts with integer arithmetic, mark estimates and list uncounted positions separately. The restock panel requests the item independently of current filters. Storage stays at schema v2.

Stock mutations require a JSON `previous` object containing the observed mode and quantity. Old clients must refresh. PUT /api/stock edits existing stock only. DELETE /api/stock/{item}/{location} removes one position. POST /api/move validates the source in its transaction and merges with the current compatible destination. POST /api/stock/adjust accepts item_id, location_id, action (restock or use), amount and previous. A new position requires restock with previous mode empty. Only that case permits an omitted amount for presence. Positive counts are bounded by the JavaScript safe integer limit. Taking the last counted unit removes the stock row. Presence is removed explicitly.

Writes compare mode and quantity in the same statement or transaction that applies the change. A mismatch returns HTTP 409 and the UI refreshes without retrying. This protects the observed stock values, not edits to item metadata or intervening changes that return to the same values. After a lost response, reload before submitting again. A foreign key prevents permanent deletion of a stocked item.

## Inventory list

The default list aggregates only the current search results by immutable item ID. A second view shows one row per matching position. The category filter stays active even when a search returns no matches so that narrowing a query cannot silently broaden the category.

Both views separate exact, estimated, partially counted, uncounted and depleted inventory by default. This keeps unknown amounts distinct from zero. Sorting operates within each section, or across all matches with grouping off. Quantity sorting compares known totals. The same ordered rows drive keyboard navigation and export. Checkboxes appear on entering selection mode. Switching views or changing the result set clears the selection. CSV export expands selected items into individual positions, preserving each quantity mode.

At 960 CSS pixels and wider a single preview follows the highlighted result. The preview is derived from the current result set. It has no copy of stock and does not fetch other items' full-size photos. The browser remembers whether to show it. Narrow screens and users who hide the preview keep inline actions. Keyboard navigation follows the visible sort order. Export checkboxes are independent of the highlighted row.

Column headings and the Display menu share one sort state. The preview controls traverse the same ordered rows as the keyboard and keep the active item in view. Remaining list width determines whether the model fits in a separate column or moves under the name. With the preview visible, long row labels are limited to two lines and the preview retains the full value. The box browser searches the existing location list by name or code locally, independently of the item query. Opening a box reuses the same location filter as a label scan.

Opening shared details never requires a location. When multiple positions match, the user chooses a source before taking or moving stock and selects a position inside the details panel before editing a quantity. Single-position actions keep the short path. A cover takes precedence over decorative category icons, which never modify inventory data.

## Phone photos and compatibility
One optional cover belongs to an item, independent of its stock locations. Native file inputs request the rear camera or an existing picture. Browser canvas re-encoding removes EXIF and bounds the long edge to 1440 pixels. The server validates JPEG dimensions up to 1600 pixels per side before decoding, with a 700 KiB image limit under the 1 MiB JSON cap. The list requests small center crops lazily. Search returns photo_id (0 for none).

POST /api/batch can include a base64 photo with one nonblank name. The photo and stock commit together. PUT /api/items/{id}/photo takes previous and a base64 photo. DELETE takes previous only. A stale photo ID yields 409. GET /api/photos/{id} returns JPEG and ?thumb=1 selects its preview. Only deleting the item cascades to its photo.

Schema v2 adds item_photos in a transaction. Bounded BLOBs keep the existing single-file snapshot and prevent file/database divergence. Restore accepts v1 and v2, then startup migrates v1. Use a pre-upgrade backup for rollback. Each thousand covers can add roughly 0.75 GiB including previews. Leave free space for the snapshot and prefer local downloads for large inventories.

## Windows launch
Before binding the port, an argument-free Windows launch opens a session-local named mutex keyed by the normalized executable path. The first process keeps the handle throughout startup and shutdown. A repeat launch looks up the matching window class, restores a minimized window to its prior state and requests foreground focus without reloading the page. If the first process is still starting, it will show its own window. A copy at another path may use a different inventory, and explicit arguments may select different data or ports. Both go through normal startup and port checks.

An argument-free Windows launch (or explicit -window) owns one frameless Win32 window. Its WebView2 instance loads the same loopback UI as an ordinary browser. The native window defines the application lifetime so reloads, other tabs and phones cannot accidentally shut down the service. Closing the window or failing to initialize it stops the server. The existing local POST /api/quit also closes the window. Shutdown stops the phone listeners and address watcher while preserving saved pairings. Configured server launches default to no window.

The host pumps messages on the COM startup thread with per-monitor DPI awareness. Window controls sit inside the existing header. In repeated Windows runs, messages from the page could stop reaching WebView2's native callback while the loopback service and native message pump remained responsive. Controls now POST to the desktop-only loopback handler at /api/window/{command}. The host still reports maximize and restore state through WebView2.

The handler requires the exact loopback Origin and a random 128-bit key generated for this window. The host passes the key to the embedded page in a URL fragment, which survives reloads and stays out of HTTP navigation requests. The page sends it in a custom header. The handler maps a fixed set of commands to native messages and detaches before the window handle can be reused. It is absent from the phone and headless services. Only the native host handles moving, sizing and monitor work areas. Browser cache and UI preferences live under the user's local app cache, separately from portable inventory.

Windows builds use the GUI subsystem. A terminal launch attaches to its terminal, redirection is preserved and a launch without a console writes data/embedstock.log. Startup failures without a console show a dialog. The Windows build uses the installed WebView2 runtime. To exercise a real window, set EMBEDSTOCK_WINDOW_TEST=1 on a Windows desktop and run `go test -count=3 -run TestNativeWindow ./cmd/embedstock`. The test verifies reload, maximize, restore, DPI, repeat activation and native close. Browser tests exercise the same controls with a simulated desktop host.

## Phone access
One process serves the desktop and phones. The loopback listener never changes and needs no login. It is also the single-instance lock. Phone access is off by default and is switched on from the desktop UI or with -lan. While on, the server also listens on every RFC1918 IPv4 address of the computer, checked again every 5 seconds so it follows DHCP and Wi-Fi changes. Those listeners have their own handler, so trust comes from the accepting socket and not from request headers. It requires a private IPv4 peer, a private IPv4 literal as Host, a same-origin request and the pairing cookie. /api/access exists only on the loopback handler: phones cannot manage access.

data/phone-access-token holds a random 128-bit token and exists exactly while phone access is on. Backups exclude it. The desktop shows a QR code for /pair?token=<token>. Opening it sets an HttpOnly cookie for one year, so the setting and all pairings survive restarts. Turning access off deletes the token and closes the LAN listeners with their connections, which revokes every phone. Cookies belong to one host: a new computer address means pairing again, as it means reprinting labels. The pairing link is a long-lived secret, so it is logged only when -lan is given.

Run one process per data directory. Port binding and desktop reactivation do not lock the data directory. A second process started on another port with the same data directory would keep its own copy of the token and would not see the first one turning access off.

This replaces the launcher script, -bind and EMBEDSTOCK_PASSWORD. The script required the desktop app to stop first, and it only accepted a network that Windows classifies as Private. Home Wi-Fi is commonly classified Public, which made phone access fail outright (reproduced on the development machine). The profile is no longer checked. Exposure is bounded by the explicit switch, RFC1918 binding, the token and Windows Firewall, which still prompts on the first listen. Traffic is plain HTTP for trusted networks only. Never forward the port.
