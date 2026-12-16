package config

import (
	"io"

	"github.com/rs/zerolog"
)

// InitLog создаёт и настраивает новый экземпляр [zerolog.Logger], записывающий
// структурированные JSON-логи в переданный поток вывода w.
func InitLog(w io.Writer) *zerolog.Logger {
	logger := zerolog.New(w).
		With().
		Timestamp().
		Caller().
		Logger().
		Level(zerolog.InfoLevel)

	return &logger
}
