-- +goose Up

-- A member's own profile photo, uploaded in the app; it takes the place of the LastRank one.
-- hash names the bytes, so a page can cache a photo until it changes.
CREATE TABLE IF NOT EXISTS member_photos (
    member_id  INTEGER PRIMARY KEY,
    mime       TEXT NOT NULL,
    data       BLOB NOT NULL,
    hash       TEXT NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS member_photos;
