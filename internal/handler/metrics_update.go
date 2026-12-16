package handler

import (
	"context"
	"encoding/json"
	"errors"
	"go-metrics/internal/event"
	"go-metrics/internal/model"
	"go-metrics/internal/service"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"
)

// MetricsUpdateEventName определяет имя события аудита, публикуемого при обновлении метрик.
var MetricsUpdateEventName = event.EventName("metrics_update")

// MetricsUpdateEvent представляет событие обновления одной или нескольких метрик.
type MetricsUpdateEvent struct {
	// Metrics содержит список идентификаторов обновлённых метрик.
	Metrics []string `json:"metrics"`
	// IPAddress содержит IP-адрес клиента, инициировавшего обновление.
	IPAddress string `json:"ip_address"`
	// Timestamp хранит время события в формате Unix timestamp (в секундах).
	Timestamp int64 `json:"ts"`
}

// Name возвращает уникальное имя события [MetricsUpdateEventName].
func (e *MetricsUpdateEvent) Name() event.EventName {
	return MetricsUpdateEventName
}

// UpdateMetricsHandler предоставляет HTTP-обработчики для создания и обновления
// одиночных метрик и пакетов метрик.
type UpdateMetricsHandler struct {
	service    *service.MetricsService
	dispatcher *event.Dispatcher
	logger     *zerolog.Logger
}

// NewUpdateMetricsHandler создаёт новый экземпляр [UpdateMetricsHandler]
func NewUpdateMetricsHandler(dispatcher *event.Dispatcher, service *service.MetricsService, logger *zerolog.Logger) *UpdateMetricsHandler {
	return &UpdateMetricsHandler{
		service:    service,
		dispatcher: dispatcher,
		logger:     logger,
	}
}

// UpdateFromPathHandlerFunc возвращает [http.HandlerFunc] для обработки POST-запросов
// вида `/update/{type}/{name}/{value}`.
func (h *UpdateMetricsHandler) UpdateFromPathHandlerFunc() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		metricType, metricName, metricValue := getMetricsParams(r)

		err := h.service.UpdateFromStringValue(r.Context(), metricType, metricName, metricValue)
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			for _, validationError := range validationErrors {
				switch validationError.Field() {
				case "ID":
					http.NotFound(w, r)
					return
				default:
					badRequest(w)
					return
				}
			}
		} else if errors.Is(err, service.ErrInvalidMetricValue) {
			badRequest(w)
			return
		} else if err != nil {
			internalError(w, h.logger, "update metrics", err)
			return
		}

		h.dispatchMetricsUpdate(r, metricName)
		w.WriteHeader(http.StatusOK)
	}
}

// UpdateFromJSONHandlerFunc возвращает [http.HandlerFunc] для обработки POST-запросов `/update/`,
// принимающих JSON-объект [model.Metric] в теле запроса.
func (h *UpdateMetricsHandler) UpdateFromJSONHandlerFunc() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			internalError(w, h.logger, "read body", err)
			return
		}

		metric := &model.Metric{}
		err = json.Unmarshal(body, &metric)
		if err != nil {
			h.logger.Err(err).Msg("unmarshal metric request")
			badRequest(w)
			return
		}

		err = h.service.UpdateFromModel(r.Context(), metric)
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			for _, validationError := range validationErrors {
				switch validationError.Field() {
				case "ID":
					http.NotFound(w, r)
					return
				default:
					badRequest(w)
					return
				}
			}
		} else if err != nil {
			internalError(w, h.logger, "update metric", err)
			return
		}

		h.dispatchMetricsUpdate(r, metric.ID)
		w.WriteHeader(http.StatusOK)
	}
}

// UpdateBatchFromJSONHandlerFunc возвращает [http.HandlerFunc] для обработки POST-запросов `/updates/`,
// принимающих JSON-массив структур [model.Metric] для пакетного обновления.
func (h *UpdateMetricsHandler) UpdateBatchFromJSONHandlerFunc() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			internalError(w, h.logger, "read body", err)
			return
		}

		metrics := make([]*model.Metric, 0)
		err = json.Unmarshal(body, &metrics)
		if err != nil {
			h.logger.Err(err).Msg("unmarshal metric request")
			badRequest(w)
			return
		}

		err = h.service.UpdateFromModels(r.Context(), metrics)
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			for _, validationError := range validationErrors {
				switch validationError.Field() {
				case "ID":
					http.NotFound(w, r)
					return
				default:
					badRequest(w)
					return
				}
			}
		} else if err != nil {
			internalError(w, h.logger, "update metrics", err)
			return
		}

		metricIds := make([]string, len(metrics))
		for i, m := range metrics {
			metricIds[i] = m.ID
		}
		h.dispatchMetricsUpdate(r, metricIds...)
		w.WriteHeader(http.StatusOK)
	}
}

func (h *UpdateMetricsHandler) dispatchMetricsUpdate(r *http.Request, metricIds ...string) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	err = h.dispatcher.Dispatch(context.WithoutCancel(r.Context()), &MetricsUpdateEvent{
		Metrics:   metricIds,
		IPAddress: ip,
		Timestamp: time.Now().Unix(),
	})

	if err != nil {
		h.logger.Err(err).Msg("dispatch metrics")
	}
}
