-- +goose Up

-- A hero's second picture: the look the game gives it once its exclusive weapon is level 30.
-- hash30 '' = none uploaded.
-- +goose StatementBegin
ALTER TABLE heroes ADD COLUMN mime30 TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE heroes ADD COLUMN data30 BLOB;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE heroes ADD COLUMN hash30 TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
ALTER TABLE heroes DROP COLUMN hash30;
ALTER TABLE heroes DROP COLUMN data30;
ALTER TABLE heroes DROP COLUMN mime30;
