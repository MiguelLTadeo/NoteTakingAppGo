package main

import (
	"log"
	"net/http"
	"time"

	"github.com/MiguelLTadeo/NoteTakingAppGo/internal/config"
	"github.com/MiguelLTadeo/NoteTakingAppGo/internal/handlers"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		panic(err)
	}

	config := config.Load()

	srv := &http.Server{
		Addr:         ":" + config.Port,
		Handler:      handlers.NewRoter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}
