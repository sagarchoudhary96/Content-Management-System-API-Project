package controllers

import (
	"cms-backend/utils"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// parseIDParam extracts and parses the ":id" path parameter into a uint.
func parseIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPError{
			Code:    http.StatusBadRequest,
			Message: "Invalid ID",
		})
		return 0, false
	}
	return uint(id), true
}

// respondFindError writes a 404 response for ErrRecordNotFound or a 500 response otherwise.
func respondFindError(c *gin.Context, err error, notFoundMessage string) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, utils.HTTPError{
			Code:    http.StatusNotFound,
			Message: notFoundMessage,
		})
		return
	}
	c.JSON(http.StatusInternalServerError, utils.HTTPError{
		Code:    http.StatusInternalServerError,
		Message: err.Error(),
	})
}

// execInTx runs fn inside a database transaction and handles rollback/error responses.
func execInTx(c *gin.Context, db *gorm.DB, fn func(tx *gorm.DB) error) bool {
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, utils.HTTPError{
			Code:    http.StatusInternalServerError,
			Message: tx.Error.Error(),
		})
		return false
	}

	if err := fn(tx); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, utils.HTTPError{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return false
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.HTTPError{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return false
	}

	return true
}
