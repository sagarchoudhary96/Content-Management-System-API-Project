package controllers

import (
	"cms-backend/models"
	"cms-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetPosts retrieves all posts with optional filtering.
// @Summary List all posts
// @Description Retrieve all blog posts, optionally filtered by title and/or author
// @Tags posts
// @Produce json
// @Param title query string false "Filter posts by title (case-insensitive substring)"
// @Param author query string false "Filter posts by exact author"
// @Success 200 {array} models.Post
// @Failure 500 {object} utils.HTTPError
// @Router /posts [get]
func GetPosts(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var posts []models.Post

	title := c.Query("title")
	author := c.Query("author")

	query := db
	if title != "" {
		query = query.Where("title ILIKE ?", "%"+title+"%")
	}
	if author != "" {
		query = query.Where("author = ?", author)
	}

	// Use proper preloading for media relationships
	if err := query.Preload("Media").Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.HTTPError{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, posts)
}

// GetPost retrieves a specific post by ID.
// @Summary Get a post by ID
// @Description Retrieve a single blog post with its associated media by ID
// @Tags posts
// @Produce json
// @Param id path int true "Post ID"
// @Success 200 {object} models.Post
// @Failure 400 {object} utils.HTTPError
// @Failure 404 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /posts/{id} [get]
func GetPost(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var post models.Post
	if err := db.Preload("Media").First(&post, id).Error; err != nil {
		respondFindError(c, err, "Post not found")
		return
	}

	c.JSON(http.StatusOK, post)
}

// PostMediaInput represents a media reference attached to a post request.
type PostMediaInput struct {
	ID   uint   `json:"id" example:"1"`
	URL  string `json:"url,omitempty" example:"http://example.com/image.jpg"`
	Type string `json:"type,omitempty" example:"image"`
}

// PostInput represents the JSON request body for creating or updating a post.
type PostInput struct {
	Title   string           `json:"title" binding:"required" example:"First Post"`
	Content string           `json:"content" binding:"required" example:"Post content"`
	Author  string           `json:"author" example:"Admin"`
	Media   []PostMediaInput `json:"media"`
}

func toMediaModels(items []PostMediaInput) []models.Media {
	if items == nil {
		return nil
	}
	media := make([]models.Media, len(items))
	for i, m := range items {
		media[i] = models.Media{
			ID:   m.ID,
			URL:  m.URL,
			Type: m.Type,
		}
	}
	return media
}

// CreatePost creates a new post.
// @Summary Create a new post
// @Description Create a new blog post with optional author and media associations
// @Tags posts
// @Accept json
// @Produce json
// @Param post body PostInput true "Post payload"
// @Success 201 {object} models.Post
// @Failure 400 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /posts [post]
func CreatePost(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var input PostInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	post := models.Post{
		Title:   input.Title,
		Content: input.Content,
		Author:  input.Author,
		Media:   toMediaModels(input.Media),
	}

	if !execInTx(c, db, func(tx *gorm.DB) error {
		if len(post.Media) > 0 {
			// Associate existing media records by ID without overwriting them.
			return tx.Omit("Media.*").Create(&post).Error
		}
		return tx.Create(&post).Error
	}) {
		return
	}

	c.JSON(http.StatusCreated, post)
}

// UpdatePost updates an existing post.
// @Summary Update a post
// @Description Update an existing blog post and optionally replace its media associations
// @Tags posts
// @Accept json
// @Produce json
// @Param id path int true "Post ID"
// @Param post body PostInput true "Updated post payload"
// @Success 200 {object} models.Post
// @Failure 400 {object} utils.HTTPError
// @Failure 404 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /posts/{id} [put]
func UpdatePost(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var post models.Post
	if err := db.Preload("Media").First(&post, id).Error; err != nil {
		respondFindError(c, err, "Post not found")
		return
	}

	var input PostInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	post.Title = input.Title
	post.Content = input.Content
	post.Author = input.Author

	if !execInTx(c, db, func(tx *gorm.DB) error {
		if err := tx.Save(&post).Error; err != nil {
			return err
		}
		if input.Media != nil {
			return tx.Model(&post).Association("Media").Replace(toMediaModels(input.Media))
		}
		return nil
	}) {
		return
	}

	c.JSON(http.StatusOK, post)
}

// DeletePost deletes a post.
// @Summary Delete a post
// @Description Delete a blog post and its media associations by ID
// @Tags posts
// @Produce json
// @Param id path int true "Post ID"
// @Success 200 {object} utils.MessageResponse
// @Failure 400 {object} utils.HTTPError
// @Failure 404 {object} utils.HTTPError
// @Failure 500 {object} utils.HTTPError
// @Router /posts/{id} [delete]
func DeletePost(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var post models.Post
	if err := db.First(&post, id).Error; err != nil {
		respondFindError(c, err, "Post not found")
		return
	}

	if !execInTx(c, db, func(tx *gorm.DB) error {
		return tx.Select("Media").Delete(&post).Error
	}) {
		return
	}

	c.JSON(http.StatusOK, utils.MessageResponse{Message: "Post deleted"})
}