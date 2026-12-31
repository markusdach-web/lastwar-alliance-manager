-- +goose Up

-- Lineups an officer suggests to a member. The member's own lineup (member_team_heroes)
-- changes only when the member accepts one. heroes is the [team][slot] array of hero ids
-- the API speaks; author is a name, not an id, so it outlives the account.
CREATE TABLE IF NOT EXISTS lineup_suggestions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    member_id  INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    author     TEXT NOT NULL,
    heroes     TEXT NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_lineup_suggestions_member ON lineup_suggestions(member_id);

-- +goose Down
DROP TABLE IF EXISTS lineup_suggestions;
