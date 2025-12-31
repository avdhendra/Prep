CREATE TABLE IF NOT EXISTS device_models (id TEXT PRIMARY KEY, name TEXT NOT NULL, manufacturer TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS device_firmware (id TEXT PRIMARY KEY, model_id TEXT REFERENCES device_models(id), version TEXT NOT NULL, released_at TIMESTAMPTZ);
CREATE TABLE IF NOT EXISTS fleets (id TEXT PRIMARY KEY, tenant_id TEXT REFERENCES tenants(id), name TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS devices (id TEXT PRIMARY KEY, model TEXT, fleet_id TEXT REFERENCES fleets(id), status TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS fleet_devices (fleet_id TEXT REFERENCES fleets(id), device_id TEXT REFERENCES devices(id), PRIMARY KEY(fleet_id, device_id));
CREATE TABLE IF NOT EXISTS maintenance_records (id TEXT PRIMARY KEY, device_id TEXT REFERENCES devices(id), performed_at TIMESTAMPTZ, notes TEXT);
