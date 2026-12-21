-- +goose Up
-- Item numbers are never reused (spec/milestones/20-added-now.md, code review
-- round 1). Without AUTOINCREMENT, SQLite gives a new row the highest id in
-- the table plus one, so removing the newest item frees its number for the
-- next one. The add view carries the ids of the items a visit added in its
-- address, and a reused number would make an item someone else added show as
-- "Added now". AUTOINCREMENT makes SQLite remember the highest id it ever
-- gave out (in sqlite_sequence) and never go below it.
--
-- SQLite cannot add AUTOINCREMENT to an existing table, so the table is
-- rebuilt: the same columns in the same order, the same rules, every item
-- copied with its id. No other table references item, so dropping the old one
-- breaks no link. Goose runs this in one transaction: if any step fails,
-- nothing changes.
CREATE TABLE item_new (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    trip_id          INTEGER NOT NULL REFERENCES trip (id) ON DELETE CASCADE,
    family_member_id INTEGER NOT NULL REFERENCES family_member (id),
    name             TEXT    NOT NULL,
    name_key         TEXT    NOT NULL,
    quantity         INTEGER NOT NULL CHECK (quantity >= 1),
    status           TEXT    NOT NULL DEFAULT 'planned',
    UNIQUE (trip_id, family_member_id, name_key)
);
INSERT INTO item_new (id, trip_id, family_member_id, name, name_key, quantity, status)
SELECT id, trip_id, family_member_id, name, name_key, quantity, status FROM item;
DROP TABLE item;
ALTER TABLE item_new RENAME TO item;
CREATE INDEX item_trip_id ON item (trip_id);

-- +goose Down
CREATE TABLE item_old (
    id               INTEGER PRIMARY KEY,
    trip_id          INTEGER NOT NULL REFERENCES trip (id) ON DELETE CASCADE,
    family_member_id INTEGER NOT NULL REFERENCES family_member (id),
    name             TEXT    NOT NULL,
    name_key         TEXT    NOT NULL,
    quantity         INTEGER NOT NULL CHECK (quantity >= 1),
    status           TEXT    NOT NULL DEFAULT 'planned',
    UNIQUE (trip_id, family_member_id, name_key)
);
INSERT INTO item_old (id, trip_id, family_member_id, name, name_key, quantity, status)
SELECT id, trip_id, family_member_id, name, name_key, quantity, status FROM item;
DROP TABLE item;
ALTER TABLE item_old RENAME TO item;
CREATE INDEX item_trip_id ON item (trip_id);
