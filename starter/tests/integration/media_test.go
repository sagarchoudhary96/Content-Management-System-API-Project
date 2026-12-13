package integration

import (
	"cms-backend/models"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMediaIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	clearTables()

	var createdID uint

	t.Run("Create Media", func(t *testing.T) {
		body := `{
			"url": "http://example.com/test.jpg",
			"type": "image"
		}`

		req := httptest.NewRequest(http.MethodPost, "/api/v1/media", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("Expected status 201, got %d: %s", w.Code, w.Body.String())
		}

		var response models.Media
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}

		if response.ID == 0 {
			t.Errorf("Expected non-zero media ID")
		}
		if response.URL != "http://example.com/test.jpg" {
			t.Errorf("Expected URL 'http://example.com/test.jpg', got %s", response.URL)
		}
		if response.Type != "image" {
			t.Errorf("Expected Type 'image', got %s", response.Type)
		}
		createdID = response.ID
	})

	t.Run("Get All Media", func(t *testing.T) {
		body := `{
			"url": "http://example.com/video.mp4",
			"type": "video"
		}`
		createReq := httptest.NewRequest(http.MethodPost, "/api/v1/media", strings.NewReader(body))
		createReq.Header.Set("Content-Type", "application/json")
		cw := httptest.NewRecorder()
		router.ServeHTTP(cw, createReq)
		if cw.Code != http.StatusCreated {
			t.Fatalf("Failed to seed second media, status: %d: %s", cw.Code, cw.Body.String())
		}

		req := httptest.NewRequest(http.MethodGet, "/api/v1/media", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
		}

		var response []models.Media
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}

		if len(response) != 2 {
			t.Fatalf("Expected 2 media items, got %d", len(response))
		}
		if response[0].URL != "http://example.com/test.jpg" {
			t.Errorf("Expected first media URL 'http://example.com/test.jpg', got %s", response[0].URL)
		}
		if response[1].URL != "http://example.com/video.mp4" {
			t.Errorf("Expected second media URL 'http://example.com/video.mp4', got %s", response[1].URL)
		}
	})

	t.Run("Get Media by ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/media/%d", createdID), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
		}

		var response models.Media
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}
		if response.ID != createdID {
			t.Errorf("Expected ID %d, got %d", createdID, response.ID)
		}
	})

	t.Run("Create Media with Invalid Data", func(t *testing.T) {
		body := `{"url": "http://example.com/missing-type.jpg"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/media", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("Expected status 400, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("Delete Media", func(t *testing.T) {
		delReq := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/media/%d", createdID), nil)
		dw := httptest.NewRecorder()
		router.ServeHTTP(dw, delReq)

		if dw.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d: %s", dw.Code, dw.Body.String())
		}

		getReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/media/%d", createdID), nil)
		gw := httptest.NewRecorder()
		router.ServeHTTP(gw, getReq)

		if gw.Code != http.StatusNotFound {
			t.Fatalf("Expected status 404 after deletion, got %d", gw.Code)
		}
	})
}