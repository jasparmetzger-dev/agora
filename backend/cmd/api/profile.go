package api

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jasparmetzger-dev/agora/cmd/auth"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
	"github.com/jasparmetzger-dev/agora/conf"
)

// GET, "/profile"
func GetProfileHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := currentUser(q, c)
		if !ok {
			return
		}
		c.JSON(200, gin.H{"user": newUserResponse(user)})
	}
}

// publicUser is what other users may see: no email.
type publicUser struct {
	ID        pgtype.UUID
	Username  string
	CreatedAt pgtype.Timestamptz
}

// GET, "/profile/:id", the profile and posts of any user
func GetUserProfileHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathId(c, "id", "user")
		if !ok {
			return
		}
		user, err := q.GetUserById(c, id)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(404, gin.H{"error": "user not found"})
			return
		}
		if err != nil {
			serverError(c, err)
			return
		}
		posts, err := q.ListPublicPostsByUserId(c, id)
		if err != nil {
			serverError(c, err)
			return
		}
		if posts == nil {
			posts = []db.ListPublicPostsByUserIdRow{} // [] instead of null in the JSON
		}
		c.JSON(200, gin.H{
			"user":  publicUser{ID: user.ID, Username: user.Username, CreatedAt: user.CreatedAt},
			"posts": posts,
		})
	}
}

// PATCH, "/profile"
func UpdateProfileHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		//validate req
		var req struct {
			Username string `json:"username" binding:"max=255"`
			Email    string `json:"email" binding:"omitempty,email,max=255"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		//get user
		user, ok := currentUser(q, c)
		if !ok {
			return
		}

		//update user
		if req.Email != "" {
			user.Email = req.Email
		}
		if req.Username != "" {
			user.Username = req.Username
		}

		new_user, err := UserUpdateHelper(q, c, user)
		if db.IsDuplicate(err) {
			c.JSON(409, gin.H{"error": "username or email is already taken"})
			return
		}
		if err != nil {
			serverError(c, err)
			return
		}

		//return
		c.JSON(200, gin.H{"message": "successfully updated user", "user": newUserResponse(new_user)})
	}
}

// PATCH, "/profile/changepassword"
func ChangePasswordHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		//validate req
		var req struct {
			OldPassword string `json:"old_password"`
			NewPassword string `json:"new_password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if err := auth.ValidatePassword(req.NewPassword); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		//get user
		user, ok := currentUser(q, c)
		if !ok {
			return
		}
		//validate passwords
		if !auth.CheckPasswordHash(req.OldPassword, user.PasswordHash) {
			c.JSON(401, gin.H{"error": "invalid old_password, must match the set password"})
			return
		}
		//set new password
		hash, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			serverError(c, err)
			return
		}
		new_user, err := q.UpdatePasswordById(c, db.UpdatePasswordByIdParams{ID: user.ID, PasswordHash: hash})
		if err != nil {
			serverError(c, err)
			return
		}
		//all older tokens are invalid now, so this device needs a new one
		token, err := auth.GenerateJWT(new_user.ID.String(), new_user.TokenVersion, conf.SECRET_KEY)
		if err != nil {
			serverError(c, err)
			return
		}
		c.JSON(200, gin.H{"user": newUserResponse(new_user), "token": token, "message": "updated password successfully"})
	}
}
