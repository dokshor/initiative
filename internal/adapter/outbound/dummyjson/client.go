package dummyjson

import (
	"net/http"
	"time"
)

const (
	defaultBaseURL = "https://dummyjson.com"
	clientTimeout  = 2 * time.Second
)

type Config struct {
	BaseURL    string
	HTTPClient *http.Client
}

func DefaultConfig() Config {
	return Config{
		BaseURL: defaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: clientTimeout,
		},
	}
}
