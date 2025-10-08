package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func SetDB() (*sql.DB, error) {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	userDB := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, userDB, password, dbname)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("error al conectar con la base de datos: %w", err)
	}

	return db, nil
}

func CreateTable(db *sql.DB) error {
	tables := `CREATE EXTENSION IF NOT EXISTS postgis;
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
					);

					CREATE TABLE IF NOT EXISTS delivery_stops (
						id VARCHAR(100) PRIMARY KEY, 
						delivery_id TEXT NOT NULL,                     
						device_id TEXT NOT NULL,    
						stop_time TIMESTAMP WITH TIME ZONE NOT NULL,                  
						stop_type VARCHAR(50) NOT NULL,                
						stop_location GEOGRAPHY(Point, 4326) NOT NULL
					);
					
					CREATE INDEX IF NOT EXISTS idx_delivery_stop_location ON delivery_stops USING GIST (stop_location);

					CREATE INDEX IF NOT EXISTS tracks_location_idx ON tracks USING GIST (location);
`
	_, err := db.Exec(tables)
	if err != nil {
		return err
	}

	log.Println("Tables created successfull")

	return nil
}
