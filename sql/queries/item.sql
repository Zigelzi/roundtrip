-- Keep query files ASCII-only: a multi-byte character (even in a comment)
-- made sqlc slice the following queries at the wrong offsets.

-- name: ListTripItems :many
SELECT id, family_member_id, name, quantity, status
FROM item
WHERE trip_id = ?
ORDER BY id;

-- name: ListItemNames :many
-- Names used on any trip, suggested when adding items so names get reused.
-- One spelling per name ignoring case (Sunscreen and sunscreen become one).
SELECT CAST(MIN(name) AS TEXT) AS name
FROM item
GROUP BY name_key
ORDER BY name_key;

-- name: CreateItem :one
INSERT INTO item (trip_id, family_member_id, name, name_key, quantity)
VALUES (?, ?, ?, ?, ?)
RETURNING id;

-- name: GetItemIDByKey :one
-- The saved item behind a unique violation (a double-tapped Add).
SELECT id
FROM item
WHERE trip_id = ? AND family_member_id = ? AND name_key = ?;

-- name: MoveItemStatus :one
-- One step of the lifecycle (08 Scope 6): the item moves only if it is in the
-- status the step starts from, so a parent whose page is out of date cannot
-- move an item backwards or two steps at once. The check lives in the UPDATE
-- so two phones tapping at once cannot both win. Scoped to the trip for the
-- same reason DeleteItem is: an item id from another trip must not be
-- reachable through this trip's page. No row means nothing moved, either
-- because the item is gone or because it was in another status (see
-- GetItemOwner).
UPDATE item
SET status = sqlc.arg(to_status)
WHERE id = sqlc.arg(id) AND trip_id = sqlc.arg(trip_id) AND status = sqlc.arg(from_status)
RETURNING family_member_id;

-- name: GetItemOwner :one
-- Whose list to re-render when a step moved nothing. No row means the item
-- is not on this trip (removed, or an id from another trip).
SELECT family_member_id
FROM item
WHERE id = ? AND trip_id = ?;

-- name: DeleteItem :one
-- Scoped to the trip so an item can't be removed through another trip's URL.
DELETE FROM item
WHERE id = ? AND trip_id = ?
RETURNING family_member_id;

-- name: UpdateItem :one
-- Scoped to the trip like DeleteItem. Name and quantity change; the status
-- does not, so a packed item stays packed (04/R2, 15/S8). No row means the
-- item is not on this trip.
UPDATE item
SET name = ?, name_key = ?, quantity = ?
WHERE id = ? AND trip_id = ?
RETURNING family_member_id;
