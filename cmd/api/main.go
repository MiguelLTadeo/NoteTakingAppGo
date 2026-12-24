package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/MiguelLTadeo/NoteTakingAppGo/internal/handlers"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		panic(err)
	}

	srvPort := os.Getenv("PORT")

	srv := &http.Server{
		Addr:         ":" + srvPort,
		Handler:      handlers.NewRoter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}
