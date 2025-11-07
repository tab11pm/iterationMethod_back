package main

import (
	"log"
	"net/http"
	"time"

	"iterapp/internal/api"
	"iterapp/internal/services/solver"
)

func main() {
	svc := solver.NewService()                // наш численный сервис
	r := api.BuildRouter(svc)                 // собираем роутер

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("listening on :8080")
	log.Fatal(srv.ListenAndServe())
}
