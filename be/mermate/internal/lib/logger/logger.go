package logger

import (
	stdlog "log"
	"os"
	"path/filepath"

	"mermate/internal/lib/context"

	"github.com/rs/zerolog"
)

var (
	log     Logger
	logFile *os.File
)

func init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.SetGlobalLevel(zerolog.DebugLevel)

	// TODO: move to cfg
	logFilePath := "/var/log/mermate/app.log"

	err := os.MkdirAll(filepath.Dir(logFilePath), 0o755)
	if err != nil {
		stdlog.Fatalf("Failed to create log directory: %v\n", err)
	}

	logFile, err = os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err != nil {
		stdlog.Fatalf("Failed to open log file: %v\n", err)
	}
	consoleWriter := zerolog.ConsoleWriter{Out: os.Stdout}
	multi := zerolog.MultiLevelWriter(consoleWriter, logFile)

	baseLogger := zerolog.New(multi).With().Timestamp().Caller().Logger()

	log = Logger{
		Logger: &baseLogger,
	}
}

func CleanUp() {
	if logFile != nil {
		if err := os.Remove(logFile.Name()); err != nil {
			stdlog.Printf("Failed to delete log file: %v\n", err)
		}
		logFile.Close()
	}
}

type Logger struct {
	*zerolog.Logger
}

func New(ctx context.Context) Logger {
	logger := log.With().Interface("ctx", ctx.Values()).Logger()

	return Logger{
		Logger: &logger,
	}
}
