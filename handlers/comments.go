package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/MakarovaMarina/APIGateway/models"
	"github.com/MakarovaMarina/APIGateway/services"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func GetCommentsHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	newsID := vars["id"]
	comments := services.GetComments(newsID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	var req models.CommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("invalid request"))
		return
	}

	comment := services.AddComment(req.NewsID, req.Text)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", uuid.New().String())
	json.NewEncoder(w).Encode(comment)
}
