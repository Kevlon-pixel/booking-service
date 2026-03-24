package http

import (
	stdhttp "net/http"
	"testing"

	"test-backend-1-kevlon-pixel/internal/dto"
)

func TestHealthHandlerRegister(t *testing.T) {
	t.Parallel()

	handler := NewHealthHandler()
	router := newHandlerRouter(nil)
	handler.Register(router)

	for _, path := range []string{"/", "/_info"} {
		w := performJSONRequest(t, router, stdhttp.MethodGet, path, nil)
		assertStatus(t, w, stdhttp.StatusOK)
		response := decodeJSONResponse[dto.StatusResponse](t, w)
		if response.Status != "ok" {
			t.Fatalf("unexpected response for path %s: %#v", path, response)
		}
	}
}
