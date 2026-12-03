package client

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/logger"
)

type HTTPPublisher struct {
	URL string
}

func NewHTTPPublisher(url string) *HTTPPublisher {
	return &HTTPPublisher{
		URL: url,
	}
}

func (p *HTTPPublisher) Publish(event events.Event) error {

	logger.Debugf("HTTP marshal: %s", event.Type)

	data, err := json.Marshal(event)
	if err != nil {
		logger.Errorf("Failed to marshal %s: %v", event.Type, err)
		return err
	}

	logger.Debugf(
		"HTTP payload: type=%s size=%d bytes",
		event.Type,
		len(data),
	)

	transport := &http.Transport{
		DisableKeepAlives: true,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}

	logger.Debugf("HTTP POST begin: %s", event.Type)

	resp, err := client.Post(
		p.URL,
		"application/json",
		bytes.NewBuffer(data),
	)

	if err != nil {
		logger.Errorf(
			"HTTP POST failed for %s: %v",
			event.Type,
			err,
		)
		return err
	}

	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	logger.Debugf(
		"HTTP POST completed: %s status=%d",
		event.Type,
		resp.StatusCode,
	)

	return nil
}
