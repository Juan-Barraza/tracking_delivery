package main

import (
	"fmt"
	"net/http"
	"tracking-postgis/internal/api/router"
	"tracking-postgis/internal/config"
	"tracking-postgis/internal/websocket"
)

func main() {

	db, err := config.SetDB()
	if err != nil {
		panic(err)
	}
	fmt.Println("Conectado exitosamente a la base de datos!")
	defer db.Close()

	err = config.CreateTable(db)
	if err != nil {
		panic(err)
	}
	hub := websocket.NewHub()
	go hub.Run()
	r := router.NewRouter(db, hub)

	http.ListenAndServe(":8080", r)

}
