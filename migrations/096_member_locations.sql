-- +goose Up

-- Where a member lives, as coarse as they told the alliance: a postcode area, a town
-- (postcode empty) or only a country (place empty, no coordinates). Never an address.
CREATE TABLE IF NOT EXISTS member_locations (
    member_id  INTEGER PRIMARY KEY,
    country    TEXT NOT NULL CHECK(length(country) = 2),
    postcode   TEXT NOT NULL DEFAULT '',
    place      TEXT NOT NULL DEFAULT '',
    lat        REAL,
    lon        REAL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK ((place = '') = (lat IS NULL) AND (lat IS NULL) = (lon IS NULL)),
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS member_locations;
