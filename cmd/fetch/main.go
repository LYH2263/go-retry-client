package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/LYH2263/go-retry-client/internal/client"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", 500)
	}))
	defer srv.Close()
	c := client.New(srv.Client(), 2)
	_, err := c.Get(srv.URL)
	fmt.Println(err)
}
