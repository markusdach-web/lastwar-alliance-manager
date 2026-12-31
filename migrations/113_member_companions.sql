-- +goose Up

-- What stands beside a member's heroes: the Overlord gorilla and the drone. One row per
-- member who entered something; levels is the JSON the API speaks (companionLevels in
-- companions.go).
CREATE TABLE IF NOT EXISTS member_companions (
    member_id INTEGER PRIMARY KEY REFERENCES members(id) ON DELETE CASCADE,
    levels    TEXT NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS member_companions;
