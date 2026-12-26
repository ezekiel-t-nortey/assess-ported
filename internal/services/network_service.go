package services

import (
	"context"
	"net/http"
	"time"
)

type NetworkService struct {
	client  *http.Client
	timeout time.Duration
}

func NewNetworkService() *NetworkService {

	client := &http.Client{}

	return &NetworkService{
		client:  client,
		timeout: 5 * time.Second,
	}
}

func (n *NetworkService) IsOnline() bool {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		n.timeout,
	)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://www.google.com/generate_204",
		nil,
	)
	if err != nil {
		return false
	}

	resp, err := n.client.Do(req)
	if err != nil {
		return false
	}

	defer resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode < 400
}
