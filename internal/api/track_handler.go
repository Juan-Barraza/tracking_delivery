package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"tracking-postgis/internal/model"
	"tracking-postgis/internal/service"
	"tracking-postgis/internal/utils"
	"tracking-postgis/internal/websocket"

	"github.com/gorilla/mux"
)

type Hanlder struct {
	service service.ITrackServcie
	hub     *websocket.Hub
}

func NewHandler(service service.ITrackServcie, hub *websocket.Hub) *Hanlder {
	return &Hanlder{service: service, hub: hub}
}

type TrackInput struct {
	DeviceId  string  `json:"device_id"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lon"`
}

type PolygonInput struct {
	WKT string `json:"wkt"`
}

var ErrService = errors.New("error internal server")
var ErrInvalidJSON = errors.New("invalid json")
var ErrValidateData = errors.New("device_id, longitude and latitude are require")
var ErrIdEmpty = errors.New("the id is not empty")

func (h *Hanlder) CreateTrack(w http.ResponseWriter, r *http.Request) {
	var input TrackInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.SendError(w, ErrInvalidJSON, http.StatusBadRequest)
		return
	}

	if input.DeviceId == "" || input.Latitude > 90 || input.Latitude < -90 ||
		input.Longitude > 180 || input.Longitude < -180 {
		utils.SendError(w, ErrValidateData, http.StatusBadRequest)
		return
	}

	track, err := h.service.CreateTrack(input.DeviceId, input.Latitude, input.Longitude)
	if err != nil {
		if errors.Is(err, service.ErrGeneratePoint) {
			utils.SendError(w, err, http.StatusInternalServerError)
		} else {
			utils.SendError(w, err, http.StatusInternalServerError)
		}
		return
	}

	var postMessage = model.WebSocketMessage{
		Type:    "Track_created",
		Payload: track,
	}
	h.hub.Broadcast(postMessage, nil)
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Track created successfull"})

}

func (h *Hanlder) GetLatestTrack(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	deviceId := vars["id"]

	if deviceId == "" {
		utils.SendError(w, ErrIdEmpty, http.StatusBadRequest)
		return
	}

	track, err := h.service.GetLatestTrack(deviceId)
	if err != nil {
		if errors.Is(err, service.ErrTrackNotFound) {
			utils.SendError(w, err, http.StatusNotFound)
		} else {
			utils.SendError(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(track); err != nil {
		utils.SendError(w, err, http.StatusInternalServerError)
		return
	}
}

func (h *Hanlder) GetTracksByPoligon(w http.ResponseWriter, r *http.Request) {
	var wkt PolygonInput

	if err := json.NewDecoder(r.Body).Decode(&wkt); err != nil {
		utils.SendError(w, ErrInvalidJSON, http.StatusBadRequest)
		return
	}

	tracks, err := h.service.GetTracksByPoligon(wkt.WKT)
	if err != nil {
		if errors.Is(err, service.ErrGetTracks) {
			utils.SendError(w, err, http.StatusInternalServerError)
		} else {
			utils.SendError(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(tracks); err != nil {
		utils.SendError(w, err, http.StatusInternalServerError)
		return
	}
}
