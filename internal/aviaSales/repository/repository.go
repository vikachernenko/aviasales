package repository

import "context"

type repo struct{}

func New() *repo {
	return &repo{}
}

func (r *repo) GetGreeting(ctx context.Context) (string, error) {
	return "hello от AviaSales!", nil
}
