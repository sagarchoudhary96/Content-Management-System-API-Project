package routes

import (
	"cms-backend/controllers"
	_ "cms-backend/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// InitializeRoutes sets up all API routes and Swagger documentation endpoint.
func InitializeRoutes(router *gin.Engine, db *gorm.DB) {
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	api := router.Group("/api/v1")
	{
		// Page routes
		api.GET("/pages", controllers.GetPages)
		api.GET("/pages/:id", controllers.GetPage)
		api.POST("/pages", controllers.CreatePage)
		api.PUT("/pages/:id", controllers.UpdatePage)
		api.DELETE("/pages/:id", controllers.DeletePage)

		// Post routes
		api.GET("/posts", controllers.GetPosts)
		api.GET("/posts/:id", controllers.GetPost)
		api.POST("/posts", controllers.CreatePost)
		api.PUT("/posts/:id", controllers.UpdatePost)
		api.DELETE("/posts/:id", controllers.DeletePost)

		// Media routes
		api.GET("/media", controllers.GetMedia)
		api.GET("/media/:id", controllers.GetMediaByID)
		api.POST("/media", controllers.CreateMedia)
		api.DELETE("/media/:id", controllers.DeleteMedia)
	}
}
