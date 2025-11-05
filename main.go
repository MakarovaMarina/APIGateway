package main

import (
	"log"
	"net/http"

	"github.com/MakarovaMarina/APIGateway/handlers"
	"github.com/MakarovaMarina/APIGateway/middleware"
	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/news", handlers.GetNewsHandler).Methods("GET")
	r.HandleFunc("/news/{id}", handlers.GetNewsByIDHandler).Methods("GET")
	r.HandleFunc("/news/{id}/comments", handlers.GetCommentsHandler).Methods("GET")
	r.HandleFunc("/news/{id}/comments", handlers.AddCommentHandler).Methods("POST")

	loggedRouter := middleware.RequestLogger(r)

	log.Println("[*] HTTP server is started on localhost:8080")
	http.ListenAndServe(":8080", loggedRouter)
}
