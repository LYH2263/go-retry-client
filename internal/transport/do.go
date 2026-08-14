package transport

import (
	"fmt"
	"io"
	"net/http"

	"github.com/LYH2263/go-retry-client/internal/errs"
)

type Doer struct{ C *http.Client }

func (d Doer) Get(url string) ([]byte, error) {
	resp, err := d.C.Get(url)
	if err != nil {
		return nil, fmt.Errorf("transport: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		return nil, fmt.Errorf("status %d: %w", resp.StatusCode, errs.ErrPermanent)
	}
	return io.ReadAll(resp.Body)
}
