package auth

import (
	"log"

	"github.com/gin-gonic/gin"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
	"github.com/jasparmetzger-dev/agora/conf"
)

func RegisterHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username" binding:"required,max=255"`
			Email    string `json:"email" binding:"required,email,max=255"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if err := ValidatePassword(req.Password); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		token, err := register(req.Username, req.Email, req.Password, c, q)
		if db.IsDuplicate(err) {
			c.JSON(409, gin.H{"error": "username or email is already taken"})
			return
		}
		if err != nil {
			log.Printf("register: %v", err)
			c.JSON(500, gin.H{"error": "internal server error"})
			return
		}
		c.JSON(200, gin.H{"token": token})
	}
}

func register(username, email, password string, c *gin.Context, q *db.Queries) (string, error) {
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return "", err
	}
	user, err := q.CreateUser(c, db.CreateUserParams{
		Username:     username,
		Email:        email,
		PasswordHash: hashedPassword,
	})
	if err != nil {
		return "", err
	}
	return GenerateJWT(user.ID.String(), user.TokenVersion, conf.SECRET_KEY)
}
