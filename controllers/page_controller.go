package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"cms-backend/models"
	"cms-backend/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func pageError(c *gin.Context, code int, message string) {
	c.JSON(code, utils.HTTPError{Code: code, Message: message})
}

func pageDBError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		pageError(c, http.StatusNotFound, "Page not found")
		return
	}
	_ = c.Error(err)
	pageError(c, http.StatusInternalServerError, "Database operation failed")
}

func findPage(c *gin.Context, db *gorm.DB) (*models.Page, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 31)
	if err != nil || id == 0 {
		pageError(c, http.StatusBadRequest, "Invalid page ID")
		return nil, false
	}
	var page models.Page
	if err := db.First(&page, uint(id)).Error; err != nil {
		pageDBError(c, err)
		return nil, false
	}
	return &page, true
}

// GetPages returns all CMS pages.
func GetPages(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var pages []models.Page
	if err := db.Find(&pages).Error; err != nil {
		pageDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, pages)
}

// GetPage retrieves a page by ID.
func GetPage(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	if page, ok := findPage(c, db); ok {
		c.JSON(http.StatusOK, page)
	}
}

// CreatePage accepts only the title and content from the client.
func CreatePage(c *gin.Context) {
	var input struct {
		Title   string `json:"title" binding:"required,max=255"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		pageError(c, http.StatusBadRequest, "Title and content are required. Title must be at most 255 characters.")
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	page := models.Page{Title: input.Title, Content: input.Content}
	if err := db.Create(&page).Error; err != nil {
		pageDBError(c, err)
		return
	}
	c.JSON(http.StatusCreated, page)
}

// UpdatePage changes only the supplied fields and returns the saved page.
func UpdatePage(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	page, ok := findPage(c, db)
	if !ok {
		return
	}
	var input struct {
		Title   *string `json:"title" binding:"omitempty,min=1,max=255"`
		Content *string `json:"content" binding:"omitempty,min=1"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || (input.Title == nil && input.Content == nil) {
		pageError(c, http.StatusBadRequest, "Provide a non-empty title or content. Title must be at most 255 characters.")
		return
	}
	changes := make(map[string]any)
	if input.Title != nil {
		changes["title"] = *input.Title
	}
	if input.Content != nil {
		changes["content"] = *input.Content
	}
	result := db.Model(page).Clauses(clause.Returning{}).Updates(changes)
	if !pageWriteSucceeded(c, result) {
		return
	}
	c.JSON(http.StatusOK, page)
}

// DeletePage permanently removes the requested page.
func DeletePage(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	page, ok := findPage(c, db)
	if !ok {
		return
	}
	if !pageWriteSucceeded(c, db.Delete(page)) {
		return
	}
	c.JSON(http.StatusOK, utils.MessageResponse{Message: "Page deleted"})
}

// A concurrent delete can remove the page after findPage succeeds.
func pageWriteSucceeded(c *gin.Context, result *gorm.DB) bool {
	if result.Error != nil {
		pageDBError(c, result.Error)
		return false
	}
	if result.RowsAffected == 0 {
		pageDBError(c, gorm.ErrRecordNotFound)
		return false
	}
	return true
}
