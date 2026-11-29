package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/httpapi"
)

// The address uses port 0, so the system picks a free port and the test
// never clashes with a server already running on the machine.
func TestServerRunStopsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	server := httpapi.NewServer("127.0.0.1:0", http.NotFoundHandler(), discardLogger())

	if err := server.Run(ctx); err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
}

func TestServerRunReturnsErrorWhenItCannotListen(t *testing.T) {
	server := httpapi.NewServer("invalid-address", http.NotFoundHandler(), discardLogger())

	if err := server.Run(context.Background()); err == nil {
		t.Fatal("Run() error = nil, want an error for an invalid address")
	}
}
