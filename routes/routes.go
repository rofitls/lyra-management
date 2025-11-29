package routes

import (
	"go-lyra-management/controllers"
	"go-lyra-management/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	api := r.Group("/lyra/v1/api")

	// --- PUBLIC ---
	api.POST("/login", controllers.Login)

	// --- PROTECTED ---
	auth := api.Group("/admin")
	auth.Use(middlewares.AuthMiddlewareWithDB())
	{

		// Heroes
		auth.POST("/heroes", controllers.UpdateHero)
		auth.GET("/heroes", controllers.GetHeroes)
		auth.GET("/heroes/by-key/:keyName", controllers.GetHeroByKeyName)

		//Gallery
		auth.POST("/galleries", controllers.UploadGallery)
		auth.PUT("/galleries/update/:id", controllers.UpdateGallery)
		auth.DELETE("/galleries/delete/:id", controllers.SoftDeleteGallery)
		auth.POST("/galleries/:id/status/:status", controllers.ActiveInactiveGallery)
		auth.GET("/galleries/type/:type", controllers.GetGalleryByGalleryableType)

		//Footer
		auth.PUT("/footers", controllers.UpdateFooter)
		auth.GET("/footers", controllers.GetFooter)

		//News
		auth.POST("/news", controllers.CreateNews)
		auth.PUT("/news", controllers.UpdateNews)
		auth.POST("/news/page", controllers.GetNewsByPage)
		auth.GET("/news/:id", controllers.GetNewsById)
		auth.DELETE("/news/:id", controllers.SoftDeleteNews)
		auth.POST("/news/:id/status/:status", controllers.ActiveInactiveNews)

		//Brand
		auth.POST("/brands", controllers.CreateBrand)
		auth.PUT("/brands", controllers.UpdateBrand)
		auth.POST("/brands/page", controllers.GetBrandByPage)
		auth.GET("/brands/:id", controllers.GetBrandById)
		auth.DELETE("/brands/:id", controllers.SoftDeleteBrand)
		auth.POST("/brands/:id/status/:status", controllers.ActiveInactiveBrand)

		//Category
		auth.POST("/categories", controllers.CreateCategory)
		auth.PUT("/categories", controllers.UpdateCategory)
		auth.POST("/categories/page", controllers.GetCategoryByPage)
		auth.GET("/categories/:id", controllers.GetCategoryById)
		auth.DELETE("/categories/:id", controllers.SoftDeleteCategory)
		auth.POST("/categories/:id/status/:status", controllers.ActiveInactiveCategory)

		//Product
		auth.POST("/products", controllers.CreateProduct)
		auth.PUT("/products", controllers.UpdateProduct)
		auth.POST("/products/page", controllers.GetProductByPage)
		auth.GET("/products/:id", controllers.GetProductById)
		auth.DELETE("/products/:id", controllers.SoftDeleteProduct)
		auth.POST("/products/:id/status/:status", controllers.ActiveInactiveProduct)
	}
}
