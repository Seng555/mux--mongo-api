package main

import (
	"log"
	"net/http"
	"os"

	"mux-mongo-api/src/configs"
	"mux-mongo-api/src/router"

	"github.com/gorilla/mux"
)

func main() {
	if configs.DB == nil {
		log.Fatal("MongoDB connection not established. Check MONGOURI and MONGODB.")
	}

	r := mux.NewRouter()
	router.SetupAuthRoutes(r)

	addr := ":" + configs.EnvPort()
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
