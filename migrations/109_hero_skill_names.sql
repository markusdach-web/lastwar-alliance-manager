-- +goose Up

-- The game's German names of a hero's four skills, in the order of member_hero_levels
-- ('' = not known yet). An officer adds them through PUT /api/heroes/{id}/skills.
-- +goose StatementBegin
ALTER TABLE heroes ADD COLUMN skill1 TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE heroes ADD COLUMN skill2 TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE heroes ADD COLUMN skill3 TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE heroes ADD COLUMN skill4 TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
ALTER TABLE heroes DROP COLUMN skill4;
ALTER TABLE heroes DROP COLUMN skill3;
ALTER TABLE heroes DROP COLUMN skill2;
ALTER TABLE heroes DROP COLUMN skill1;
