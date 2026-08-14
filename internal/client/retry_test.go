package client_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/LYH2263/go-retry-client/internal/client"
	"github.com/LYH2263/go-retry-client/internal/errs"
)

func TestPermanentNotRetried(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		http.Error(w, "x", 500)
	}))
	defer srv.Close()
	c := client.New(srv.Client(), 5)
	_, err := c.Get(srv.URL)
	if !errors.Is(err, errs.ErrPermanent) {
		t.Fatalf("want permanent, got %v", err)
	}
	if n.Load() != 1 {
		t.Fatalf("calls=%d want 1", n.Load())
	}
}
