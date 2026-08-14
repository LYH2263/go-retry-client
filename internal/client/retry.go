package client

import (
	"errors"
	"net/http"

	"github.com/LYH2263/go-retry-client/internal/errs"
	"github.com/LYH2263/go-retry-client/internal/transport"
)

type Client struct {
	T     transport.Doer
	Tries int
}

func New(c *http.Client, tries int) *Client {
	return &Client{T: transport.Doer{C: c}, Tries: tries}
}

func (c *Client) Get(url string) ([]byte, error) {
	var last error
	for i := 0; i < c.Tries; i++ {
		b, err := c.T.Get(url)
		if err == nil {
			return b, nil
		}
		last = err
		if errors.Is(err, errs.ErrPermanent) {
			return nil, err
		}
	}
	return nil, last
}
