package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// shutdownTimeout is how long running requests get to finish after a stop signal.
const shutdownTimeout = 10 * time.Second

// Server owns the HTTP server and its lifecycle. Its timeouts keep a slow
// or idle client from holding a connection open forever.
type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

// NewServer returns a Server that listens on addr and answers with handler.
func NewServer(addr string, handler http.Handler, logger *slog.Logger) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		logger: logger,
	}
}

// Run serves requests until ctx is cancelled, then shuts down gracefully.
// It returns early with an error when the server cannot start, for example
// when the port is already in use.
func (s *Server) Run(ctx context.Context) error {
	listenResult := make(chan error, 1)
	go s.listen(listenResult)

	select {
	case err := <-listenResult:
		return err
	case <-ctx.Done():
		return s.shutdown()
	}
}

func (s *Server) listen(result chan<- error) {
	s.logger.Info("server listening", "addr", s.httpServer.Addr)
	result <- s.httpServer.ListenAndServe()
}

func (s *Server) shutdown() error {
	s.logger.Info("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	return s.httpServer.Shutdown(ctx)
}
