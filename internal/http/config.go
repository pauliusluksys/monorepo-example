package http

import (
	"time"
)

var _defaultConfig = Config{
	ReadTimeout:       new(5 * time.Second),
	ReadHeaderTimeout: new(5 * time.Second),
	WriteTimeout:      new(10 * time.Second),
	IdleTimeout:       new(120 * time.Second),
	ShutdownTimeout:   30 * time.Second,
}

// Config contains http server related configuration.
type Config struct {
	// Addr specifies the address and port on which the
	// server should be listening.
	Addr string

	// Keep this parameters in sync with the defaults above.
	// ReadTimeout is the maximum duration before timing out read of the request.
	ReadTimeout *time.Duration

	// ReadHeaderTimeout is the amount of time allowed to read request headers.
	ReadHeaderTimeout *time.Duration

	// WriteTimeout is the maximum duration before timing out write of the response.
	WriteTimeout *time.Duration

	// IdleTimeout is the maximum duration the server should keep the connection open.
	IdleTimeout *time.Duration

	// ShutdownTimeout is the maximum duration the server should wait for connections to close before shutting down.
	ShutdownTimeout time.Duration

	// TLS configuration.
	TLS TLS
}

func (c *Config) setDefaults() {
	if c.ReadTimeout == nil {
		c.ReadTimeout = _defaultConfig.ReadTimeout
	}

	if c.ReadHeaderTimeout == nil {
		c.ReadHeaderTimeout = _defaultConfig.ReadHeaderTimeout
	}

	if c.WriteTimeout == nil {
		c.WriteTimeout = _defaultConfig.WriteTimeout
	}

	if c.IdleTimeout == nil {
		c.IdleTimeout = _defaultConfig.IdleTimeout
	}

	if c.ShutdownTimeout == 0 {
		c.ShutdownTimeout = _defaultConfig.ShutdownTimeout
	}
}
