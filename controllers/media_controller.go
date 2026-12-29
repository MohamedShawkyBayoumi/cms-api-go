package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"cms-backend/models"
	"cms-backend/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func mediaError(c *gin.Context, code int, message string) {
	c.JSON(code, utils.HTTPError{Code: code, Message: message})
}

func mediaDBError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		mediaError(c, http.StatusNotFound, "Media not found")
		return
	}
	_ = c.Error(err)
	mediaError(c, http.StatusInternalServerError, "Database operation failed")
}

func mediaID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 31)
	if err != nil || id == 0 {
		mediaError(c, http.StatusBadRequest, "Invalid media ID")
		return 0, false
	}
	return uint(id), true
}

// GetMedia lists all media records.
func GetMedia(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var items []models.Media
	if err := db.Find(&items).Error; err != nil {
		mediaDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

// GetMediaByID retrieves one media record by ID.
func GetMediaByID(c *gin.Context) {
	id, ok := mediaID(c)
	if !ok {
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var item models.Media
	if err := db.First(&item, id).Error; err != nil {
		mediaDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

// CreateMedia registers an existing file by URL or path and media type.
func CreateMedia(c *gin.Context) {
	var input struct {
		URL  string `json:"url" binding:"required,max=255"`
		Type string `json:"type" binding:"required,max=50"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		mediaError(c, http.StatusBadRequest, "URL and type are required and must be at most 255 and 50 characters respectively.")
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	item := models.Media{URL: input.URL, Type: input.Type}
	if err := db.Create(&item).Error; err != nil {
		mediaDBError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

// DeleteMedia removes the record and its post associations, leaving the file intact.
func DeleteMedia(c *gin.Context) {
	id, ok := mediaID(c)
	if !ok {
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	result := db.Delete(&models.Media{}, id)
	if result.Error != nil {
		mediaDBError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		mediaError(c, http.StatusNotFound, "Media not found")
		return
	}
	c.JSON(http.StatusOK, utils.MessageResponse{Message: "Media deleted"})
}
