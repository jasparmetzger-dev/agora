package api

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jasparmetzger-dev/agora/cmd/auth"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
)

// DELETE, "/profile", auth required, needs the password
func DeleteAccountHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	q := db.New(pool)
	return func(c *gin.Context) {
		//validate req
		var req struct {
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		user, ok := currentUser(q, c)
		if !ok {
			return
		}
		if !auth.CheckPasswordHash(req.Password, user.PasswordHash) {
			c.JSON(401, gin.H{"error": "password is incorrect"})
			return
		}

		var videos []pgtype.Text
		err := pgx.BeginFunc(c, pool, func(tx pgx.Tx) error {
			qtx := q.WithTx(tx)
			// Without the lock, a post created meanwhile would be deleted by the cascade and leave its video behind.
			if _, err := qtx.LockUser(c, user.ID); err != nil {
				return err
			}
			var err error
			if videos, err = qtx.DeletePostsByUserId(c, user.ID); err != nil {
				return err
			}
			_, err = qtx.DeleteUserById(c, user.ID) // likes and comments cascade
			return err
		})
		if errors.Is(err, pgx.ErrNoRows) {
			accountGone(c)
			return
		}
		if err != nil {
			serverError(c, err)
			return
		}

		// Only after the commit, so a failed deletion loses no videos.
		for _, video := range videos {
			if video.Valid {
				removeVideo(video.String)
			}
		}
		c.JSON(200, gin.H{"message": "account deleted"})
	}
}
