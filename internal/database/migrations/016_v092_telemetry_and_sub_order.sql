ALTER TABLE inbounds ADD COLUMN sub_order INTEGER NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS telemetry_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    recorded_at_unix BIGINT NOT NULL,
    recorded_at TEXT NOT NULL,
    cpu_usage REAL NOT NULL DEFAULT 0,
    ram_usage REAL NOT NULL DEFAULT 0,
    swap_usage REAL NOT NULL DEFAULT 0,
    disk_usage REAL NOT NULL DEFAULT 0,
    rx_bytes BIGINT NOT NULL DEFAULT 0,
    tx_bytes BIGINT NOT NULL DEFAULT 0,
    tcp_connections INTEGER NOT NULL DEFAULT 0,
    udp_connections INTEGER NOT NULL DEFAULT 0,
    online_clients INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_telemetry_snapshots_unix ON telemetry_snapshots(recorded_at_unix);
