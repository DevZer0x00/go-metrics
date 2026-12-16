package config

import (
	"flag"
	envUtil "go-metrics/pkg/env"

	"github.com/caarlos0/env/v11"
)

// PollConfig содержит параметры периодичности сбора метрик агентом.
type PollConfig struct {
	// Interval задаёт интервал сбора метрик в секундах (переменная окружения POLL_INTERVAL).
	Interval uint64 `env:"POLL_INTERVAL"`
}

// ReportConfig содержит параметры периодичности отправки метрик на сервер.
type ReportConfig struct {
	// Interval задаёт интервал отправки отчётов с метриками в секундах (переменная окружения REPORT_INTERVAL).
	Interval uint64 `env:"REPORT_INTERVAL"`
}

// AgentConfig содержит все настройки агента сбора/отправки метрик
type AgentConfig struct {
	// ServerAddr смотреть [ServerAddr]
	ServerAddr *ServerAddr
	// Poll смотреть [PollConfig]
	Poll *PollConfig
	// Report смотреть [ReportConfig]
	Report *ReportConfig
	// HeaderHashKey задаёт секретный ключ для вычисления HMAC-SHA256 подписи запросов (переменная окружения KEY).
	HeaderHashKey string `env:"KEY"`
	// RateLimit ограничивает максимальное число одновременно исходящих запросов на сервер (переменная окружения RATE_LIMIT).
	RateLimit uint64 `env:"RATE_LIMIT"`
}

// ParseAgentOptions разбирает конфигурацию агента из аргументов командной строки arguments
// и переменных окружения environments.
func ParseAgentOptions(environments []string, arguments []string) (*AgentConfig, error) {
	cfg := &AgentConfig{
		ServerAddr: &ServerAddr{
			Addr: "localhost:8080",
		},
		Poll: &PollConfig{
			Interval: 2,
		},
		Report: &ReportConfig{
			Interval: 10,
		},
		HeaderHashKey: "",
		RateLimit:     1,
	}

	fs := flag.NewFlagSet("", flag.ContinueOnError)

	fs.StringVar(&cfg.ServerAddr.Addr, "a", cfg.ServerAddr.Addr, "address to send metrics")
	fs.Uint64Var(&cfg.Report.Interval, "r", cfg.Report.Interval, "how often to report metrics (second)")
	fs.Uint64Var(&cfg.Poll.Interval, "p", cfg.Poll.Interval, "how often to poll metrics (second)")
	fs.StringVar(&cfg.HeaderHashKey, "k", cfg.HeaderHashKey, "header hash key")
	fs.Uint64Var(&cfg.RateLimit, "l", cfg.RateLimit, "send rate limit")

	err := fs.Parse(arguments)
	if err != nil {
		return nil, err
	}

	err = env.ParseWithOptions(cfg, env.Options{
		Environment: envUtil.ToMap(environments),
	})
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
