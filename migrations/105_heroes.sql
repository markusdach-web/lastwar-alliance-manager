-- +goose Up

-- The heroes a team is made of. A new one, or a picture, is added through POST /api/heroes;
-- the game's pictures are not part of the app. type is '' where it is not known.
CREATE TABLE IF NOT EXISTS heroes (
    id    INTEGER PRIMARY KEY AUTOINCREMENT,
    name  TEXT NOT NULL UNIQUE COLLATE NOCASE,
    type  TEXT NOT NULL DEFAULT '' CHECK (type IN ('', 'Tank', 'Aircraft', 'Missile')),
    mime  TEXT NOT NULL DEFAULT '',
    data  BLOB,
    hash  TEXT NOT NULL DEFAULT ''
);

INSERT INTO heroes (name, type) VALUES
    ('Kimberly', 'Tank'), ('Murphy', 'Tank'), ('Williams', 'Tank'), ('Marshall', 'Tank'), ('Stetmann', 'Tank'),
    ('Mason', 'Tank'), ('Violet', 'Tank'), ('Scarlett', 'Tank'), ('Monica', 'Tank'), ('Richard', 'Tank'),
    ('Farhad', 'Tank'), ('Gump', 'Tank'), ('Loki', 'Tank'),
    ('DVA', 'Aircraft'), ('Carlie', 'Aircraft'), ('Schuyler', 'Aircraft'), ('Morrison', 'Aircraft'), ('Lucius', 'Aircraft'),
    ('Sarah', 'Aircraft'), ('Cage', 'Aircraft'), ('Maxwell', 'Aircraft'), ('Ambolt', 'Aircraft'),
    ('Tesla', 'Missile'), ('Swift', 'Missile'), ('Fiona', 'Missile'), ('McGregor', 'Missile'), ('Adam', 'Missile'),
    ('Venom', 'Missile'), ('Elsa', 'Missile'), ('Blaz', 'Missile'), ('Kane', 'Missile');

-- Where a member's heroes stand. Slots 1-2 are the front row, 3-5 the back row; a hero
-- fights in one team only.
CREATE TABLE IF NOT EXISTS member_team_heroes (
    member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    team      INTEGER NOT NULL CHECK (team BETWEEN 1 AND 4),
    slot      INTEGER NOT NULL CHECK (slot BETWEEN 1 AND 5),
    hero_id   INTEGER NOT NULL REFERENCES heroes(id),
    PRIMARY KEY (member_id, team, slot),
    UNIQUE (member_id, hero_id)
);

-- +goose Down
DROP TABLE IF EXISTS member_team_heroes;
DROP TABLE IF EXISTS heroes;
