-- +goose Up

-- When an external alliance's power and kills came from lastintel.io, the moment they were
-- fetched. lastintel asks for that time beside its figures. NULL: from anywhere else.
ALTER TABLE external_alliances ADD COLUMN lastintel_at TIMESTAMP;

-- Figures from another source replace lastintel's, whichever path writes them.
-- +goose StatementBegin
CREATE TRIGGER external_alliances_lastintel_at AFTER UPDATE OF power, kills ON external_alliances
WHEN NEW.lastintel_at IS NOT NULL AND NEW.lastintel_at IS OLD.lastintel_at
 AND (NEW.power IS NOT OLD.power OR NEW.kills IS NOT OLD.kills)
BEGIN
    UPDATE external_alliances SET lastintel_at = NULL WHERE id = NEW.id;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS external_alliances_lastintel_at;
ALTER TABLE external_alliances DROP COLUMN lastintel_at;
