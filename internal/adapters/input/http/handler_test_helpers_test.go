package http

import (
	"bytes"
	"context"
	"encoding/json"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
)

const authClaimsContextKey = "auth_claims"

type stubAuthService struct {
	registerFn   func(ctx context.Context, email, password string, role domaintypes.Role) (*entities.User, error)
	loginFn      func(ctx context.Context, email, password string) (string, error)
	dummyLoginFn func(ctx context.Context, role domaintypes.Role) (string, error)
	parseTokenFn func(token string) (*serviceports.AuthClaims, error)
}

func (s *stubAuthService) Register(ctx context.Context, email, password string, role domaintypes.Role) (*entities.User, error) {
	if s.registerFn != nil {
		return s.registerFn(ctx, email, password, role)
	}
	return nil, nil
}

func (s *stubAuthService) Login(ctx context.Context, email, password string) (string, error) {
	if s.loginFn != nil {
		return s.loginFn(ctx, email, password)
	}
	return "", nil
}

func (s *stubAuthService) DummyLogin(ctx context.Context, role domaintypes.Role) (string, error) {
	if s.dummyLoginFn != nil {
		return s.dummyLoginFn(ctx, role)
	}
	return "", nil
}

func (s *stubAuthService) ParseToken(token string) (*serviceports.AuthClaims, error) {
	if s.parseTokenFn != nil {
		return s.parseTokenFn(token)
	}
	return nil, nil
}

type stubRoomService struct {
	listFn   func(ctx context.Context, actorRole domaintypes.Role) ([]*entities.Room, error)
	createFn func(ctx context.Context, input serviceports.CreateRoomInput, actorRole domaintypes.Role) (*entities.Room, error)
}

func (s *stubRoomService) List(ctx context.Context, actorRole domaintypes.Role) ([]*entities.Room, error) {
	if s.listFn != nil {
		return s.listFn(ctx, actorRole)
	}
	return nil, nil
}

func (s *stubRoomService) Create(ctx context.Context, input serviceports.CreateRoomInput, actorRole domaintypes.Role) (*entities.Room, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input, actorRole)
	}
	return nil, nil
}

type stubScheduleService struct {
	createFn func(ctx context.Context, input serviceports.CreateScheduleInput, actorRole domaintypes.Role) (*entities.Schedule, error)
	ensureFn func(ctx context.Context, roomID string, date time.Time) error
}

func (s *stubScheduleService) Create(ctx context.Context, input serviceports.CreateScheduleInput, actorRole domaintypes.Role) (*entities.Schedule, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input, actorRole)
	}
	return nil, nil
}

func (s *stubScheduleService) EnsureSlotsForDate(ctx context.Context, roomID string, date time.Time) error {
	if s.ensureFn != nil {
		return s.ensureFn(ctx, roomID, date)
	}
	return nil
}

type stubSlotService struct {
	listFn func(ctx context.Context, roomID string, date time.Time, actorRole domaintypes.Role) ([]*entities.Slot, error)
}

func (s *stubSlotService) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time, actorRole domaintypes.Role) ([]*entities.Slot, error) {
	if s.listFn != nil {
		return s.listFn(ctx, roomID, date, actorRole)
	}
	return nil, nil
}

type stubBookingService struct {
	createFn func(ctx context.Context, input serviceports.CreateBookingInput, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error)
	listFn   func(ctx context.Context, page, pageSize int, actorRole domaintypes.Role) ([]*entities.Booking, int, int, int, error)
	listMyFn func(ctx context.Context, actorUserID string, actorRole domaintypes.Role) ([]*entities.Booking, error)
	cancelFn func(ctx context.Context, bookingID, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error)
}

func (s *stubBookingService) Create(ctx context.Context, input serviceports.CreateBookingInput, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input, actorUserID, actorRole)
	}
	return nil, nil
}

func (s *stubBookingService) List(ctx context.Context, page, pageSize int, actorRole domaintypes.Role) ([]*entities.Booking, int, int, int, error) {
	if s.listFn != nil {
		return s.listFn(ctx, page, pageSize, actorRole)
	}
	return nil, 0, 0, 0, nil
}

func (s *stubBookingService) ListMy(ctx context.Context, actorUserID string, actorRole domaintypes.Role) ([]*entities.Booking, error) {
	if s.listMyFn != nil {
		return s.listMyFn(ctx, actorUserID, actorRole)
	}
	return nil, nil
}

func (s *stubBookingService) Cancel(ctx context.Context, bookingID, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error) {
	if s.cancelFn != nil {
		return s.cancelFn(ctx, bookingID, actorUserID, actorRole)
	}
	return nil, nil
}

func newHandlerRouter(claims *serviceports.AuthClaims) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if claims != nil {
		router.Use(func(c *gin.Context) {
			c.Set(authClaimsContextKey, claims)
			c.Next()
		})
	}
	return router
}

func performJSONRequest(t *testing.T, router *gin.Engine, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var reqBody *bytes.Reader
	if body == nil {
		reqBody = bytes.NewReader(nil)
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal request body: %v", err)
		}
		reqBody = bytes.NewReader(payload)
	}

	req := httptest.NewRequest(method, target, reqBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func decodeJSONResponse[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()

	var response T
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	return response
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("unexpected status code: got %d want %d, body=%s", w.Code, want, w.Body.String())
	}
}

func performRawRequest(router *gin.Engine, req *stdhttp.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func newJSONRequest(t *testing.T, method, target, raw string) *stdhttp.Request {
	t.Helper()

	req := httptest.NewRequest(method, target, bytes.NewBufferString(raw))
	req.Header.Set("Content-Type", "application/json")
	return req
}
