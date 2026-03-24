package conference

import (
	"context"
	"fmt"
	"sync"

	externalports "test-backend-1-kevlon-pixel/internal/core/ports/external"

	"go.uber.org/zap"
)

const (
	MockModeSuccess    = "success"
	MockModeCreateFail = "create_fail"
	MockModeDeleteFail = "delete_fail"
)

type MockClient struct {
	mode  string
	store map[string]string
	mu    sync.Mutex
	log   *zap.Logger
}

func NewMockClient(mode string, logger *zap.Logger) *MockClient {
	if logger == nil {
		logger = zap.NewNop()
	}

	switch mode {
	case MockModeCreateFail, MockModeDeleteFail:
	default:
		mode = MockModeSuccess
	}

	return &MockClient{
		mode:  mode,
		store: make(map[string]string),
		log:   logger,
	}
}

func (c *MockClient) CreateConferenceLink(_ context.Context, bookingID string) (string, error) {
	if c.mode == MockModeCreateFail {
		return "", fmt.Errorf("conference service is unavailable")
	}

	link := fmt.Sprintf("https://conference.local/bookings/%s", bookingID)

	c.mu.Lock()
	c.store[bookingID] = link
	c.mu.Unlock()

	return link, nil
}

func (c *MockClient) DeleteConferenceLink(_ context.Context, bookingID string) error {
	if c.mode == MockModeDeleteFail {
		return fmt.Errorf("conference service failed to delete conference link")
	}

	c.mu.Lock()
	delete(c.store, bookingID)
	c.mu.Unlock()

	return nil
}

var _ externalports.ConferenceClient = (*MockClient)(nil)
