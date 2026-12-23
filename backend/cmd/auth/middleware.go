package auth

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jasparmetzger-dev/agora/conf"
)

// TokenVersions is the part of *database.Queries the middleware needs.
type TokenVersions interface {
	GetTokenVersion(ctx context.Context, id pgtype.UUID) (int32, error)
}

func AuthMiddleware(users TokenVersions) gin.HandlerFunc {
	return func(c *gin.Context) {
		//validate header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, gin.H{"error": "authorization header is required"})
			c.Abort()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2) // authorization in the form: bearer <token>
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format", "message": "use form 'Bearer <token>'"})
			return
		}
		tokenString := parts[1]

		//generate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(conf.SECRET_KEY), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}

		userId, ok := claims["userId"].(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}
		var id pgtype.UUID
		if err := id.Scan(userId); err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}

		//reject tokens from before the last password change, or of deleted users
		current, err := users.GetTokenVersion(c, id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("auth: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
		// Tokens issued before versions existed count as version 0, like existing users.
		version, _ := claims["version"].(float64)
		if err != nil || int32(version) != current {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set("UserId", userId)

		c.Next()
	}
}
