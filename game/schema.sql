CREATE TABLE IF NOT EXISTS players (
    id serial PRIMARY KEY,
    token_hash bytea UNIQUE NOT NULL,
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 18),
    revision integer NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS tiles (
    id integer PRIMARY KEY CHECK (id BETWEEN 0 AND 1023),
    owner_id integer REFERENCES players(id),
    version integer NOT NULL DEFAULT 0,
    unlock_at timestamptz NOT NULL DEFAULT to_timestamp(0)
);

INSERT INTO tiles(id) SELECT generate_series(0, 1023)
ON CONFLICT DO NOTHING;
