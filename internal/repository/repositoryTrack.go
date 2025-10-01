package repository

import (
	"database/sql"
	"encoding/binary"
	"fmt"
	"log"
	"tracking-postgis/internal/model"

	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-geom/encoding/wkb"
)

type ITrackRepository interface {
	InsertTrack(t *model.Track) error
	FindLatestTrack(deviceID string) (*model.Track, error)
	// GetDistance()
	GetTracksByPoligon(wkt string) ([]model.Track, error)
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) InsertTrack(t *model.Track) error {
	const insertTrackSQL = `INSERT INTO tracks (id, device_id, timestamp, location) 
							VALUES ($1, $2, $3, ST_GeomFromWKB($4::bytea, 4326)::geography)` // hacerle el cast a l tipo de dato

	locationWKB, err := wkb.Marshal(t.Location, binary.LittleEndian)
	if err != nil {
		return fmt.Errorf("error al convertir geometría: %w", err)
	}

	_, err = r.db.Exec(
		insertTrackSQL,
		t.ID,
		t.DeviceID,
		t.TimeStamp,
		locationWKB, // espera el formato WKB(ELL-KNOWN BINARY)
	)
	if err != nil {
		log.Println("error to insert track ", err)
		return fmt.Errorf("error al insertar track: %w", err)
	}
	return nil
}

func (r *Repository) FindLatestTrack(deviceID string) (*model.Track, error) {
	var track model.Track
	var locationBytes []byte

	query := `SELECT 
				id, 
				device_id, 
				timestamp, 
				ST_AsBinary(location) 
			FROM tracks 
			WHERE device_id = $1 
			ORDER BY timestamp DESC 
			LIMIT 1`
	err := r.db.QueryRow(query, deviceID).Scan(
		&track.ID,
		&track.DeviceID,
		&track.TimeStamp,
		&locationBytes,
	)

	if err != nil {
		log.Println("error to get track ", err)
		return nil, err
	}

	geomPoint, err := wkb.Unmarshal(locationBytes)
	if err != nil {
		log.Printf("error al decodificar geometría: %v", err)
		return nil, err
	}

	point, ok := geomPoint.(*geom.Point)
	if !ok {
		log.Printf("la geometría no es un Point")
		return nil, err
	}

	track.Location = point
	return &track, nil
}

func (r *Repository) GetTracksByPoligon(wkt string) ([]model.Track, error) {
	var tracks []model.Track
	query := `SELECT id, device_id, timestamp, ST_AsBinary(location)
				FROM tracks
				WHERE id IN (
    				SELECT (array_agg(id ORDER BY timestamp DESC))[1]
					FROM tracks
					GROUP BY device_id
				)
				AND ST_Covers(ST_GeomFromText($1, 4326)::geography, location)`

	rows, err := r.db.Query(query, wkt)
	log.Println("CONSULTANDO....")
	if err != nil {
		log.Println("error to get tracks ", err)
		return nil, err
	}

	log.Println("ANTES DE ENTRAR AL LOOP....")
	for rows.Next() {
		log.Println("ENTRANDO AL LOOP.....")
		var track model.Track
		var locationBytes []byte
		if err := rows.Scan(
			&track.ID,
			&track.DeviceID,
			&track.TimeStamp,
			&locationBytes); err != nil {
			return nil, err
		}
		log.Println("ESCANEANDO EN EL LOOP")

		log.Printf("LA DATA VIENE VACIA DESDE DB: %v", track)

		geomPoint, err := wkb.Unmarshal(locationBytes)
		if err != nil {
			log.Printf("error al decodificar geometría: %v", err)
			return nil, err
		}

		log.Println("OBTENEMOS GEOM.T")

		point, ok := geomPoint.(*geom.Point)
		if !ok {
			log.Printf("la geometría no es un Point")
			return nil, err
		}

		track.Location = point
		tracks = append(tracks, track)
	}

	if err := rows.Err(); err != nil {
		log.Printf("error to scan rows: %v", err)
		return nil, err
	}

	return tracks, nil
}
