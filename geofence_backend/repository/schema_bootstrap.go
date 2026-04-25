package repository

import (
	"database/sql"
	"fmt"
	"sync"
)

var bootstrapOnce sync.Once

func ensureRepositorySchema(db *sql.DB) {
	bootstrapOnce.Do(func() {
		statements := []string{
			`CREATE TABLE IF NOT EXISTS categories (
				id SERIAL PRIMARY KEY,
				name TEXT UNIQUE NOT NULL
			)`,
			`INSERT INTO categories (name) VALUES
				('delivery_zone'),
				('restricted_zone'),
				('toll_zone'),
				('customer_area')
			 ON CONFLICT (name) DO NOTHING`,
			`DO $$
			BEGIN
				IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'vehicle_type') THEN
					CREATE TYPE vehicle_type AS ENUM ('truck', 'car', 'bike', 'van', 'bus', 'motorcycle');
				END IF;
			END
			$$`,
			`DO $$
			BEGIN
				IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'event_type') THEN
					CREATE TYPE event_type AS ENUM ('entry', 'exit');
				END IF;
			END
			$$`,
			`CREATE TABLE IF NOT EXISTS geofences (
				id SERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				description TEXT,
				coordinates JSONB NOT NULL,
				category_id INTEGER REFERENCES categories(id),
				created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
			)`,
			`CREATE TABLE IF NOT EXISTS vehicles (
				id SERIAL PRIMARY KEY,
				vehicle_number TEXT UNIQUE NOT NULL,
				driver_name TEXT NOT NULL,
				vehicle_type vehicle_type NOT NULL,
				phone_number TEXT,
				status TEXT,
				created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
			)`,
			`CREATE TABLE IF NOT EXISTS vehicle_location (
				id SERIAL PRIMARY KEY,
				vehicle_id INTEGER NOT NULL REFERENCES vehicles(id),
				latitude DECIMAL(10, 8) NOT NULL,
				longitude DECIMAL(11, 8) NOT NULL,
				current_geofences_id JSONB,
				timestamp TIMESTAMP WITH TIME ZONE NOT NULL
			)`,
			`CREATE TABLE IF NOT EXISTS events (
				event_id SERIAL PRIMARY KEY,
				vehicle_id INTEGER NOT NULL REFERENCES vehicles(id),
				geofence_id INTEGER NOT NULL REFERENCES geofences(id),
				event_type event_type NOT NULL,
				latitude DECIMAL(10, 8) NOT NULL,
				longitude DECIMAL(11, 8) NOT NULL,
				timestamp TIMESTAMP WITH TIME ZONE NOT NULL
			)`,
			`CREATE TABLE IF NOT EXISTS alerts (
				alert_id SERIAL PRIMARY KEY,
				vehicle_id TEXT NOT NULL,
				geofence_id TEXT NOT NULL,
				event_type event_type NOT NULL,
				status TEXT NOT NULL DEFAULT 'active' CHECK (status = 'active'),
				created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
			)`,
		}

		for _, stmt := range statements {
			if _, err := db.Exec(stmt); err != nil {
				fmt.Printf("Schema bootstrap error: %v\nStatement: %s\n", err, stmt)
				return
			}
		}
	})
}
