drop table if exists alerts;
drop table if exists events;
drop table if exists vehicle_location;
drop table if exists geofences;
drop table if exists categories;
drop table if exists vehicles;
drop type if exists event_type;
drop type if exists vehicle_type;

CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL
);

INSERT INTO categories (name) VALUES
('delivery_zone'), ('restricted_zone'), ('toll_zone'), ('customer_area');

CREATE TABLE geofences (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    coordinates JSONB NOT NULL,
    category_id INTEGER REFERENCES categories(id), -- Storing only the ID
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

create type vehicle_type as enum
('truck', 'car', 'bike', 'van', 'bus', 'motorcycle');

create table vehicles (
    id SERIAL PRIMARY KEY,
    vehicle_number TEXT UNIQUE NOT NULL,
    driver_name TEXT NOT NULL,
    vehicle_type vehicle_type NOT NULL,
    phone_number TEXT,
    status TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

create table vehicle_location (
    id SERIAL PRIMARY KEY,
    vehicle_id INTEGER NOT NULL REFERENCES vehicles(id),
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    current_geofences_id JSONB,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL
);

create type event_type as enum ('entry', 'exit');

create table events (
    event_id SERIAL PRIMARY KEY,
    vehicle_id INTEGER NOT NULL REFERENCES vehicles(id),
    geofence_id INTEGER NOT NULL REFERENCES geofences(id),
    event_type event_type NOT NULL,
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL
);

create table alerts (
    alert_id SERIAL PRIMARY KEY,
    vehicle_id TEXT NOT NULL,
    geofence_id TEXT NOT NULL,
    event_type event_type NOT NULL,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status = 'active'),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);