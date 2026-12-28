-- +goose Up

-- A hive plan: where each member's base stands around a centre. Several can exist (the
-- current hive, the one planned next). center_x / center_y are the map coordinates of tile
-- (0,0), NULL until an officer enters them. version rises on every save, so a save from a
-- page that loaded an older plan is refused instead of overwriting the newer one.
CREATE TABLE IF NOT EXISTS hive_layouts (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    NOT NULL,
    center_x   INTEGER,
    center_y   INTEGER,
    y_up       INTEGER NOT NULL DEFAULT 1,
    version    INTEGER NOT NULL DEFAULT 1,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- What stands on a plan. x / y are the item's middle tile relative to the centre, x to the
-- right and y downwards; size is its odd edge length in tiles (a base is 3).
CREATE TABLE IF NOT EXISTS hive_items (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    layout_id INTEGER NOT NULL,
    kind      TEXT    NOT NULL CHECK(kind IN ('member', 'building', 'reserved')),
    member_id INTEGER,
    label     TEXT    NOT NULL DEFAULT '',
    x         INTEGER NOT NULL,
    y         INTEGER NOT NULL,
    size      INTEGER NOT NULL DEFAULT 3,
    FOREIGN KEY (layout_id) REFERENCES hive_layouts(id) ON DELETE CASCADE,
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_hive_items_member ON hive_items(layout_id, member_id) WHERE member_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS hive_items;
DROP TABLE IF EXISTS hive_layouts;
