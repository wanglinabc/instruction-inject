package inject

import (
	"fmt"
	"io"
)

var (
	defaultLogger Logger = &noopLogger{}
)

type config struct {
	logger Logger
	debug  bool
	remove bool
}

type fileLog struct {
	f io.Writer
}

func (fl *fileLog) Printf(format string, v ...any) {
	fmt.Fprintf(fl.f, format, v...)
}

func NewFileLog(f io.Writer) Logger {
	return &fileLog{f: f}
}

type Option func(*config)

type Logger interface {
	Printf(format string, v ...any)
}

type noopLogger struct{}

func (nl noopLogger) Printf(format string, v ...any) {
	// NOOP
}

func WithLogger(logger Logger) Option {
	return func(c *config) {
		c.logger = logger
	}
}
func WithDebug() Option {
	return func(c *config) {
		c.debug = true
	}
}
func WithNoClear() Option {
	return func(c *config) {
		c.remove = false
	}
}
