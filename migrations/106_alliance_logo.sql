-- +goose Up

-- The alliance's logo, shown top left on every page instead of the shield. One row at most.
CREATE TABLE IF NOT EXISTS alliance_logo (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    mime  TEXT NOT NULL,
    data  BLOB NOT NULL,
    hash  TEXT NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS alliance_logo;
