package controllers

import (
	"Note/models"
	"Note/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Register(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.UserRequest

		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		hashPass, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

		NewUser := models.User{
			Name:     input.Name,
			Password: string(hashPass),
		}

		if err := db.Create(&NewUser).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "fail create account"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"message": "succes create user"})
	}
}

func Login(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.UserRequest
		var user models.User

		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result := db.Where("name = ?", input.Name).First(&user)
		if result.RowsAffected == 0 {
			ctx.JSON(http.StatusUnauthorized, gin.H{"message": "User not found"})
			return
		}

		err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "password wrong"})
			return
		}

		token, _ := utils.GenerateToken(user.ID, user.Role)

		ctx.SetCookie("token", token, 3600*24, "/", "", false, true)

		ctx.JSON(http.StatusOK, gin.H{
			"message": "Login berhasil",
			"token":   token,
		})
	}
}

func Logout(ctx *gin.Context) {
	ctx.SetCookie("token", "", -1, "/", "localhost", false, true)
	ctx.JSON(http.StatusOK, gin.H{"message": "Berhasil logout"})
}
