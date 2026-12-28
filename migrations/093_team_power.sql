-- +goose Up

-- Combat power per team (T1–T4) of each member, change-only like the other member
-- histories. squad_power_history holds one figure per member and stays the main squad's.
-- power is in full units (40.16M is stored as 40160000).
CREATE TABLE IF NOT EXISTS team_power_history (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    member_id   INTEGER NOT NULL,
    team        INTEGER NOT NULL CHECK(team BETWEEN 1 AND 4),
    power       INTEGER NOT NULL,
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    source      TEXT NOT NULL DEFAULT 'manual',
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_team_power_history_member ON team_power_history(member_id, team, recorded_at DESC);

-- What each team is built from: a troop type, or a hybrid named after its main type.
CREATE TABLE IF NOT EXISTS member_team_types (
    member_id INTEGER NOT NULL,
    team      INTEGER NOT NULL CHECK(team BETWEEN 1 AND 4),
    type      TEXT    NOT NULL,
    PRIMARY KEY (member_id, team),
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS member_team_types;
DROP TABLE IF EXISTS team_power_history;
