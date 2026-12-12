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

var MetricsUpdateEventName = event.EventName("metrics_update")

type MetricsUpdateEvent struct {
	Metrics   []string `json:"metrics"`
	IPAddress string   `json:"ip_address"`
	Timestamp int64    `json:"ts"`
}

func (e *MetricsUpdateEvent) Name() event.EventName {
	return MetricsUpdateEventName
}

type UpdateMetricsHandler struct {
	service    *service.MetricsService
	dispatcher *event.Dispatcher
	logger     *zerolog.Logger
}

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
		} else if err != nil {
			internalError(w, h.logger, "update metrics", err)
		}

		h.dispatchMetricsUpdate(r, metricName)
		w.WriteHeader(http.StatusOK)
	}
}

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
	err := h.dispatcher.Dispatch(context.WithoutCancel(r.Context()), &MetricsUpdateEvent{
		Metrics:   metricIds,
		IPAddress: net.ParseIP(r.RemoteAddr).String(),
		Timestamp: time.Now().Unix(),
	})

	if err != nil {
		h.logger.Err(err).Msg("dispatch metrics")
	}
}

func NewUpdateMetricsHandler(dispatcher *event.Dispatcher, service *service.MetricsService, logger *zerolog.Logger) *UpdateMetricsHandler {
	return &UpdateMetricsHandler{
		service:    service,
		dispatcher: dispatcher,
		logger:     logger,
	}
}
