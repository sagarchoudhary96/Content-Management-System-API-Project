package integration

import (
	"cms-backend/models"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPostIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	clearTables()
	mediaID := createTestMedia(t)

	var postID uint

	t.Run("Create Post with Media", func(t *testing.T) {
		body := fmt.Sprintf(`{
			"title": "Integration Post",
			"content": "Post content with media",
			"author": "Alice",
			"media": [{"id": %d}]
		}`, mediaID)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("Expected status 201, got %d: %s", w.Code, w.Body.String())
		}

		var created models.Post
		if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}
		if created.ID == 0 {
			t.Fatalf("Expected non-zero post ID")
		}
		if created.Title != "Integration Post" {
			t.Errorf("Expected title 'Integration Post', got %s", created.Title)
		}
		if len(created.Media) != 1 || created.Media[0].ID != mediaID {
			t.Fatalf("Expected post to associate media ID %d, got %+v", mediaID, created.Media)
		}
		postID = created.ID

		// Verify persistence and preloaded media via GET /api/v1/posts/:id.
		getReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", postID), nil)
		gw := httptest.NewRecorder()
		router.ServeHTTP(gw, getReq)
		if gw.Code != http.StatusOK {
			t.Fatalf("Expected status 200 on GET, got %d: %s", gw.Code, gw.Body.String())
		}

		var fetched models.Post
		if err := json.Unmarshal(gw.Body.Bytes(), &fetched); err != nil {
			t.Fatalf("Failed to unmarshal GET response: %v", err)
		}
		if len(fetched.Media) != 1 || fetched.Media[0].URL != "http://example.com/test.jpg" {
			t.Fatalf("Expected preloaded media URL, got %+v", fetched.Media)
		}
	})

	t.Run("Get Posts with Filter", func(t *testing.T) {
		secondBody := `{
			"title": "Go Concurrency Guide",
			"content": "Channels and goroutines",
			"author": "Bob"
		}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(secondBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("Failed to create second post, status %d: %s", w.Code, w.Body.String())
		}

		// Filter by title substring (case-insensitive ILIKE).
		titleQuery := "/api/v1/posts?title=" + url.QueryEscape("concurrency")
		reqByTitle := httptest.NewRequest(http.MethodGet, titleQuery, nil)
		wt := httptest.NewRecorder()
		router.ServeHTTP(wt, reqByTitle)
		if wt.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d: %s", wt.Code, wt.Body.String())
		}

		var byTitle []models.Post
		if err := json.Unmarshal(wt.Body.Bytes(), &byTitle); err != nil {
			t.Fatalf("Failed to unmarshal title filter response: %v", err)
		}
		if len(byTitle) != 1 || byTitle[0].Title != "Go Concurrency Guide" {
			t.Fatalf("Expected 1 post matching title filter, got %+v", byTitle)
		}

		// Filter by author and title combined.
		combinedQuery := "/api/v1/posts?title=" + url.QueryEscape("Integration") + "&author=" + url.QueryEscape("Alice")
		reqCombined := httptest.NewRequest(http.MethodGet, combinedQuery, nil)
		wc := httptest.NewRecorder()
		router.ServeHTTP(wc, reqCombined)
		if wc.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d: %s", wc.Code, wc.Body.String())
		}

		var combined []models.Post
		if err := json.Unmarshal(wc.Body.Bytes(), &combined); err != nil {
			t.Fatalf("Failed to unmarshal combined filter response: %v", err)
		}
		if len(combined) != 1 || combined[0].Author != "Alice" || len(combined[0].Media) != 1 {
			t.Fatalf("Expected 1 post by Alice with preloaded media, got %+v", combined)
		}
	})

	t.Run("Update Post", func(t *testing.T) {
		updateBody := `{
			"title": "Updated Integration Post",
			"content": "Updated content",
			"author": "Alice"
		}`
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/posts/%d", postID), strings.NewReader(updateBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
		}

		var updated models.Post
		if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
			t.Fatalf("Failed to unmarshal update response: %v", err)
		}
		if updated.Title != "Updated Integration Post" || updated.Content != "Updated content" {
			t.Errorf("Unexpected updated post fields: %+v", updated)
		}
	})

	t.Run("Create Post with Invalid Data and Media ID", func(t *testing.T) {
		missingReq := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(`{"title":"No Content"}`))
		missingReq.Header.Set("Content-Type", "application/json")
		mw := httptest.NewRecorder()
		router.ServeHTTP(mw, missingReq)
		if mw.Code != http.StatusBadRequest {
			t.Fatalf("Expected status 400 for missing content, got %d", mw.Code)
		}

		badMediaReq := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(`{"title":"Bad Media","content":"Body","media":[{"id":999999}]}`))
		badMediaReq.Header.Set("Content-Type", "application/json")
		bw := httptest.NewRecorder()
		router.ServeHTTP(bw, badMediaReq)
		if bw.Code == http.StatusCreated {
			t.Fatalf("Expected error when associating non-existent media ID, got 201")
		}
	})

	t.Run("Delete Post", func(t *testing.T) {
		delReq := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", postID), nil)
		dw := httptest.NewRecorder()
		router.ServeHTTP(dw, delReq)
		if dw.Code != http.StatusOK {
			t.Fatalf("Expected status 200 on delete, got %d: %s", dw.Code, dw.Body.String())
		}

		getReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", postID), nil)
		gw := httptest.NewRecorder()
		router.ServeHTTP(gw, getReq)
		if gw.Code != http.StatusNotFound {
			t.Fatalf("Expected status 404 after delete, got %d", gw.Code)
		}
	})
}

// Helper function to create test media
func createTestMedia(t *testing.T) uint {
	body := `{
		"url": "http://example.com/test.jpg",
		"type": "image"
	}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/media", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Failed to create test media, status: %d, body: %s", w.Code, w.Body.String())
	}

	var response models.Media
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to create test media: %v", err)
	}

	return response.ID
}
