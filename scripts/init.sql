-- Initialize PostGIS extension
CREATE EXTENSION IF NOT EXISTS postgis;

-- Create earthquakes table
CREATE TABLE IF NOT EXISTS earthquakes (
    id SERIAL PRIMARY KEY,
    earthquake_id VARCHAR(50) UNIQUE NOT NULL,
    datetime TIMESTAMP WITH TIME ZONE NOT NULL,
    latitude DECIMAL(10, 7) NOT NULL,
    longitude DECIMAL(10, 7) NOT NULL,
    depth DECIMAL(6, 2) NOT NULL,
    magnitude DECIMAL(3, 1) NOT NULL,
    location VARCHAR(200),
    intensity_max INTEGER,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    source VARCHAR(50) DEFAULT 'CWB',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Create intensity stations table
CREATE TABLE IF NOT EXISTS intensity_stations (
    id SERIAL PRIMARY KEY,
    earthquake_id INTEGER REFERENCES earthquakes(id) ON DELETE CASCADE,
    station_name VARCHAR(100) NOT NULL,
    station_code VARCHAR(20),
    intensity INTEGER NOT NULL,
    latitude DECIMAL(10, 7) NOT NULL,
    longitude DECIMAL(10, 7) NOT NULL,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_earthquakes_geom ON earthquakes USING GIST (geom);
CREATE INDEX IF NOT EXISTS idx_earthquakes_datetime ON earthquakes (datetime DESC);
CREATE INDEX IF NOT EXISTS idx_earthquakes_magnitude ON earthquakes (magnitude DESC);
CREATE INDEX IF NOT EXISTS idx_earthquakes_depth ON earthquakes (depth);
CREATE INDEX IF NOT EXISTS idx_intensity_stations_geom ON intensity_stations USING GIST (geom);
CREATE INDEX IF NOT EXISTS idx_intensity_stations_earthquake_id ON intensity_stations (earthquake_id);

-- Insert some sample data for testing
INSERT INTO earthquakes (earthquake_id, datetime, latitude, longitude, depth, magnitude, location, intensity_max, geom) 
VALUES 
    ('sample_001', '2024-01-01 12:00:00+08', 23.8, 121.0, 10.5, 5.2, '台灣東部海域', 4, ST_SetSRID(ST_MakePoint(121.0, 23.8), 4326)),
    ('sample_002', '2024-01-02 15:30:00+08', 24.1, 121.5, 25.0, 4.8, '花蓮縣近海', 3, ST_SetSRID(ST_MakePoint(121.5, 24.1), 4326))
ON CONFLICT (earthquake_id) DO NOTHING;