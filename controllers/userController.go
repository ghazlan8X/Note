package controllers

import (
	"Note/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func GetUsers(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var users []models.User
		db.Find(&users)

		ctx.JSON(http.StatusOK, gin.H{"payload": users})
	}
}

func GetUserById(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var user models.User
		id := ctx.Param("id")

		if err := db.First(&user, id).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"payload": user})
	}
}

func Putuser(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var user models.User
		id := ctx.Param("id")

		if err := db.First(&user, id).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		var input models.User
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if input.Password != "" {
			hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
			input.Password = string(hash)
		} else {
			input.Password = user.Password
		}

		db.Model(&user).Updates(input)
		ctx.JSON(http.StatusOK, gin.H{"message": "succes edit user"})
	}
}

func DeleteUser(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var user models.User
		id := ctx.Param("id")

		if err := db.Delete(&user, id).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": "fail delete user"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"message": "succes"})
	}
}

func GetCurrentUser(db gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, _ := ctx.Get("user_id")
		var user models.User

		if err := db.First(&user, id).Error; err != nil {
			ctx.JSON(http.StatusOK, gin.H{"error": "user not found"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"ID":   user.ID,
			"Name": user.Name,
			// "Password": user.Password,
			"Role": user.Role,
		})
	}
}
