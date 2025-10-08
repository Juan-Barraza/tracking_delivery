package service

import (
	"database/sql"
	"errors"
	"time"
	"tracking-postgis/internal/model"
	"tracking-postgis/internal/repository"
	"tracking-postgis/internal/utils"

	"github.com/twpayne/go-geom"
)

type ITrackServcie interface {
	CreateTrack(deviceId string, lat, lon float64) (*model.TrackResponse, error)
	GetLatestTrack(deviceId string) (*model.TrackResponse, error)
	GetTracksByPoligon(wkt string) ([]model.TrackResponse, error)
}

var ErrGeneratePoint = errors.New("error to generate point")
var ErrCreateTrack = errors.New("error to createTrack")
var ErrGetTrack = errors.New("error to get track")
var ErrGetTracks = errors.New("error to get tracks")
var ErrTrackNotFound = errors.New("error Track not found")

type ServiceTrack struct {
	repo repository.ITrackRepository
}

func NewServiceTrack(repo repository.ITrackRepository) *ServiceTrack {
	return &ServiceTrack{repo: repo}
}

func (s *ServiceTrack) CreateTrack(deviceId string, lat, lon float64) (*model.TrackResponse, error) {
	uuid := utils.GenUUID()
	pointGeo, err := geom.NewPoint(geom.XY).SetSRID(4326).SetCoords(geom.Coord{lon, lat})
	if err != nil {
		return nil, ErrGeneratePoint
	}

	track := &model.Track{
		ID:        uuid,
		DeviceID:  deviceId,
		TimeStamp: time.Now().UTC(),
		Location:  pointGeo,
	}

	if err := s.repo.InsertTrack(track); err != nil {
		return nil, ErrCreateTrack
	}

	coords := track.Location.Coords()
	trackResponse := &model.TrackResponse{
		ID:        track.ID,
		DeviceID:  track.DeviceID,
		TimeStamp: track.TimeStamp,
		Longitude: coords.X(),
		Latitude:  coords.Y(),
	}

	return trackResponse, nil
}

func (s *ServiceTrack) GetLatestTrack(deviceId string) (*model.TrackResponse, error) {
	track, err := s.repo.FindLatestTrack(deviceId)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrTrackNotFound
		}
		return nil, ErrGetTrack
	}

	coords := track.Location.Coords()

	trackResponse := &model.TrackResponse{
		ID:        track.ID,
		DeviceID:  track.DeviceID,
		TimeStamp: track.TimeStamp,
		Longitude: coords.X(),
		Latitude:  coords.Y(),
	}

	return trackResponse, nil
}

func (s *ServiceTrack) GetTracksByPoligon(wkt string) ([]model.TrackResponse, error) {
	tracks, err := s.repo.GetTracksByPoligon(wkt)
	if err != nil {
		return nil, ErrGetTracks
	}

	var traksResponses []model.TrackResponse
	for _, track := range tracks {
		coords := track.Location.Coords()
		trackResponse := &model.TrackResponse{
			ID:        track.ID,
			DeviceID:  track.DeviceID,
			TimeStamp: track.TimeStamp,
			Longitude: coords.X(),
			Latitude:  coords.Y(),
		}

		traksResponses = append(traksResponses, *trackResponse)
	}

	return traksResponses, nil
}
