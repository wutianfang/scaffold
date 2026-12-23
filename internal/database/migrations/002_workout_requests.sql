-- Only the hash and receipt are kept. Training text stays in the business tables.
CREATE TABLE workout_requests (
    id INTEGER PRIMARY KEY,
    request_id TEXT NOT NULL UNIQUE,
    payload_hash TEXT NOT NULL,
    receipt TEXT NOT NULL CHECK(json_valid(receipt)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);
