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

func TestGetMedia(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		rows := sqlmock.NewRows([]string{"id", "url", "type", "created_at", "updated_at"}).
			AddRow(1, "http://example.com/1.jpg", "image", now, now).
			AddRow(2, "http://example.com/2.mp4", "video", now, now)

		mock.ExpectQuery(`SELECT \* FROM "media"`).WillReturnRows(rows)

		router.GET("/media", GetMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/media", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response []models.Media
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Len(t, response, 2)
		assert.Equal(t, "http://example.com/1.jpg", response[0].URL)
		assert.Equal(t, "video", response[1].Type)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "media"`).WillReturnError(errors.New("db failure"))

		router.GET("/media", GetMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/media", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetMediaByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		rows := sqlmock.NewRows([]string{"id", "url", "type", "created_at", "updated_at"}).
			AddRow(1, "http://example.com/1.jpg", "image", now, now)

		mock.ExpectQuery(`SELECT \* FROM "media" WHERE "media"\."id" = \$1 ORDER BY "media"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(rows)

		router.GET("/media/:id", GetMediaByID)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/media/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response models.Media
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(1), response.ID)
		assert.Equal(t, "http://example.com/1.jpg", response.URL)
		assert.Equal(t, "image", response.Type)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid ID", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		router.GET("/media/:id", GetMediaByID)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/media/abc", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "media" WHERE "media"\."id" = \$1 ORDER BY "media"\."id" LIMIT \$2`).
			WithArgs(uint(99), 1).
			WillReturnError(gorm.ErrRecordNotFound)

		router.GET("/media/:id", GetMediaByID)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/media/99", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "media" WHERE "media"\."id" = \$1 ORDER BY "media"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnError(errors.New("db error"))

		router.GET("/media/:id", GetMediaByID)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/media/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestCreateMedia(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "media"`).
			WithArgs("http://example.com/1.jpg", "image", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectCommit()

		body := `{"url":"http://example.com/1.jpg","type":"image"}`
		router.POST("/media", CreateMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/media", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var response models.Media
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(1), response.ID)
		assert.Equal(t, "http://example.com/1.jpg", response.URL)
		assert.Equal(t, "image", response.Type)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("missing required fields", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		body := `{"url":"http://example.com/1.jpg"}`
		router.POST("/media", CreateMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/media", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "media"`).
			WithArgs("http://example.com/1.jpg", "image", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		body := `{"url":"http://example.com/1.jpg","type":"image"}`
		router.POST("/media", CreateMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/media", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDeleteMedia(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "url", "type", "created_at", "updated_at"}).
			AddRow(1, "http://example.com/1.jpg", "image", now, now)

		mock.ExpectQuery(`SELECT \* FROM "media" WHERE "media"\."id" = \$1 ORDER BY "media"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM "media" WHERE "media"\."id" = \$1`).
			WithArgs(uint(1)).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		router.DELETE("/media/:id", DeleteMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/media/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response utils.MessageResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, "Media deleted", response.Message)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid ID", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		router.DELETE("/media/:id", DeleteMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/media/abc", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "media" WHERE "media"\."id" = \$1 ORDER BY "media"\."id" LIMIT \$2`).
			WithArgs(uint(99), 1).
			WillReturnError(gorm.ErrRecordNotFound)

		router.DELETE("/media/:id", DeleteMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/media/99", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error on delete", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "url", "type", "created_at", "updated_at"}).
			AddRow(1, "http://example.com/1.jpg", "image", now, now)

		mock.ExpectQuery(`SELECT \* FROM "media" WHERE "media"\."id" = \$1 ORDER BY "media"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM "media" WHERE "media"\."id" = \$1`).
			WithArgs(uint(1)).
			WillReturnError(errors.New("delete failed"))
		mock.ExpectRollback()

		router.DELETE("/media/:id", DeleteMedia)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/media/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}


