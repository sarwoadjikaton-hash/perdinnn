package telegram

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestWebhookRejectsMissingSecret(t *testing.T) {
	e := echo.New()
	h := NewHandler(nil, "test-token", "test-secret", "", nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/telegram/webhook", strings.NewReader(`{}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h.Webhook(c)
	if err == nil {
		t.Fatal("expected webhook secret rejection")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok || httpErr.Code != http.StatusUnauthorized {
		t.Fatalf("expected HTTP 401, got %#v", err)
	}
	if httpErr.Message != "Webhook secret tidak valid" {
		t.Fatalf("unexpected error message: %v", httpErr.Message)
	}
}

func TestWebhookDoesNotRequireUserJWT(t *testing.T) {
	e := echo.New()
	h := NewHandler(nil, "test-token", "test-secret", "", nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/telegram/webhook", strings.NewReader(`{}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "test-secret")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.Webhook(c); err != nil {
		t.Fatalf("expected webhook to accept a valid Telegram secret without Authorization header, got %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", rec.Code)
	}
}
