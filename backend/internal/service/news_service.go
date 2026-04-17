package service

import (
	"context"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	"github.com/archi0001/CTF_Platform_New_Front/internal/repository"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
)

type NewsService struct {
	newsRepo *repository.NewsRepository
}

func NewNewsService(newsRepo *repository.NewsRepository) *NewsService {
	return &NewsService{
		newsRepo: newsRepo,
	}
}

// GetAll получает все новости
func (s *NewsService) GetAll(ctx context.Context, limit, offset int) ([]*models.News, int64, error) {
	news, total, err := s.newsRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, pkgErrors.Wrap(err, "failed to get news")
	}
	return news, total, nil
}

// Create создаёт новую новость
func (s *NewsService) Create(ctx context.Context, req *models.CreateNewsRequest) (*models.News, error) {
	news := &models.News{
		Title:   req.Title,
		Content: req.Content,
		NewsID:  req.NewsID,
		Key:     req.Key,
	}
	if err := s.newsRepo.Create(ctx, news); err != nil {
		return nil, pkgErrors.Wrap(err, "failed to create news")
	}
	return news, nil
}

// Delete удаляет новость
func (s *NewsService) Delete(ctx context.Context, id uint) error {
	if err := s.newsRepo.Delete(ctx, id); err != nil {
		return pkgErrors.Wrap(err, "failed to delete news")
	}
	return nil
}
