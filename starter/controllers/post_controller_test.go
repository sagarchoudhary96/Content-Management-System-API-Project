package controllers

import (
	"bytes"
	"cms-backend/models"
	"cms-backend/utils"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestGetPosts(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		postRows := sqlmock.NewRows([]string{"id", "title", "content", "author", "created_at", "updated_at"}).
			AddRow(1, "First Post", "Content 1", "Alice", now, now).
			AddRow(2, "Second Post", "Content 2", "Bob", now, now)

		mock.ExpectQuery(`SELECT \* FROM "posts"`).WillReturnRows(postRows)
		mock.ExpectQuery(`SELECT \* FROM "post_media" WHERE "post_media"\."post_id" IN \(\$1,\$2\)`).
			WithArgs(uint(1), uint(2)).
			WillReturnRows(sqlmock.NewRows([]string{"post_id", "media_id"}))

		router.GET("/posts", GetPosts)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/posts", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response []models.Post
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Len(t, response, 2)
		assert.Equal(t, "First Post", response[0].Title)
		assert.Equal(t, "Alice", response[0].Author)
		assert.Equal(t, "Second Post", response[1].Title)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "posts"`).WillReturnError(errors.New("db error"))

		router.GET("/posts", GetPosts)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/posts", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetPostsWithFilters(t *testing.T) {
	t.Run("filter by title and author", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		postRows := sqlmock.NewRows([]string{"id", "title", "content", "author", "created_at", "updated_at"}).
			AddRow(1, "Go Tutorial", "Learn Go", "Alice", now, now)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE title ILIKE \$1 AND author = \$2`).
			WithArgs("%Go%", "Alice").
			WillReturnRows(postRows)
		mock.ExpectQuery(`SELECT \* FROM "post_media" WHERE "post_media"\."post_id" = \$1`).
			WithArgs(uint(1)).
			WillReturnRows(sqlmock.NewRows([]string{"post_id", "media_id"}))

		router.GET("/posts", GetPosts)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/posts?title=Go&author=Alice", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response []models.Post
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Len(t, response, 1)
		assert.Equal(t, "Go Tutorial", response[0].Title)
		assert.Equal(t, "Alice", response[0].Author)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetPost(t *testing.T) {
	t.Run("success with media", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		postRows := sqlmock.NewRows([]string{"id", "title", "content", "author", "created_at", "updated_at"}).
			AddRow(1, "First Post", "Content 1", "Alice", now, now)
		postMediaRows := sqlmock.NewRows([]string{"post_id", "media_id"}).AddRow(uint(1), uint(10))
		mediaRows := sqlmock.NewRows([]string{"id", "url", "type", "created_at", "updated_at"}).
			AddRow(10, "http://example.com/img.png", "image", now, now)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(postRows)
		mock.ExpectQuery(`SELECT \* FROM "post_media" WHERE "post_media"\."post_id" = \$1`).
			WithArgs(uint(1)).
			WillReturnRows(postMediaRows)
		mock.ExpectQuery(`SELECT \* FROM "media" WHERE "media"\."id" = \$1`).
			WithArgs(uint(10)).
			WillReturnRows(mediaRows)

		router.GET("/posts/:id", GetPost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/posts/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response models.Post
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(1), response.ID)
		assert.Equal(t, "First Post", response.Title)
		require.Len(t, response.Media, 1)
		assert.Equal(t, uint(10), response.Media[0].ID)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid ID", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		router.GET("/posts/:id", GetPost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/posts/invalid", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(99), 1).
			WillReturnError(gorm.ErrRecordNotFound)

		router.GET("/posts/:id", GetPost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/posts/99", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnError(errors.New("db error"))

		router.GET("/posts/:id", GetPost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/posts/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestCreatePost(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "posts"`).
			WithArgs("New Post", "Post content", "Alice", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectCommit()

		body := `{"title":"New Post","content":"Post content","author":"Alice"}`
		router.POST("/posts", CreatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var response models.Post
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(1), response.ID)
		assert.Equal(t, "New Post", response.Title)
		assert.Equal(t, "Post content", response.Content)
		assert.Equal(t, "Alice", response.Author)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("success with media", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "posts"`).
			WithArgs("Media Post", "With image", "Alice", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
		mock.ExpectExec(`INSERT INTO "post_media"`).
			WithArgs(uint(2), uint(5)).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		body := `{"title":"Media Post","content":"With image","author":"Alice","media":[{"id":5}]}`
		router.POST("/posts", CreatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var response models.Post
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(2), response.ID)
		require.Len(t, response.Media, 1)
		assert.Equal(t, uint(5), response.Media[0].ID)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("missing required fields", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		body := `{"title":"Missing Content"}`
		router.POST("/posts", CreatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "posts"`).
			WithArgs("New Post", "Post content", "", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		body := `{"title":"New Post","content":"Post content"}`
		router.POST("/posts", CreatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUpdatePost(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "author", "created_at", "updated_at"}).
			AddRow(1, "Old Title", "Old Content", "Alice", now, now)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectQuery(`SELECT \* FROM "post_media" WHERE "post_media"\."post_id" = \$1`).
			WithArgs(uint(1)).
			WillReturnRows(sqlmock.NewRows([]string{"post_id", "media_id"}))
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "posts" SET`).
			WithArgs("New Title", "New Content", "Bob", sqlmock.AnyArg(), sqlmock.AnyArg(), uint(1)).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		body := `{"title":"New Title","content":"New Content","author":"Bob"}`
		router.PUT("/posts/:id", UpdatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/posts/1", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response models.Post
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(1), response.ID)
		assert.Equal(t, "New Title", response.Title)
		assert.Equal(t, "New Content", response.Content)
		assert.Equal(t, "Bob", response.Author)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid ID", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		router.PUT("/posts/:id", UpdatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/posts/abc", bytes.NewBufferString(`{"title":"T","content":"C"}`))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(99), 1).
			WillReturnError(gorm.ErrRecordNotFound)

		router.PUT("/posts/:id", UpdatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/posts/99", bytes.NewBufferString(`{"title":"T","content":"C"}`))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("missing required fields", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "author", "created_at", "updated_at"}).
			AddRow(1, "Old Title", "Old Content", "Alice", now, now)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectQuery(`SELECT \* FROM "post_media" WHERE "post_media"\."post_id" = \$1`).
			WithArgs(uint(1)).
			WillReturnRows(sqlmock.NewRows([]string{"post_id", "media_id"}))

		router.PUT("/posts/:id", UpdatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/posts/1", bytes.NewBufferString(`{"title":""}`))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error on save", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "author", "created_at", "updated_at"}).
			AddRow(1, "Old Title", "Old Content", "Alice", now, now)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectQuery(`SELECT \* FROM "post_media" WHERE "post_media"\."post_id" = \$1`).
			WithArgs(uint(1)).
			WillReturnRows(sqlmock.NewRows([]string{"post_id", "media_id"}))
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "posts" SET`).
			WithArgs("New Title", "New Content", "Bob", sqlmock.AnyArg(), sqlmock.AnyArg(), uint(1)).
			WillReturnError(errors.New("update failed"))
		mock.ExpectRollback()

		body := `{"title":"New Title","content":"New Content","author":"Bob"}`
		router.PUT("/posts/:id", UpdatePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/posts/1", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDeletePost(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "author", "created_at", "updated_at"}).
			AddRow(1, "Title", "Content", "Alice", now, now)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM "post_media" WHERE "post_media"\."post_id" = \$1`).
			WithArgs(uint(1)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`DELETE FROM "posts" WHERE "posts"\."id" = \$1`).
			WithArgs(uint(1)).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		router.DELETE("/posts/:id", DeletePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/posts/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response utils.MessageResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, "Post deleted", response.Message)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid ID", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		router.DELETE("/posts/:id", DeletePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/posts/abc", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(99), 1).
			WillReturnError(gorm.ErrRecordNotFound)

		router.DELETE("/posts/:id", DeletePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/posts/99", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error on delete", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "author", "created_at", "updated_at"}).
			AddRow(1, "Title", "Content", "Alice", now, now)

		mock.ExpectQuery(`SELECT \* FROM "posts" WHERE "posts"\."id" = \$1 ORDER BY "posts"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM "post_media" WHERE "post_media"\."post_id" = \$1`).
			WithArgs(uint(1)).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec(`DELETE FROM "posts" WHERE "posts"\."id" = \$1`).
			WithArgs(uint(1)).
			WillReturnError(errors.New("delete failed"))
		mock.ExpectRollback()

		router.DELETE("/posts/:id", DeletePost)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/posts/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
