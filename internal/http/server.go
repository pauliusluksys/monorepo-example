package http

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

type Option func(*Server)

// WithIgnoreTLSErrors makes the server to avoid logging TLS handshake errors.
func WithIgnoreTLSErrors() Option {
	return func(s *Server) {
		s.ignoreTLSErrors = true
	}
}

type Server struct {
	srv             *http.Server
	config          Config
	lh              slog.Handler
	ignoreTLSErrors bool
}

// NewServer creates a new server.
func NewServer(config Config, h http.Handler, options ...Option) (*Server, error) {
	if config.Addr == "" {
		return nil, errors.New("addr missing")
	}

	config.setDefaults()

	s := &Server{
		config: config,
		lh:     slog.Default().Handler(),

		srv: &http.Server{
			Addr:              config.Addr,
			Handler:           h,
			ReadTimeout:       *config.ReadTimeout,
			ReadHeaderTimeout: *config.ReadHeaderTimeout,
			WriteTimeout:      *config.WriteTimeout,
			IdleTimeout:       *config.IdleTimeout,
		},
	}

	for _, opt := range options {
		opt(s)
	}

	// Logger handler might be changed by options, so set ErrorLog after applying them.
	s.srv.ErrorLog = slog.NewLogLogger(s.lh, slog.LevelError)

	if s.ignoreTLSErrors {
		errw := s.srv.ErrorLog.Writer()
		s.srv.ErrorLog.SetOutput(&dropWriter{w: errw})
	}

	return s, nil
}

// Run runs the server until the context is cancelled.
func (s *Server) Run(ctx context.Context) {
	doneCh := make(chan struct{})

	logger := slog.New(s.lh)

	go func() {
		defer close(doneCh)
		logger.Info("starting HTTP server", slog.String("addr", s.srv.Addr))

		var err error
		if !s.config.TLS.Empty() {
			err = s.srv.ListenAndServeTLS(s.config.TLS.CertFile, s.config.TLS.KeyFile)
		} else {
			err = s.srv.ListenAndServe()
		}

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("starting HTTP server", slog.Any("error", err))
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), s.config.ShutdownTimeout)
		defer shutdownCancel()

		if err := s.srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("stopping HTTP server", slog.Any("error", err))
		}

		logger.Info("stopped HTTP server")

		<-doneCh
	case <-doneCh:
	}
}

// dropWriter discards lines that match known HTTP handshake noise.
type dropWriter struct {
	w io.Writer
}

func (dw *dropWriter) Write(p []byte) (n int, err error) {
	if bytes.HasPrefix(p, []byte("http: TLS handshake error")) {
		// Drop the error.
		return len(p), nil
	}

	return dw.w.Write(p)
}
