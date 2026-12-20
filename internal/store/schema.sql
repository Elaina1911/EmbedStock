CREATE TABLE items (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 name TEXT NOT NULL CHECK(length(trim(name)) > 0),
 model TEXT NOT NULL DEFAULT '',
 category TEXT NOT NULL DEFAULT '',
 tags TEXT NOT NULL DEFAULT '',
 specs TEXT NOT NULL DEFAULT '',
 notes TEXT NOT NULL DEFAULT '',
 unit TEXT NOT NULL DEFAULT ''
);
CREATE TABLE locations (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 code TEXT NOT NULL COLLATE NOCASE UNIQUE CHECK(length(trim(code)) > 0),
 name TEXT NOT NULL DEFAULT '',
 parent_id INTEGER REFERENCES locations(id) ON DELETE RESTRICT,
 notes TEXT NOT NULL DEFAULT '',
 CHECK(parent_id IS NULL OR parent_id <> id)
);
CREATE TABLE stock (
 item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE RESTRICT,
 location_id INTEGER NOT NULL REFERENCES locations(id) ON DELETE RESTRICT,
 quantity INTEGER,
 mode TEXT NOT NULL,
 notes TEXT NOT NULL DEFAULT '',
 PRIMARY KEY(item_id, location_id),
 CHECK((mode = 'presence' AND quantity IS NULL) OR
 (mode IN ('exact','estimated') AND quantity IS NOT NULL AND typeof(quantity) = 'integer' AND quantity > 0))
);
CREATE INDEX stock_location ON stock(location_id);
CREATE INDEX locations_parent ON locations(parent_id);
CREATE TRIGGER location_no_cycle BEFORE UPDATE OF parent_id ON locations
WHEN NEW.parent_id IS NOT NULL
BEGIN
 SELECT RAISE(ABORT,'location cycle') WHERE EXISTS (
 WITH RECURSIVE ancestors(id) AS (
 SELECT NEW.parent_id UNION SELECT l.parent_id FROM locations l JOIN ancestors a ON l.id=a.id WHERE l.parent_id IS NOT NULL
 ) SELECT 1 FROM ancestors WHERE id=NEW.id
 );
END;
