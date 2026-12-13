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

func TestGetPages(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		rows := sqlmock.NewRows([]string{"id", "title", "content", "created_at", "updated_at"}).
			AddRow(1, "First Page", "Content 1", now, now).
			AddRow(2, "Second Page", "Content 2", now, now)

		mock.ExpectQuery(`SELECT \* FROM "pages"`).WillReturnRows(rows)

		router.GET("/pages", GetPages)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/pages", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response []models.Page
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Len(t, response, 2)
		assert.Equal(t, "First Page", response[0].Title)
		assert.Equal(t, "Second Page", response[1].Title)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "pages"`).WillReturnError(errors.New("db failure"))

		router.GET("/pages", GetPages)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/pages", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetPage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		rows := sqlmock.NewRows([]string{"id", "title", "content", "created_at", "updated_at"}).
			AddRow(1, "About Us", "About content", now, now)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(rows)

		router.GET("/pages/:id", GetPage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/pages/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response models.Page
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(1), response.ID)
		assert.Equal(t, "About Us", response.Title)
		assert.Equal(t, "About content", response.Content)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid ID", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		router.GET("/pages/:id", GetPage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/pages/abc", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(99), 1).
			WillReturnError(gorm.ErrRecordNotFound)

		router.GET("/pages/:id", GetPage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/pages/99", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnError(errors.New("db error"))

		router.GET("/pages/:id", GetPage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodGet, "/pages/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestCreatePage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "pages"`).
			WithArgs("New Page", "Page body", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectCommit()

		body := `{"title":"New Page","content":"Page body"}`
		router.POST("/pages", CreatePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/pages", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var response models.Page
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(1), response.ID)
		assert.Equal(t, "New Page", response.Title)
		assert.Equal(t, "Page body", response.Content)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("missing required fields", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		body := `{"title":"Only Title"}`
		router.POST("/pages", CreatePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/pages", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("database error", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "pages"`).
			WithArgs("New Page", "Page body", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		body := `{"title":"New Page","content":"Page body"}`
		router.POST("/pages", CreatePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPost, "/pages", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUpdatePage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "created_at", "updated_at"}).
			AddRow(1, "Old Title", "Old Content", now, now)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "pages" SET`).
			WithArgs("Updated Title", "Updated Content", sqlmock.AnyArg(), sqlmock.AnyArg(), uint(1)).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		body := `{"title":"Updated Title","content":"Updated Content"}`
		router.PUT("/pages/:id", UpdatePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/pages/1", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response models.Page
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, uint(1), response.ID)
		assert.Equal(t, "Updated Title", response.Title)
		assert.Equal(t, "Updated Content", response.Content)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid ID", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		router.PUT("/pages/:id", UpdatePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/pages/bad", bytes.NewBufferString(`{"title":"T","content":"C"}`))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(99), 1).
			WillReturnError(gorm.ErrRecordNotFound)

		router.PUT("/pages/:id", UpdatePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/pages/99", bytes.NewBufferString(`{"title":"T","content":"C"}`))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("missing required fields", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "created_at", "updated_at"}).
			AddRow(1, "Old Title", "Old Content", now, now)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)

		router.PUT("/pages/:id", UpdatePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/pages/1", bytes.NewBufferString(`{"title":""}`))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error on save", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "created_at", "updated_at"}).
			AddRow(1, "Old Title", "Old Content", now, now)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "pages" SET`).
			WithArgs("Updated Title", "Updated Content", sqlmock.AnyArg(), sqlmock.AnyArg(), uint(1)).
			WillReturnError(errors.New("update failed"))
		mock.ExpectRollback()

		body := `{"title":"Updated Title","content":"Updated Content"}`
		router.PUT("/pages/:id", UpdatePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodPut, "/pages/1", bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDeletePage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "created_at", "updated_at"}).
			AddRow(1, "Page 1", "Content 1", now, now)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM "pages" WHERE "pages"\."id" = \$1`).
			WithArgs(uint(1)).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		router.DELETE("/pages/:id", DeletePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/pages/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response utils.MessageResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, "Page deleted", response.Message)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid ID", func(t *testing.T) {
		router, _, _ := utils.SetupRouterAndMockDB(t)

		router.DELETE("/pages/:id", DeletePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/pages/abc", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(99), 1).
			WillReturnError(gorm.ErrRecordNotFound)

		router.DELETE("/pages/:id", DeletePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/pages/99", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error on delete", func(t *testing.T) {
		router, _, mock := utils.SetupRouterAndMockDB(t)
		now := time.Now()

		existing := sqlmock.NewRows([]string{"id", "title", "content", "created_at", "updated_at"}).
			AddRow(1, "Page 1", "Content 1", now, now)

		mock.ExpectQuery(`SELECT \* FROM "pages" WHERE "pages"\."id" = \$1 ORDER BY "pages"\."id" LIMIT \$2`).
			WithArgs(uint(1), 1).
			WillReturnRows(existing)
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM "pages" WHERE "pages"\."id" = \$1`).
			WithArgs(uint(1)).
			WillReturnError(errors.New("delete failed"))
		mock.ExpectRollback()

		router.DELETE("/pages/:id", DeletePage)
		w := httptest.NewRecorder()
		req, err := http.NewRequest(http.MethodDelete, "/pages/1", nil)
		require.NoError(t, err)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}