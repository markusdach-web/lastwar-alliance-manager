-- +goose Up

-- What lastintel.io shows for each of our members, one row per member and roster day. Kept
-- apart from the history tables because lastintel's terms ask for permission before its data
-- is shown on: until the operator sets LASTINTEL=on, administrators alone see these figures.
CREATE TABLE IF NOT EXISTS lastintel_readings (
    member_id      INTEGER NOT NULL,
    day            TEXT NOT NULL,      -- YYYY-MM-DD, lastintel's roster day
    rank           TEXT NOT NULL DEFAULT '',
    power          INTEGER,
    kills          INTEGER,
    hq_level       INTEGER,
    hero_power     INTEGER,
    hero_estimated INTEGER NOT NULL DEFAULT 0,
    read_at        TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (member_id, day),
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS lastintel_readings;
