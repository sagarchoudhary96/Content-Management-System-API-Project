package controllers

import (
	"cms-backend/models"
	"cms-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetPages retrieves all pages.
// @Summary List all pages
// @Description Retrieve all CMS pages
// @Tags pages
// @Produce json
// @Success 200 {array} models.Page
// @Failure 500 {object} utils.HTTPError
// @Router /pages [get]
func GetPages(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var pages []models.Page
	if err := db.Find(&pages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.HTTPError{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, pages)
}

// GetPage retrieves a specific page by ID.
// @Summary Get a page by ID
// @Description Retrieve a single CMS page by its ID
// @Tags pages
// @Produce json
// @Param id path int true "Page ID"
// @Success 200 {object} models.Page
// @Failure 400 {object} utils.HTTPError
// @Failure 404 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /pages/{id} [get]
func GetPage(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var page models.Page
	if err := db.First(&page, id).Error; err != nil {
		respondFindError(c, err, "Page not found")
		return
	}

	c.JSON(http.StatusOK, page)
}

// CreatePage creates a new page.
// @Summary Create a new page
// @Description Create a new CMS page with title and content
// @Tags pages
// @Accept json
// @Produce json
// @Param page body models.Page true "Page payload"
// @Success 201 {object} models.Page
// @Failure 400 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /pages [post]
func CreatePage(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var page models.Page
	if err := c.ShouldBindJSON(&page); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	if !execInTx(c, db, func(tx *gorm.DB) error {
		return tx.Create(&page).Error
	}) {
		return
	}

	c.JSON(http.StatusCreated, page)
}

// UpdatePage updates an existing page by ID.
// @Summary Update a page
// @Description Update an existing CMS page by ID
// @Tags pages
// @Accept json
// @Produce json
// @Param id path int true "Page ID"
// @Param page body models.Page true "Updated page payload"
// @Success 200 {object} models.Page
// @Failure 400 {object} utils.HTTPError
// @Failure 404 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /pages/{id} [put]
func UpdatePage(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var page models.Page
	if err := db.First(&page, id).Error; err != nil {
		respondFindError(c, err, "Page not found")
		return
	}

	var input models.Page
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	page.Title = input.Title
	page.Content = input.Content

	if !execInTx(c, db, func(tx *gorm.DB) error {
		return tx.Save(&page).Error
	}) {
		return
	}

	c.JSON(http.StatusOK, page)
}

// DeletePage deletes a page by ID.
// @Summary Delete a page
// @Description Delete a CMS page by ID
// @Tags pages
// @Produce json
// @Param id path int true "Page ID"
// @Success 200 {object} utils.MessageResponse
// @Failure 400 {object} utils.HTTPError
// @Failure 404 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /pages/{id} [delete]
func DeletePage(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var page models.Page
	if err := db.First(&page, id).Error; err != nil {
		respondFindError(c, err, "Page not found")
		return
	}

	if !execInTx(c, db, func(tx *gorm.DB) error {
		return tx.Delete(&page).Error
	}) {
		return
	}

	c.JSON(http.StatusOK, utils.MessageResponse{Message: "Page deleted"})
}
