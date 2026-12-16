package config

import (
	"flag"
	envUtil "go-metrics/pkg/env"

	"github.com/caarlos0/env/v11"
)

// ServerAddr содержит сетевой адрес, на котором сервер принимает входящие соединения.
type ServerAddr struct {
	// Addr задаёт адрес в формате host:port (переменная окружения ADDRESS).
	Addr string `env:"ADDRESS"`
}

// ServerPersistence содержит хранения метрик на сервере
type ServerPersistence struct {
	File     *ServerFilePersistence
	Database *ServerDatabasePersistenсe
	Interval uint64 `env:"STORE_INTERVAL"`
}

// ServerFilePersistence содержит настройки файлового сохранения и восстановления метрик.
type ServerFilePersistence struct {
	StorageFilePath string `env:"FILE_STORAGE_PATH"`
	RestoreOnStart  bool   `env:"RESTORE"`
}

// ServerDatabasePersistenсe содержит параметры подключения к PostgreSQL для хранения метрик.
type ServerDatabasePersistenсe struct {
	DSN string `env:"DATABASE_DSN"`
}

// ServerAudit содержит настройки приёмников событий аудита при изменении метрик.
type ServerAudit struct {
	FilePath string `env:"AUDIT_FILE"`
	URL      string `env:"AUDIT_URL"`
}

// ServerConfig параметры конфигурации HTTP-сервера сбора метрик.
type ServerConfig struct {
	Addr          *ServerAddr
	Persistence   *ServerPersistence
	HeaderHashKey string `env:"KEY"`
	Audit         *ServerAudit
}

// ParseServerOptions разбирает конфигурацию сервера из аргументов командной строки arguments
// и переменных окружения environments.
func ParseServerOptions(environments []string, arguments []string) (*ServerConfig, error) {
	cfg := &ServerConfig{
		Addr: &ServerAddr{
			Addr: "localhost:8080",
		},
		Persistence: &ServerPersistence{
			File: &ServerFilePersistence{
				StorageFilePath: "",
				RestoreOnStart:  false,
			},
			Database: &ServerDatabasePersistenсe{
				DSN: "",
			},
			Interval: 300,
		},
		Audit: &ServerAudit{
			FilePath: "",
			URL:      "",
		},
	}

	fs := flag.NewFlagSet("", flag.ContinueOnError)
	fs.StringVar(&cfg.Addr.Addr, "a", cfg.Addr.Addr, "address to listen on")

	fs.Uint64Var(&cfg.Persistence.Interval, "i", cfg.Persistence.Interval, "flush metrics on disk interval in seconds")
	fs.StringVar(&cfg.Persistence.File.StorageFilePath, "f", cfg.Persistence.File.StorageFilePath, "file path to store metrics")
	fs.BoolVar(&cfg.Persistence.File.RestoreOnStart, "r", cfg.Persistence.File.RestoreOnStart, "restore metrics on start")

	fs.StringVar(&cfg.Persistence.Database.DSN, "d", cfg.Persistence.Database.DSN, "database connection string")

	fs.StringVar(&cfg.HeaderHashKey, "k", cfg.HeaderHashKey, "header hash key")

	fs.StringVar(&cfg.Audit.FilePath, "audit-file", cfg.Audit.FilePath, "audit file path")
	fs.StringVar(&cfg.Audit.URL, "audit-url", cfg.Audit.URL, "audit url")

	err := fs.Parse(arguments)
	if err != nil {
		return nil, err
	}

	err = env.ParseWithOptions(cfg, env.Options{
		Environment: envUtil.ToMap(environments),
	})

	return cfg, err
}
