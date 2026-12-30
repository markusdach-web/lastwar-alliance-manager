-- +goose Up

-- The rest of a hero's screen: the levels of the exclusive weapon's three modules, and level
-- and stars of the four pieces of equipment (gun, armor, data chip, radar, in the game's
-- places: top left, top right, bottom left, bottom right). 0 = not entered.
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN module1 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN module2 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN module3 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN gear1 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN gear2 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN gear3 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN gear4 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN stars1 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN stars2 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN stars3 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE member_hero_levels ADD COLUMN stars4 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
ALTER TABLE member_hero_levels DROP COLUMN stars4;
ALTER TABLE member_hero_levels DROP COLUMN stars3;
ALTER TABLE member_hero_levels DROP COLUMN stars2;
ALTER TABLE member_hero_levels DROP COLUMN stars1;
ALTER TABLE member_hero_levels DROP COLUMN gear4;
ALTER TABLE member_hero_levels DROP COLUMN gear3;
ALTER TABLE member_hero_levels DROP COLUMN gear2;
ALTER TABLE member_hero_levels DROP COLUMN gear1;
ALTER TABLE member_hero_levels DROP COLUMN module3;
ALTER TABLE member_hero_levels DROP COLUMN module2;
ALTER TABLE member_hero_levels DROP COLUMN module1;
