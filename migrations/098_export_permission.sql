-- +goose Up
-- Exports get a permission of their own (export_data). Until now anyone who could open a page
-- could export its tables; from here on only R4 and R5 can, until an admin changes it.
-- +goose StatementBegin
UPDATE rank_permissions
SET permissions = json_set(permissions, '$.export_data', json(CASE WHEN rank IN ('R4', 'R5') THEN 'true' ELSE 'false' END))
WHERE json_valid(permissions);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE rank_permissions SET permissions = json_remove(permissions, '$.export_data') WHERE json_valid(permissions);
-- +goose StatementEnd
