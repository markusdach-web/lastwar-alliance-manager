-- +goose Up

-- How far a member's heroes are: the level of the hero's exclusive weapon and of its four
-- skills, in the order the game shows them. 0 = not entered; -1 = the game shows "Max"
-- instead of a number.
CREATE TABLE IF NOT EXISTS member_hero_levels (
    member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    hero_id   INTEGER NOT NULL REFERENCES heroes(id),
    weapon    INTEGER NOT NULL DEFAULT 0,
    skill1    INTEGER NOT NULL DEFAULT 0,
    skill2    INTEGER NOT NULL DEFAULT 0,
    skill3    INTEGER NOT NULL DEFAULT 0,
    skill4    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (member_id, hero_id)
);

-- +goose Down
DROP TABLE IF EXISTS member_hero_levels;
