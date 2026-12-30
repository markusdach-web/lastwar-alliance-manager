-- +goose Up

-- Where a Desert Storm starter fights: a building key of stormPosts (handlers_storm_weeks.go),
-- '' while none is chosen.
ALTER TABLE storm_week_slots ADD COLUMN post TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE storm_week_slots DROP COLUMN post;
