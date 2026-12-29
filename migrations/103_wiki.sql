-- +goose Up

-- The alliance's own knowledge base. body is the light markup static/wiki.js renders. version
-- rises on every save, so an editor that loaded an older text is refused, not overwritten.
CREATE TABLE IF NOT EXISTS wiki_pages (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    title      TEXT    NOT NULL COLLATE NOCASE UNIQUE,
    category   TEXT    NOT NULL DEFAULT '',
    body       TEXT    NOT NULL DEFAULT '',
    pinned     INTEGER NOT NULL DEFAULT 0,
    version    INTEGER NOT NULL DEFAULT 1,
    updated_by INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Every saved state of a page, the current one included.
CREATE TABLE IF NOT EXISTS wiki_versions (
    page_id  INTEGER NOT NULL,
    version  INTEGER NOT NULL,
    title    TEXT    NOT NULL,
    category TEXT    NOT NULL DEFAULT '',
    body     TEXT    NOT NULL,
    saved_by INTEGER,
    saved_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (page_id, version),
    FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE CASCADE
);

-- Pictures shown in pages as ![text](img:<id>). The same bytes are stored once.
CREATE TABLE IF NOT EXISTS wiki_images (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    hash       TEXT    NOT NULL UNIQUE,
    mime       TEXT    NOT NULL,
    data       BLOB    NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- R3 and up read, R4 and R5 write.
-- +goose StatementBegin
UPDATE rank_permissions
SET permissions = json_set(permissions,
    '$.view_wiki',   json(CASE WHEN rank IN ('R3', 'R4', 'R5') THEN 'true' ELSE 'false' END),
    '$.manage_wiki', json(CASE WHEN rank IN ('R4', 'R5') THEN 'true' ELSE 'false' END))
WHERE json_valid(permissions);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE rank_permissions SET permissions = json_remove(permissions, '$.view_wiki', '$.manage_wiki') WHERE json_valid(permissions);
-- +goose StatementEnd
DROP TABLE IF EXISTS wiki_images;
DROP TABLE IF EXISTS wiki_versions;
DROP TABLE IF EXISTS wiki_pages;
