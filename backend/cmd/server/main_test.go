package main

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestCustomErrorHandler_HidesInternalErrorDetails(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: customErrorHandler()})
	app.Get("/boom", func(c *fiber.Ctx) error {
		return errors.New("pq: password authentication failed for user postgres")
	})

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/boom", nil))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)
	body := string(bodyBytes)

	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
	if strings.Contains(body, "pq:") || strings.Contains(body, "postgres") {
		t.Fatalf("response leaks internal error details: %s", body)
	}
	if !strings.Contains(body, "internal_error") {
		t.Fatalf("expected generic error code, got: %s", body)
	}
}

func TestCustomErrorHandler_PreservesFiberStatusCode(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: customErrorHandler()})
	app.Get("/missing", func(c *fiber.Ctx) error {
		return fiber.ErrNotFound
	})

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/missing", nil))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}
