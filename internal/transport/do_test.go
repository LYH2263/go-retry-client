package transport_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LYH2263/go-retry-client/internal/errs"
	"github.com/LYH2263/go-retry-client/internal/transport"
)

func TestPermanentWrap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "x", 503)
	}))
	defer srv.Close()
	_, err := (transport.Doer{C: srv.Client()}).Get(srv.URL)
	if !errors.Is(err, errs.ErrPermanent) {
		t.Fatalf("%v", err)
	}
}
