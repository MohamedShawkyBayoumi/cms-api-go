package controllers

import (
	"cms-backend/models"
	"cms-backend/utils"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errInvalidMedia = errors.New("media IDs must be unique and refer to existing media")

// Pointer fields distinguish omitted updates from explicit empty strings.
type postInput struct {
	Title    *string `json:"title" binding:"omitempty,min=1,max=255"`
	Content  *string `json:"content" binding:"omitempty,min=1"`
	Author   *string `json:"author" binding:"omitempty,max=100"`
	MediaIDs []uint  `json:"media_ids" binding:"omitempty,unique,dive,gt=0"`
}

func (in postInput) apply(post *models.Post) {
	if in.Title != nil {
		post.Title = *in.Title
	}
	if in.Content != nil {
		post.Content = *in.Content
	}
	if in.Author != nil {
		post.Author = *in.Author
	}
}

func postError(c *gin.Context, code int, message string) {
	c.JSON(code, utils.HTTPError{Code: code, Message: message})
}

func postDBError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		postError(c, http.StatusNotFound, "Post not found")
	case errors.Is(err, errInvalidMedia):
		postError(c, http.StatusBadRequest, errInvalidMedia.Error())
	default:
		_ = c.Error(err)
		postError(c, http.StatusInternalServerError, "Database operation failed")
	}
}

func postID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 31)
	if err != nil || id == 0 {
		postError(c, http.StatusBadRequest, "Invalid post ID")
		return 0, false
	}
	return uint(id), true
}

// GetPosts filters posts by partial title and exact author.
func GetPosts(c *gin.Context) {
	query := c.MustGet("db").(*gorm.DB)
	if title := c.Query("title"); title != "" {
		query = query.Where("title ILIKE ?", "%"+title+"%")
	}
	if author := c.Query("author"); author != "" {
		query = query.Where("author = ?", author)
	}
	var posts []models.Post
	if err := query.Preload("Media").Find(&posts).Error; err != nil {
		postDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, posts)
}

// GetPost retrieves a post and its associated media.
func GetPost(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var post models.Post
	if err := db.Preload("Media").First(&post, id).Error; err != nil {
		postDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, post)
}

// loadPostMedia resolves existing records without allowing edits to shared media.
func loadPostMedia(tx *gorm.DB, post *models.Post, ids []uint) error {
	post.Media = []models.Media{}
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Find(&post.Media, ids).Error; err != nil {
		return err
	}
	if len(post.Media) != len(ids) {
		return errInvalidMedia
	}
	return nil
}

// CreatePost creates a post and links the supplied media_ids atomically.
func CreatePost(c *gin.Context) {
	var input postInput
	if err := c.ShouldBindJSON(&input); err != nil || input.Title == nil || input.Content == nil {
		postError(c, http.StatusBadRequest, "Invalid post data. Title and content are required.")
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var post models.Post
	input.apply(&post)
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := loadPostMedia(tx, &post, input.MediaIDs); err != nil {
			return err
		}
		return tx.Omit("Media.*").Create(&post).Error
	})
	if err != nil {
		postDBError(c, err)
		return
	}
	c.JSON(http.StatusCreated, post)
}

// UpdatePost preserves omitted fields. An empty media_ids array clears all links.
func UpdatePost(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	var input postInput
	if err := c.ShouldBindJSON(&input); err != nil || (input.Title == nil && input.Content == nil && input.Author == nil && input.MediaIDs == nil) {
		postError(c, http.StatusBadRequest, "Invalid or empty post update")
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var post models.Post
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&post, id).Error; err != nil {
			return err
		}
		input.apply(&post)
		if err := tx.Model(&post).Select("Title", "Content", "Author", "UpdatedAt").Updates(&post).Error; err != nil {
			return err
		}
		if input.MediaIDs == nil {
			return tx.Model(&post).Association("Media").Find(&post.Media)
		}
		if err := loadPostMedia(tx, &post, input.MediaIDs); err != nil {
			return err
		}
		return tx.Model(&post).Omit("Media.*").Association("Media").Replace(post.Media)
	})
	if err != nil {
		postDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, post)
}

// DeletePost deletes a post. Foreign keys remove its links and preserve shared media.
func DeletePost(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	result := db.Delete(&models.Post{}, id)
	if result.Error != nil {
		postDBError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		postDBError(c, gorm.ErrRecordNotFound)
		return
	}
	c.JSON(http.StatusOK, utils.MessageResponse{Message: "Post deleted"})
}
