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

type DeliveryStop struct {
	ID           string
	DeliveryID   string
	DeviceID     string
	StopTime     time.Time
	StopType     string
	StopLocation *geom.Point
}

type TrackResponse struct {
	ID        string    `json:"id"`
	DeviceID  string    `json:"device_id"`
	TimeStamp time.Time `json:"timestamp"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
}

type WebSocketMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}
