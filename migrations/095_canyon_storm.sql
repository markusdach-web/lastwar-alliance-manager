-- +goose Up

-- Canyon Storm: like Desert Storm, each task force fights its own battle and gets its own
-- ranked mail, so an occurrence carries schedule_events.task_force (081) and the same
-- one-per-task-force-per-date index applies. No weekday rule and no generator: occurrences
-- are created by hand or from the recording screen.
--
-- An install that already made the type by hand keeps its row, promoted in place, so the
-- events recorded on it stay. The rename is skipped if another row holds the name.
-- +goose StatementBegin
UPDATE schedule_event_types
SET short_name = 'CS',
    name       = CASE WHEN EXISTS (SELECT 1 FROM schedule_event_types o
                                   WHERE o.name = 'Canyon Storm' AND o.id != schedule_event_types.id)
                      THEN name ELSE 'Canyon Storm' END,
    is_system  = 1,
    active     = 1,
    has_level  = 0,
    baseline_level = NULL,
    max_level  = NULL
WHERE id = (SELECT id FROM schedule_event_types WHERE name = 'Canyon Storm' LIMIT 1)
  AND NOT EXISTS (SELECT 1 FROM schedule_event_types WHERE short_name = 'CS' AND name != 'Canyon Storm');
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO schedule_event_types (name, short_name, icon, is_system, active, sort_order, has_level, announce)
SELECT 'Canyon Storm', 'CS', '🏞️', 1, 1, 3, 0, 1
WHERE NOT EXISTS (SELECT 1 FROM schedule_event_types WHERE short_name = 'CS' OR name = 'Canyon Storm');
-- +goose StatementEnd

-- Tracked under the 'role' rule: nobody is ever counted as missing unless an officer set the
-- lineup on that board.
-- +goose StatementBegin
INSERT INTO participation_types (event_type_id, absence_rule, strike_type)
SELECT id, 'role', 'storm_no_show' FROM schedule_event_types
WHERE short_name = 'CS' AND name = 'Canyon Storm' AND id NOT IN (SELECT event_type_id FROM participation_types);
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO participation_trackables (event_type_id, key, label, sort_order)
SELECT id, 'points', 'Total Points', 0 FROM schedule_event_types
WHERE short_name = 'CS' AND name = 'Canyon Storm'
  AND NOT EXISTS (SELECT 1 FROM participation_trackables pt WHERE pt.event_type_id = schedule_event_types.id AND pt.key = 'points');
-- +goose StatementEnd

-- +goose Down
-- The type, its events and its boards stay: removing them would delete recorded results.
SELECT 1;
