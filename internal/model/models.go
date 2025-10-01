package model

import (
	"time"

	"github.com/twpayne/go-geom"
)

type Track struct {
	ID        string
	DeviceID  string
	TimeStamp time.Time
	Location  *geom.Point
}

type Device struct {
	ID     string
	Name   string
	Serial string
}

type TrackResponse struct {
	ID        string    `json:"id"`
	DeviceID  string    `json:"device_id"`
	TimeStamp time.Time `json:"timestamp"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
}
