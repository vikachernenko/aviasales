package aviaSales

import (
	"context"
	"net/http"
)

// видит сервер в main
type Handler interface {
	Test() http.HandlerFunc
}

// что видит Handler
type UseCase interface {
	GetGreeting(ctx context.Context) (string, error)
}

// что видит UseCase
type Repository interface {
	GetGreeting(ctx context.Context) (string, error)
}
