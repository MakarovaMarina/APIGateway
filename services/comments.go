package services

import (
	"github.com/MakarovaMarina/APIGateway/models"
	"github.com/MakarovaMarina/APIGateway/storage"
)

func AddComment(newsID, text string) models.Comment {
	return storage.AddComment(newsID, text)
}

func GetComments(newsID string) []models.Comment {
	return storage.GetCommentsByNewsID(newsID)
}
