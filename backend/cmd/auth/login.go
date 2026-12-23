package auth

import (
	"context"
	"errors"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
	"github.com/jasparmetzger-dev/agora/conf"
)

// The same for unknown users and wrong passwords, so login doesn't reveal who has an account.
var errBadCredentials = errors.New("username or password is incorrect")

// A valid hash (default cost) that belongs to nobody.
var unknownUserHash, _ = HashPassword("unknown user")

func LoginHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		//handle input
		var req struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required,min=8"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		//log in
		token, err := login(req.Username, req.Password, c.Request.Context(), q)
		if err != nil {
			if errors.Is(err, errBadCredentials) {
				c.JSON(401, gin.H{"error": err.Error()})
				return
			}
			log.Printf("login: %v", err)
			c.JSON(500, gin.H{"error": "internal server error"})
			return
		}
		c.JSON(200, gin.H{"token": token})
	}
}

func login(username, password string, ctx context.Context, q *db.Queries) (string, error) {
	//verify user
	user, err := q.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		CheckPasswordHash(password, unknownUserHash) // take as long as for a real user
		return "", errBadCredentials
	}
	if err != nil {
		return "", err
	}
	if !CheckPasswordHash(password, user.PasswordHash) {
		return "", errBadCredentials
	}

	//generate token
	token, err := GenerateJWT(user.ID.String(), user.TokenVersion, conf.SECRET_KEY)
	if err != nil {
		return "", err
	}
	return token, nil
}
