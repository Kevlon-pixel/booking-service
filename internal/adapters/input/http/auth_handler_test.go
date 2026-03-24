package http

import (
	"bytes"
	"context"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	"test-backend-1-kevlon-pixel/internal/dto"
)

func TestAuthHandlerRegisterUserSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := &stubAuthService{
		registerFn: func(_ context.Context, email, password string, role domaintypes.Role) (*entities.User, error) {
			if email != "user@example.com" || password != "pass123" || role != domaintypes.RoleUser {
				t.Fatalf("unexpected register args: email=%q password=%q role=%q", email, password, role)
			}
			return &entities.User{ID: "user-1", Email: email, Role: role, CreatedAt: now}, nil
		},
	}
	handler := NewAuthHandler(service, nil)
	router := newHandlerRouter(nil)
	router.POST("/register", handler.RegisterUser)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/register", dto.RegisterRequest{
		Email:    "user@example.com",
		Password: "pass123",
		Role:     "user",
	})

	assertStatus(t, w, stdhttp.StatusCreated)
	response := decodeJSONResponse[dto.UserResponse](t, w)
	if response.User == nil || response.User.ID != "user-1" || response.User.Email != "user@example.com" || response.User.Role != "user" {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestAuthHandlerRegisterUserRejectsInvalidBody(t *testing.T) {
	t.Parallel()

	handler := NewAuthHandler(&stubAuthService{}, nil)
	router := newHandlerRouter(nil)
	router.POST("/register", handler.RegisterUser)

	w := performRawRequest(router, func() *stdhttp.Request {
		req := httptest.NewRequest(stdhttp.MethodPost, "/register", bytes.NewBufferString(`{"email":"user@example.com","password":"pass123","role":"user","extra":1}`))
		req.Header.Set("Content-Type", "application/json")
		return req
	}())

	assertStatus(t, w, stdhttp.StatusBadRequest)
}

func TestAuthHandlerRegisterUserRejectsInvalidRole(t *testing.T) {
	t.Parallel()

	handler := NewAuthHandler(&stubAuthService{}, nil)
	router := newHandlerRouter(nil)
	router.POST("/register", handler.RegisterUser)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/register", dto.RegisterRequest{
		Email:    "user@example.com",
		Password: "pass123",
		Role:     "guest",
	})

	assertStatus(t, w, stdhttp.StatusBadRequest)
}

func TestAuthHandlerLoginUserSuccess(t *testing.T) {
	t.Parallel()

	service := &stubAuthService{
		loginFn: func(_ context.Context, email, password string) (string, error) {
			if email != "user@example.com" || password != "pass123" {
				t.Fatalf("unexpected login args: email=%q password=%q", email, password)
			}
			return "jwt-token", nil
		},
	}
	handler := NewAuthHandler(service, nil)
	router := newHandlerRouter(nil)
	router.POST("/login", handler.LoginUser)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/login", dto.LoginRequest{
		Email:    "user@example.com",
		Password: "pass123",
	})

	assertStatus(t, w, stdhttp.StatusOK)
	response := decodeJSONResponse[dto.TokenResponse](t, w)
	if response.Token != "jwt-token" {
		t.Fatalf("unexpected token: %#v", response)
	}
}

func TestAuthHandlerLoginUserPropagatesUnauthorized(t *testing.T) {
	t.Parallel()

	service := &stubAuthService{
		loginFn: func(_ context.Context, _, _ string) (string, error) {
			return "", domainerrors.Unauthorized("invalid email or password")
		},
	}
	handler := NewAuthHandler(service, nil)
	router := newHandlerRouter(nil)
	router.POST("/login", handler.LoginUser)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/login", dto.LoginRequest{
		Email:    "user@example.com",
		Password: "pass123",
	})

	assertStatus(t, w, stdhttp.StatusUnauthorized)
}

func TestAuthHandlerDummyLoginSuccess(t *testing.T) {
	t.Parallel()

	service := &stubAuthService{
		dummyLoginFn: func(_ context.Context, role domaintypes.Role) (string, error) {
			if role != domaintypes.RoleAdmin {
				t.Fatalf("unexpected role: %q", role)
			}
			return "dummy-token", nil
		},
	}
	handler := NewAuthHandler(service, nil)
	router := newHandlerRouter(nil)
	router.POST("/dummyLogin", handler.DummyLogin)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/dummyLogin", dto.DummyLoginRequest{Role: "admin"})

	assertStatus(t, w, stdhttp.StatusOK)
	response := decodeJSONResponse[dto.TokenResponse](t, w)
	if response.Token != "dummy-token" {
		t.Fatalf("unexpected token response: %#v", response)
	}
}
