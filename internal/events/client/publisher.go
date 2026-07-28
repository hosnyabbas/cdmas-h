package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/hosny/CDHMAS/internal/events"
	"io"
	"net/http"
	"time"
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

	fmt.Println("HTTP CLIENT: marshal", event.Type)

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	fmt.Println(
		"HTTP CLIENT: JSON SIZE",
		len(data),
		"TYPE",
		event.Type,
	)
	transport := &http.Transport{
		DisableKeepAlives: true,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}

	fmt.Println("HTTP CLIENT: POST begin", event.Type)

	resp, err := client.Post(
		p.URL,
		"application/json",
		bytes.NewBuffer(data),
	)

	if err != nil {
		fmt.Println("HTTP CLIENT ERROR:", err)
		return err
	}

	fmt.Println(
		"HTTP STATUS:",
		resp.StatusCode,
	)

	fmt.Println("HTTP CLIENT: POST returned", event.Type, err)

	if err != nil {
		return err
	}

	_, _ = io.Copy(io.Discard, resp.Body)

	err = resp.Body.Close()
	if err != nil {
		return err
	}

	fmt.Println("HTTP CLIENT: body closed", event.Type)

	return nil
}
