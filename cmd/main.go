package main

import (
	"fmt"
	"net/http"
	"tracking-postgis/internal/api/router"
	"tracking-postgis/internal/config"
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
	r := router.NewRouter(db)

	http.ListenAndServe(":8080", r)

}
