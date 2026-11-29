package httpapi_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/httpapi"
)

const waitLimit = 5 * time.Second

// slowHandler reports when a request arrives and answers only after a
// delay, so a shutdown can start while the request is still running.
type slowHandler struct {
	started chan struct{}
}

func (h slowHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	select {
	case h.started <- struct{}{}:
	default:
	}
	time.Sleep(200 * time.Millisecond)
	w.WriteHeader(http.StatusOK)
}

// A stop signal must let running requests finish instead of cutting them,
// which is what Docker and Ctrl+C rely on.
func TestServerFinishesRunningRequestsOnShutdown(t *testing.T) {
	address := freeAddress(t)
	handler := slowHandler{started: make(chan struct{}, 1)}
	server := httpapi.NewServer(address, handler, discardLogger())
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	runResult := make(chan error, 1)
	go runServer(ctx, server, runResult)
	responseStatus := make(chan int, 1)
	go sendRequest("http://"+address, responseStatus)

	select {
	case <-handler.started:
	case <-time.After(waitLimit):
		t.Fatal("the request never reached the server")
	}
	stop()

	if status := receive(t, responseStatus); status != http.StatusOK {
		t.Errorf("running request ended with status %d, want %d", status, http.StatusOK)
	}
	if err := receive(t, runResult); err != nil {
		t.Errorf("Run() error = %v, want nil", err)
	}
}

func TestServerRunReturnsErrorWhenItCannotListen(t *testing.T) {
	server := httpapi.NewServer("invalid-address", http.NotFoundHandler(), discardLogger())

	if err := server.Run(context.Background()); err == nil {
		t.Fatal("Run() error = nil, want an error for an invalid address")
	}
}

func runServer(ctx context.Context, server *httpapi.Server, result chan<- error) {
	result <- server.Run(ctx)
}

// sendRequest retries while the server is still starting and reports 0
// when no response arrives.
func sendRequest(url string, status chan<- int) {
	for range 50 {
		response, err := http.Get(url)
		if err == nil {
			response.Body.Close()
			status <- response.StatusCode
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	status <- 0
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find a free port: %v", err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func receive[T any](t *testing.T, values <-chan T) T {
	t.Helper()
	select {
	case value := <-values:
		return value
	case <-time.After(waitLimit):
		t.Fatal("timed out waiting for the server")
		var zero T
		return zero
	}
}
