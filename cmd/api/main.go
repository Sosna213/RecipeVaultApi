package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"recipe-vault-api/internal/adapters/config"
	"recipe-vault-api/internal/adapters/database"
	handlers "recipe-vault-api/internal/adapters/http"
	repository "recipe-vault-api/internal/adapters/repository/mongodb"
)

func main() {
	err := godotenv.Load("../../.env")

	if err != nil {
		log.Fatal("Error loading .env file")
	}
	cfg := config.Load()

	mongodb, err := database.ConnectMongoDB(cfg.MongoURI, cfg.DatabaseName)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer mongodb.Disconnect()

	recipeRepo := repository.NewRecipeRepository(mongodb.Database)

	recipeHandler := handlers.NewRecipeHandler(recipeRepo)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	{
		recipes := api.Group("/recipes")
		{
			recipes.GET("", recipeHandler.GetRecipes)
			recipes.GET("/:id", recipeHandler.GetRecipe)
			recipes.POST("", recipeHandler.CreateRecipe)
			recipes.PUT("/:id", recipeHandler.UpdateRecipe)
			recipes.DELETE("/:id", recipeHandler.DeleteRecipe)
		}
	}

	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
