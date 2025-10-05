CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE IF NOT EXISTS devices (
    id VARCHAR(100) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    serial VARCHAR(255) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS tracks (
    id VARCHAR(100) PRIMARY KEY,
    device_id VARCHAR(100) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    location GEOGRAPHY(POINT, 4326) NOT NULL,
    CONSTRAINT fk_device
        FOREIGN KEY (device_id)
        REFERENCES devices(id)
)

CREATE TABLE delivery_stops (
    id VARCHAR(100) PRIMARY KEY, 
    delivery_id TEXT NOT NULL,                     
    device_id TEXT NOT NULL,       
    stop_time TIMESTAMP WITH TIME ZONE NOT NULL,                
    stop_type VARCHAR(50) NOT NULL,                
    stop_location GEOGRAPHY(POINT, 4326) NOT NULL,
);

CREATE INDEX IF NOT EXISTS idx_delivery_stop_location ON delivery_stops USING GIST (stop_location);

CREATE INDEX IF NOT EXISTS tracks_location_idx ON tracks USING GIST (location);



-- seleccionar siempre el ultimo track para en tiempo real
SELECT 
	id, 
	device_id, 
    timestamp, 
	ST_AsBinary(location) 
FROM tracks 
WHERE device_id = $1 
ORDER BY timestamp DESC 
LIMIT 1;




SELECT id, device_id, timestamp, ST_AsBinary(location)
FROM tracks
WHERE id IN (
    -- Esta subconsulta encuentra el ID del track más reciente para CADA device_id.
    SELECT (array_agg(id ORDER BY timestamp DESC))[1]
    FROM tracks
    GROUP BY device_id
)
AND ST_Within(location, ST_GeomFromText($1, 4326)::geography)







-- esto se inserta manual

-- Insertar Dispositivo 1 (Un camión)
INSERT INTO devices (id, name, serial) VALUES
('DEVICE-42', 'Camión de Entrega R1', 'SERIAL-C42A');

-- Insertar Dispositivo 2 (Una motocicleta)
INSERT INTO devices (id, name, serial) VALUES
('MOTO-31', 'Motocicleta Rastreable', 'SERIAL-M31B');

-- Insertar Dispositivo 3 (Un Bus)
INSERT INTO devices (id, name, serial) VALUES
('BUS-10', 'Ruta Norte 10', 'SERIAL-B10N');

-- Insertar Dispositivo 4 (Una Scooter)
INSERT INTO devices (id, name, serial) VALUES
('SCOOTER-05', 'Entrega Rápida 5', 'SERIAL-S05R');
