package handlers

import (
	"net/http"

	repository "recipe-vault-api/internal/adapters/repository/mongodb"
	"recipe-vault-api/internal/core/domain"

	"github.com/gin-gonic/gin"
)

type RecipeHandler struct {
	repo *repository.RecipeRepository
}

func NewRecipeHandler(repo *repository.RecipeRepository) *RecipeHandler {
	return &RecipeHandler{repo: repo}
}

// CreateRecipe - POST /api/v1/recipes
func (h *RecipeHandler) CreateRecipe(c *gin.Context) {
	var recipe domain.Recipe

	if err := c.ShouldBindJSON(&recipe); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Pobierz userID z JWT token
	recipe.UserID = "user123"

	if err := h.repo.Create(&recipe); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, recipe)
}

// GetRecipes - GET /api/v1/recipes
func (h *RecipeHandler) GetRecipes(c *gin.Context) {
	// TODO: Pobierz userID z JWT token
	userID := "user123"

	recipes, err := h.repo.GetAll(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, recipes)
}

// GetRecipe - GET /api/v1/recipes/:id
func (h *RecipeHandler) GetRecipe(c *gin.Context) {
	id := c.Param("id")
	userID := "user123" // TODO: Z JWT

	recipe, err := h.repo.GetByID(id, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Recipe not found"})
		return
	}

	c.JSON(http.StatusOK, recipe)
}

// UpdateRecipe - PUT /api/v1/recipes/:id
func (h *RecipeHandler) UpdateRecipe(c *gin.Context) {
	id := c.Param("id")
	userID := "user123" // TODO: Z JWT

	var recipe domain.Recipe
	if err := c.ShouldBindJSON(&recipe); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.Update(id, userID, &recipe); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Recipe updated successfully"})
}

// DeleteRecipe - DELETE /api/v1/recipes/:id
func (h *RecipeHandler) DeleteRecipe(c *gin.Context) {
	id := c.Param("id")
	userID := "user123" // TODO: Z JWT

	if err := h.repo.Delete(id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Recipe deleted successfully"})
}
