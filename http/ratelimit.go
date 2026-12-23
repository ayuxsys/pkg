package http

import (
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

type RateLimitedClient struct {
	Client  *http.Client
	Limiter *rate.Limiter
}

func NewRateLimitedClient(rpm int) *RateLimitedClient {
	return &RateLimitedClient{
		Client:  &http.Client{Timeout: 30 * time.Second},
		Limiter: rate.NewLimiter(rate.Limit(rpm)/60, 1),
	}
}

func (c *RateLimitedClient) Do(req *http.Request) (*http.Response, error) {
	if err := c.Limiter.Wait(req.Context()); err != nil {
		return nil, err
	}

	return c.Client.Do(req)
}
