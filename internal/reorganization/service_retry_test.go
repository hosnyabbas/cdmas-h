package reorganization

import (
	"errors"
	"strings"
	"testing"
)

type retryTestResponse struct {
	answer string
	err    error
}

type retryTestClient struct {
	responses []retryTestResponse
	prompts   []string
	calls     int
}

func (c *retryTestClient) Generate(prompt string) (string, error) {
	c.prompts = append(c.prompts, prompt)

	if c.calls >= len(c.responses) {
		c.calls++
		return "", errors.New("unexpected extra generation call")
	}

	response := c.responses[c.calls]
	c.calls++

	return response.answer, response.err
}

func (c *retryTestClient) ModelName() string {
	return "retry-test-client"
}

func newRetryTestService(responses []retryTestResponse) (*Service, *retryTestClient) {
	client := &retryTestClient{responses: responses}

	return &Service{
		Client:            client,
		FeedbackGenerator: &SemanticFeedbackGenerator{},
	}, client
}

func TestGenerateIntentAllGenerationAttemptsFail(t *testing.T) {
	service, client := newRetryTestService([]retryTestResponse{
		{err: errors.New("failure one")},
		{err: errors.New("failure two")},
		{err: errors.New("failure three")},
	})

	intent, attempts, _, err := service.generateIntent("original prompt")

	if intent != nil {
		t.Fatal("expected nil intent")
	}
	if err == nil {
		t.Fatal("expected an error")
	}
	if attempts != MaxReorganizationRetries {
		t.Fatalf("expected %d attempts, got %d", MaxReorganizationRetries, attempts)
	}
	if client.calls != MaxReorganizationRetries {
		t.Fatalf("expected %d generation calls, got %d", MaxReorganizationRetries, client.calls)
	}
	if !strings.Contains(err.Error(), "attempt 3") {
		t.Fatalf("expected final generation error, got: %v", err)
	}
}

func TestGenerateIntentAllResponsesInvalid(t *testing.T) {
	service, client := newRetryTestService([]retryTestResponse{
		{answer: "not JSON"},
		{answer: "still not JSON"},
		{answer: "invalid again"},
	})

	intent, attempts, _, err := service.generateIntent("original prompt")

	if intent != nil {
		t.Fatal("expected nil intent")
	}
	if err == nil {
		t.Fatal("expected an error")
	}
	if attempts != MaxReorganizationRetries {
		t.Fatalf("expected %d attempts, got %d", MaxReorganizationRetries, attempts)
	}
	if client.calls != MaxReorganizationRetries {
		t.Fatalf("expected %d generation calls, got %d", MaxReorganizationRetries, client.calls)
	}
	if !strings.Contains(err.Error(), "invalid reorganization intent JSON") {
		t.Fatalf("expected parser error, got: %v", err)
	}
}

func TestGenerateIntentUsesLatestErrorAfterMixedFailures(t *testing.T) {
	service, client := newRetryTestService([]retryTestResponse{
		{answer: "invalid JSON"},
		{err: errors.New("second attempt unavailable")},
		{err: errors.New("third attempt unavailable")},
	})

	intent, attempts, _, err := service.generateIntent("original prompt")

	if intent != nil {
		t.Fatal("expected nil intent")
	}
	if err == nil {
		t.Fatal("expected an error")
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
	if client.calls != 3 {
		t.Fatalf("expected 3 generation calls, got %d", client.calls)
	}
	if !strings.Contains(err.Error(), "attempt 3") {
		t.Fatalf("expected latest generation error, got: %v", err)
	}
	if strings.Contains(err.Error(), "invalid reorganization intent JSON") {
		t.Fatalf("stale parser error was retained: %v", err)
	}
}

func TestGenerateIntentSucceedsAfterGenerationFailure(t *testing.T) {
	service, client := newRetryTestService([]retryTestResponse{
		{err: errors.New("temporary generation failure")},
		{answer: `{"reason":"test proposal"}`},
	})

	intent, attempts, _, err := service.generateIntent("original prompt")

	if err != nil {
		t.Fatalf("expected successful generation, got: %v", err)
	}
	if intent == nil {
		t.Fatal("expected a non-nil intent")
	}
	if intent.Reason != "test proposal" {
		t.Fatalf("unexpected intent reason: %q", intent.Reason)
	}
	if attempts != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts)
	}
	if client.calls != 2 {
		t.Fatalf("expected 2 generation calls, got %d", client.calls)
	}
}
