package routes

import (
	_ "go-metrics/api"
	"go-metrics/internal/event"
	"go-metrics/internal/handler"
	"go-metrics/internal/http/middleware"
	"go-metrics/internal/service"

	"github.com/go-chi/chi/v5"
	coreMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	httpSwagger "github.com/swaggo/http-swagger"
)

// NewRouter создает и возвращает ссылку на [chi.Mux]
func NewRouter(dispatcher *event.Dispatcher, metricsService *service.MetricsService, hashKey string, pinger service.Pinger, logger *zerolog.Logger) *chi.Mux {
	updateHandler := handler.NewUpdateMetricsHandler(dispatcher, metricsService, logger)
	getHandler := handler.NewGetMetricsHandler(metricsService, logger)
	systemHandler := handler.NewSystemHandler(pinger, logger)

	router := chi.NewRouter()
	router.Use(
		middleware.HashCheckerMiddleware(hashKey),
		middleware.GzipEncodedMiddleware(logger),
		middleware.LoggingMiddleware(logger),
		coreMiddleware.Compress(5, "text/html", "application/json"),
	)

	router.Get("/swagger/*", httpSwagger.WrapHandler)

	router.Post("/update/{metricType}/{metricName}/{metricValue}", updateHandler.UpdateFromPathHandlerFunc())
	router.Post("/update", updateHandler.UpdateFromJSONHandlerFunc())
	router.Post("/update/", updateHandler.UpdateFromJSONHandlerFunc())
	router.Post("/updates", updateHandler.UpdateBatchFromJSONHandlerFunc())
	router.Post("/updates/", updateHandler.UpdateBatchFromJSONHandlerFunc())

	router.Get("/value/{metricType}/{metricName}", getHandler.GetHandlerFunc())
	router.Post("/value", getHandler.GetMetricValueHandler())
	router.Post("/value/", getHandler.GetMetricValueHandler())
	router.Get("/", getHandler.GetAllMetricsHandlerFunc())

	router.Get("/ping", systemHandler.PingFunc())

	return router
}
