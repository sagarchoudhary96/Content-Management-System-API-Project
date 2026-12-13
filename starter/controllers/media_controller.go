package controllers

import (
	"cms-backend/models"
	"cms-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetMedia retrieves all media items.
// @Summary List all media
// @Description Retrieve all media items
// @Tags media
// @Produce json
// @Success 200 {array} models.Media
// @Failure 500 {object} utils.HTTPError
// @Router /media [get]
func GetMedia(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var media []models.Media
	if err := db.Find(&media).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.HTTPError{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, media)
}

// GetMediaByID retrieves a specific media item by ID.
// @Summary Get media by ID
// @Description Retrieve a single media item by its ID
// @Tags media
// @Produce json
// @Param id path int true "Media ID"
// @Success 200 {object} models.Media
// @Failure 400 {object} utils.HTTPError
// @Failure 404 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /media/{id} [get]
func GetMediaByID(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var media models.Media
	if err := db.First(&media, id).Error; err != nil {
		respondFindError(c, err, "Media not found")
		return
	}

	c.JSON(http.StatusOK, media)
}

// CreateMedia creates a new media record.
// @Summary Create media
// @Description Create a new media record with URL and type
// @Tags media
// @Accept json
// @Produce json
// @Param media body models.Media true "Media payload"
// @Success 201 {object} models.Media
// @Failure 400 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /media [post]
func CreateMedia(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var media models.Media
	if err := c.ShouldBindJSON(&media); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	if !execInTx(c, db, func(tx *gorm.DB) error {
		return tx.Create(&media).Error
	}) {
		return
	}

	c.JSON(http.StatusCreated, media)
}

// DeleteMedia deletes a media record by ID.
// @Summary Delete media
// @Description Delete a media record by ID
// @Tags media
// @Produce json
// @Param id path int true "Media ID"
// @Success 200 {object} utils.MessageResponse
// @Failure 400 {object} utils.HTTPError
// @Failure 404 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /media/{id} [delete]
func DeleteMedia(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var media models.Media
	if err := db.First(&media, id).Error; err != nil {
		respondFindError(c, err, "Media not found")
		return
	}

	if !execInTx(c, db, func(tx *gorm.DB) error {
		return tx.Delete(&media).Error
	}) {
		return
	}

	c.JSON(http.StatusOK, utils.MessageResponse{Message: "Media deleted"})
}
