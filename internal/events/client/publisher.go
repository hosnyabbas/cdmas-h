package client

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/hosny/CDHMAS/internal/events"
)

type HTTPPublisher struct {
	URL string
}

func NewHTTPPublisher(url string) *HTTPPublisher {
	return &HTTPPublisher{
		URL: url,
	}
}

func (p *HTTPPublisher) Publish(
	event events.Event,
) error {

	data, err := json.Marshal(
		event,
	)

	if err != nil {
		return err
	}

	resp, err := http.Post(
		p.URL,
		"application/json",
		bytes.NewBuffer(data),
	)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	return nil
}
