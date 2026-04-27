package usecase

import (
	"aviaSales-project/internal/aviaSales" // Импортируем интерфейсы
	"context"
)

// нужен кто-то кто соотвествует правилам из interface.go
type useCase struct {
	repo aviaSales.Repository
}

func New(repo aviaSales.Repository) *useCase {
	return &useCase{repo: repo}
}

func (uc *useCase) GetGreeting(ctx context.Context) (string, error) {
	return uc.repo.GetGreeting(ctx)
}
