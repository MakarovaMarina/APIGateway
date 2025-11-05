package services

import (
	"strings"
	"time"

	"github.com/MakarovaMarina/APIGateway/models"
)

var allNews = []models.NewsFullDetailed{
	{ID: "1", Title: "Go 1.22 released", Content: "Полный текст новости (заглушка)", PublishedAt: time.Now().AddDate(0, 0, -1)},
	{ID: "2", Title: "Kubernetes updates", Content: "Обновления в K8s", PublishedAt: time.Now().AddDate(0, 0, -2)},
	{ID: "3", Title: "Python 4.0 is coming", Content: "Полный текст новости Python", PublishedAt: time.Now().AddDate(0, 0, -3)},
	{ID: "4", Title: "Docker new release", Content: "Полный текст Docker", PublishedAt: time.Now().AddDate(0, 0, -4)},
}

func GetNews(page, pageSize int, s string) ([]models.NewsShortDetailed, models.Pagination) {
	var filtered []models.NewsFullDetailed
	if s == "" {
		filtered = allNews
	} else {
		for _, n := range allNews {
			if strings.Contains(strings.ToLower(n.Title), strings.ToLower(s)) {
				filtered = append(filtered, n)
			}
		}
	}

	total := len(filtered)
	totalPage := total / pageSize
	if total%pageSize != 0 {
		totalPage++
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	var shortNews []models.NewsShortDetailed
	for _, n := range filtered[start:end] {
		shortNews = append(shortNews, models.NewsShortDetailed{
			ID:          n.ID,
			Title:       n.Title,
			Snippet:     n.Content,
			PublishedAt: n.PublishedAt,
		})
	}

	pagination := models.Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: totalPage,
	}

	return shortNews, pagination
}

func GetNewsByID(id string) models.NewsFullDetailed {
	for _, n := range allNews {
		if n.ID == id {
			return n
		}
	}
	return models.NewsFullDetailed{}
}
