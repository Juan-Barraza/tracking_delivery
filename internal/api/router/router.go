package router

import (
	"database/sql"
	"tracking-postgis/internal/api"
	"tracking-postgis/internal/repository"
	"tracking-postgis/internal/service"
	"tracking-postgis/internal/websocket"

	"github.com/gorilla/mux"
)

func NewRouter(db *sql.DB, hub *websocket.Hub) *mux.Router {
	repo := repository.NewRepository(db)
	service := service.NewServiceTrack(repo)
	handler := api.NewHandler(service, hub)
	r := mux.NewRouter()

	r.HandleFunc("/tracks", handler.CreateTrack).Methods("POST")
	r.HandleFunc("/tracks/in-polygon", handler.GetTracksByPoligon).Methods("POST")
	r.HandleFunc("/devices/{id}/latest", handler.GetLatestTrack).Methods("GET")
	r.HandleFunc("/ws", hub.HandleWebSocket)

	return r
}
