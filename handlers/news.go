package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/MakarovaMarina/APIGateway/services"
	"github.com/gorilla/mux"
)

func GetNewsHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	s := query.Get("s")
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize := 2

	news, pagination := services.GetNews(page, pageSize, s)

	resp := map[string]interface{}{
		"news":       news,
		"pagination": pagination,
		"request_id": r.Header.Get("X-Request-ID"),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func GetNewsByIDHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	news := services.GetNewsByID(id)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(news)
}
