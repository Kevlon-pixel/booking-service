package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/dto"

	"github.com/gin-gonic/gin"
)

type stubAuthService struct {
	parseTokenFn func(token string) (*serviceports.AuthClaims, error)
}

func (s *stubAuthService) Register(ctx context.Context, email, password string, role domaintypes.Role) (*entities.User, error) {
	return nil, nil
}

func (s *stubAuthService) Login(ctx context.Context, email, password string) (string, error) {
	return "", nil
}

func (s *stubAuthService) DummyLogin(ctx context.Context, role domaintypes.Role) (string, error) {
	return "", nil
}

func (s *stubAuthService) ParseToken(token string) (*serviceports.AuthClaims, error) {
	if s.parseTokenFn != nil {
		return s.parseTokenFn(token)
	}

	return nil, nil
}

func TestRequireAuthRejectsMissingAuthorizationHeader(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	RequireAuth(&stubAuthService{})(c)

	assertMiddlewareErrorResponse(t, w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid authorization header")
}

func TestRequireAuthRejectsInvalidAuthorizationHeader(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Authorization", "Token abc")

	RequireAuth(&stubAuthService{})(c)

	assertMiddlewareErrorResponse(t, w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid authorization header")
}

func TestRequireAuthRejectsInvalidToken(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Authorization", "Bearer bad-token")

	authService := &stubAuthService{
		parseTokenFn: func(token string) (*serviceports.AuthClaims, error) {
			if token != "bad-token" {
				t.Fatalf("unexpected token: %q", token)
			}
			return nil, domainerrors.Unauthorized("invalid token")
		},
	}

	RequireAuth(authService)(c)

	assertMiddlewareErrorResponse(t, w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid token")
}

func TestRequireAuthSetsClaimsAndContinues(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	authService := &stubAuthService{
		parseTokenFn: func(token string) (*serviceports.AuthClaims, error) {
			if token != "good-token" {
				t.Fatalf("unexpected token: %q", token)
			}
			return &serviceports.AuthClaims{
				UserID: "user-1",
				Role:   domaintypes.RoleUser,
			}, nil
		},
	}

	router := gin.New()
	router.Use(RequireAuth(authService))
	router.GET("/", func(c *gin.Context) {
		claims, ok := GetClaims(c)
		if !ok {
			t.Fatal("expected claims in context")
		}
		c.JSON(http.StatusOK, gin.H{
			"userID": claims.UserID,
			"role":   claims.Role,
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status code: got %d want %d", w.Code, http.StatusOK)
	}
}

func TestRequireRoleRejectsWhenClaimsMissing(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	RequireRole(domaintypes.RoleAdmin)(c)

	assertMiddlewareErrorResponse(t, w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication is required")
}

func TestRequireRoleRejectsWrongRole(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Set(claimsContextKey, &serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})

	RequireRole(domaintypes.RoleAdmin)(c)

	assertMiddlewareErrorResponse(t, w, http.StatusForbidden, "FORBIDDEN", "operation is forbidden")
}

func TestRequireRoleAllowsMatchingRole(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(claimsContextKey, &serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
		c.Next()
	})
	router.GET("/", RequireRole(domaintypes.RoleAdmin), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("unexpected status code: got %d want %d", w.Code, http.StatusNoContent)
	}
}

func TestGetClaimsHandlesNilAndWrongType(t *testing.T) {
	t.Parallel()

	if claims, ok := GetClaims(nil); ok || claims != nil {
		t.Fatal("expected nil claims for nil context")
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(claimsContextKey, "not-claims")

	if claims, ok := GetClaims(c); ok || claims != nil {
		t.Fatal("expected nil claims for wrong context value type")
	}
}

func TestExtractBearerToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		want   string
		ok     bool
	}{
		{name: "empty", header: "", want: "", ok: false},
		{name: "wrong scheme", header: "Token abc", want: "", ok: false},
		{name: "missing token", header: "Bearer   ", want: "", ok: false},
		{name: "valid", header: "Bearer abc", want: "abc", ok: true},
		{name: "valid case insensitive", header: "bearer abc", want: "abc", ok: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := extractBearerToken(tt.header)
			if ok != tt.ok || got != tt.want {
				t.Fatalf("unexpected result: got token=%q ok=%v want token=%q ok=%v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func assertMiddlewareErrorResponse(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantCode, wantMessage string) {
	t.Helper()

	if w.Code != wantStatus {
		t.Fatalf("unexpected status code: got %d want %d", w.Code, wantStatus)
	}

	var response dto.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Error.Code != wantCode {
		t.Fatalf("unexpected error code: got %q want %q", response.Error.Code, wantCode)
	}
	if response.Error.Message != wantMessage {
		t.Fatalf("unexpected error message: got %q want %q", response.Error.Message, wantMessage)
	}
}
