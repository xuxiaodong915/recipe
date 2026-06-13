package handlers

import (
	"net/http"
	"strconv"

	"go-chain/database"
	"go-chain/models"

	"github.com/gin-gonic/gin"
)

// CreateMessage handles POST /api/messages
func CreateMessage(c *gin.Context) {
	db := database.GetDB()

	var req struct {
		UserID   string `json:"user_id" binding:"required"`
		UserName string `json:"user_name"`
		Content  string `json:"content" binding:"required"`
		RecipeID *uint  `json:"recipe_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.UserName == "" {
		req.UserName = "匿名用户"
	}

	msg := models.Message{
		UserID:   req.UserID,
		UserName: req.UserName,
		Content:  req.Content,
		RecipeID: req.RecipeID,
	}
	if err := db.Create(&msg).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Preload recipe if present
	if req.RecipeID != nil {
		db.Preload("Recipe.Category").First(&msg, msg.ID)
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": msg.ToResponse(),
	})
}

// GetMessages handles GET /api/messages?page=1&size=20&recipe_id=0
func GetMessages(c *gin.Context) {
	db := database.GetDB()

	pageStr := c.Query("page")
	sizeStr := c.Query("size")
	recipeIDStr := c.Query("recipe_id")

	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(sizeStr)
	if size < 1 || size > 50 {
		size = 20
	}

	query := db.Model(&models.Message{}).Preload("Recipe.Category")

	// Optional recipe filter
	if recipeIDStr != "" {
		recipeID, err := strconv.Atoi(recipeIDStr)
		if err == nil && recipeID > 0 {
			query = query.Where("recipe_id = ?", recipeID)
		}
	}

	var total int64
	query.Count(&total)

	var messages []models.Message
	query.Order("created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&messages)

	items := make([]models.MessageResponse, len(messages))
	for i, m := range messages {
		items[i] = m.ToResponse()
	}

	c.JSON(http.StatusOK, models.MessageListResponse{
		Messages: items,
		Total:    total,
		Page:     page,
		Size:     size,
	})
}

// DeleteMessage handles DELETE /api/messages/:id?user_id=xxx
func DeleteMessage(c *gin.Context) {
	db := database.GetDB()

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid message id"})
		return
	}

	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Only allow deleting own messages
	result := db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Message{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "message not found or not owned by you"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
