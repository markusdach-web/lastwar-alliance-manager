-- +goose Up
-- view_alliance opens the app beyond a member's own profile. Every rank starts with it, so
-- nothing changes until an admin takes it away from a rank.
-- +goose StatementBegin
UPDATE rank_permissions
SET permissions = json_set(permissions, '$.view_alliance', json('true'))
WHERE json_valid(permissions);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE rank_permissions SET permissions = json_remove(permissions, '$.view_alliance') WHERE json_valid(permissions);
-- +goose StatementEnd
