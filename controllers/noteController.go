package controllers

import (
	"Note/models"
	"Note/utils"
	"net/http"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func getUserID(ctx *gin.Context) (uint, error) {

	tokenString, err := ctx.Cookie("token")
	if err != nil {
		return 0, err
	}

	token, err := utils.ValidToken(tokenString)
	if err != nil || !token.Valid {
		return 0, err
	}

	claims := token.Claims.(jwt.MapClaims)

	userID := uint(claims["user_id"].(float64))

	return userID, nil
}

func GetNote(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, err := getUserID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		var notes []models.Note

		if err := db.Where("user_id = ?", userID).Find(&notes).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"note": notes,
		})

	}
}

func GetNoteById(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, err := getUserID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		id := ctx.Param("id")

		var note models.Note

		if err := db.Where("id =? AND user_id =?", id, userID).First(&note).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "note not found",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"Title":   note.Title,
			"Content": note.Content,
		})
	}
}

type NoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func PostNote(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, err := getUserID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		var req NoteRequest

		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		note := models.Note{
			Title:   req.Title,
			Content: req.Content,
			UserID:  userID,
		}

		if err := db.Create(&note).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "succes Create note",
			"Title":   note.Title,
			"Content": note.Content,
		})
	}
}

func PutNote(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.Param("id")

		userID, err := getUserID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		var req NoteRequest

		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		var note models.Note

		if err := db.Where("id =? AND user_id =?", id, userID).First(&note).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "note not found",
			})
			return
		}

		note.Title = req.Title
		note.Content = req.Content

		if err := db.Save(&note).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "succes edit",
			"Title":   note.Title,
			"Content": note.Content,
		})
	}
}

func DeleteNote(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.Param("id")

		userID, err := getUserID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		var note models.Note

		if err := db.Where("id =? AND user_id =?", id, userID).First(&note).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "note not found",
			})
			return
		}

		if err := db.Delete(&note).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"message": "succes delete"})
	}
}
