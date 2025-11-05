package storage

import (
	"strings"
	"time"

	"github.com/MakarovaMarina/APIGateway/models"
	"github.com/google/uuid"
)

var comments = []models.Comment{}
var commentCheckChan = make(chan *models.Comment, 100)

func init() {
	go func() {
		badWords := []string{"qwerty", "йцукен", "zxvbnm"}
		for c := range commentCheckChan {
			time.Sleep(1 * time.Second)
			c.Approved = true
			for _, w := range badWords {
				if strings.Contains(strings.ToLower(c.Text), w) {
					c.Approved = false
					break
				}
			}
		}
	}()
}

func AddComment(newsID, text string) models.Comment {
	comment := models.Comment{
		ID:        uuid.New().String(),
		NewsID:    newsID,
		Text:      text,
		CreatedAt: time.Now(),
		Approved:  false,
	}
	comments = append(comments, comment)

	commentCheckChan <- &comment

	return comment
}

func GetCommentsByNewsID(newsID string) []models.Comment {
	var result []models.Comment
	for _, c := range comments {
		if c.NewsID == newsID {
			result = append(result, c)
		}
	}
	return result
}
