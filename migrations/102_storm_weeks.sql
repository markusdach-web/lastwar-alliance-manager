-- +goose Up

-- One battle week of Desert Storm (DS) or Canyon Storm (CS): both task forces' lineups, the
-- results, and whether the absences were booked. applied = 1 makes the week count towards
-- reliability; until then an absence mark is a draft. version rises on every save, so a page
-- that loaded an older lineup is refused instead of overwriting the newer one.
CREATE TABLE IF NOT EXISTS storm_weeks (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    kind        TEXT    NOT NULL CHECK(kind IN ('DS', 'CS')),
    battle_date TEXT    NOT NULL,
    notes       TEXT    NOT NULL DEFAULT '',
    result_a    TEXT    NOT NULL DEFAULT '' CHECK(result_a IN ('', 'win', 'loss')),
    result_b    TEXT    NOT NULL DEFAULT '' CHECK(result_b IN ('', 'win', 'loss')),
    applied     INTEGER NOT NULL DEFAULT 0,
    version     INTEGER NOT NULL DEFAULT 1,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(kind, battle_date)
);

CREATE TABLE IF NOT EXISTS storm_week_slots (
    week_id    INTEGER NOT NULL,
    task_force TEXT    NOT NULL CHECK(task_force IN ('A', 'B')),
    role       TEXT    NOT NULL CHECK(role IN ('starter', 'sub')),
    position   INTEGER NOT NULL,
    member_id  INTEGER NOT NULL,
    absent     INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (week_id, task_force, role, position),
    UNIQUE (week_id, member_id),
    FOREIGN KEY (week_id) REFERENCES storm_weeks(id) ON DELETE CASCADE,
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);

-- A ban only warns: a banned member can still be placed. It applies to every week its dates
-- touch.
CREATE TABLE IF NOT EXISTS storm_bans (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    member_id  INTEGER NOT NULL,
    from_date  TEXT    NOT NULL,
    to_date    TEXT    NOT NULL,
    desert     INTEGER NOT NULL DEFAULT 1,
    canyon     INTEGER NOT NULL DEFAULT 1,
    reason     TEXT    NOT NULL DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS storm_bans;
DROP TABLE IF EXISTS storm_week_slots;
DROP TABLE IF EXISTS storm_weeks;
