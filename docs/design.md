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
- Attachments: optional metadata linked to item or location, files stored beneath data directory with generated names.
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
