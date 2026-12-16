package handler

import (
	"context"
	"go-metrics/internal/service"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

// SystemHandler предоставляет системные HTTP-обработчики, в частности проверку
// работоспособности и доступности хранилища метрик.
type SystemHandler struct {
	pinger service.Pinger
	logger *zerolog.Logger
}

// NewSystemHandler создаёт новый экземпляр [SystemHandler]
func NewSystemHandler(pinger service.Pinger, logger *zerolog.Logger) *SystemHandler {
	return &SystemHandler{
		pinger: pinger,
		logger: logger,
	}
}

// PingFunc возвращает [http.HandlerFunc]
func (sh *SystemHandler) PingFunc() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
		defer cancel()

		err := sh.pinger.Ping(ctx)
		if err == nil {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}
}
