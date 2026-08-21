package store

const schema = `
CREATE TABLE IF NOT EXISTS arrays (
 id TEXT PRIMARY KEY, name TEXT NOT NULL, latitude REAL NOT NULL, longitude REAL NOT NULL,
 max_range_meters REAL NOT NULL, min_snr REAL NOT NULL, max_gap_seconds INTEGER NOT NULL,
 retention_seconds INTEGER NOT NULL, created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS observations (
 id TEXT PRIMARY KEY, array_id TEXT NOT NULL REFERENCES arrays(id), observed_at TEXT NOT NULL,
 bearing_deg REAL NOT NULL, range_meters REAL NOT NULL, depth_meters REAL NOT NULL,
 snr REAL NOT NULL, received_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS observations_array_time ON observations(array_id, observed_at);
CREATE TABLE IF NOT EXISTS tracks (
 id TEXT PRIMARY KEY, array_id TEXT NOT NULL REFERENCES arrays(id), status TEXT NOT NULL,
 first_seen TEXT NOT NULL, last_seen TEXT NOT NULL, last_bearing_deg REAL NOT NULL,
 last_range REAL NOT NULL, last_depth REAL NOT NULL, hits INTEGER NOT NULL, misses INTEGER NOT NULL,
 point_count INTEGER NOT NULL, updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS tracks_array_status ON tracks(array_id, status);
CREATE TABLE IF NOT EXISTS track_points (
 track_id TEXT NOT NULL REFERENCES tracks(id), observation_id TEXT NOT NULL REFERENCES observations(id),
 score REAL NOT NULL, review INTEGER NOT NULL, created_at TEXT NOT NULL, PRIMARY KEY(track_id, observation_id)
);
CREATE INDEX IF NOT EXISTS track_points_time ON track_points(created_at);
CREATE TABLE IF NOT EXISTS anomalies (
 id TEXT PRIMARY KEY, track_id TEXT NOT NULL REFERENCES tracks(id), kind TEXT NOT NULL,
 severity TEXT NOT NULL, observed_at TEXT NOT NULL, evidence TEXT NOT NULL, confirmed INTEGER NOT NULL,
 created_at TEXT NOT NULL, UNIQUE(track_id, kind, observed_at)
);
CREATE TABLE IF NOT EXISTS reviews (
 observation_id TEXT PRIMARY KEY REFERENCES observations(id), reason TEXT NOT NULL, created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS observations_time ON observations(observed_at);
CREATE TABLE IF NOT EXISTS metadata (key TEXT PRIMARY KEY, value TEXT NOT NULL);
`
