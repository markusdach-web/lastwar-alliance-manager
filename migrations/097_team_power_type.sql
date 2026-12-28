-- +goose Up

-- What the team was built from when the reading was taken: a member who swaps T2 and T3
-- shows a jump that is no growth. '' = not known.
ALTER TABLE team_power_history ADD COLUMN type TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE team_power_history DROP COLUMN type;
