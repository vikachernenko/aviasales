package http

import (
	"aviaSales-project/internal/aviaSales"
	"net/http"
)

type handler struct {
	uc aviaSales.UseCase
}

func New(uc aviaSales.UseCase) *handler {
	return &handler{uc: uc}
}

func (h *handler) Test() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		msg, err := h.uc.GetGreeting(r.Context())
		if err != nil {
			http.Error(w, "ошибка на авиасейлс", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(msg))
	}
}
