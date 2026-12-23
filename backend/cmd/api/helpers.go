package api

import (
	"errors"
	"log"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
)

func MakeId() pgtype.UUID {
	return pgtype.UUID{Bytes: uuid.New(), Valid: true}
}

// serverError logs the cause and keeps it from the client.
func serverError(c *gin.Context, err error) {
	log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
	c.JSON(500, gin.H{"error": "internal server error"})
}

//USER HELPERS

// userResponse is what clients may see of a user. db.User contains the password hash.
type userResponse struct {
	ID        pgtype.UUID
	Username  string
	Email     string
	CreatedAt pgtype.Timestamptz
	UpdatedAt pgtype.Timestamptz
}

func newUserResponse(u db.User) userResponse {
	return userResponse{ID: u.ID, Username: u.Username, Email: u.Email, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt}
}

// currentUserId answers the request itself if it returns false.
func currentUserId(c *gin.Context) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(c.GetString("UserId")); err != nil {
		c.JSON(401, gin.H{"error": "invalid token claims"})
		return id, false
	}
	return id, true
}

// currentUser answers the request itself if it returns false.
func currentUser(q *db.Queries, c *gin.Context) (db.User, bool) {
	id, ok := currentUserId(c)
	if !ok {
		return db.User{}, false
	}
	user, err := q.GetUserById(c, id)
	if errors.Is(err, pgx.ErrNoRows) {
		accountGone(c)
		return user, false
	}
	if err != nil {
		serverError(c, err)
		return user, false
	}
	return user, true
}

// accountGone is for valid tokens whose user has been deleted.
func accountGone(c *gin.Context) {
	c.JSON(401, gin.H{"error": "this account no longer exists"})
}

func UserUpdateHelper(q *db.Queries, c *gin.Context, u db.User) (db.User, error) {
	params := db.UpdateUserByIdParams{}
	params.ID = u.ID
	params.Username = u.Username
	params.Email = u.Email
	return q.UpdateUserById(c, params)
}

// POST HELPERS

// postId answers the request itself if it returns false.
func postId(c *gin.Context) (pgtype.UUID, bool) {
	return pathId(c, "id", "post")
}

// pathId reads the UUID in a path parameter. It answers the request itself if it returns false.
func pathId(c *gin.Context, param, kind string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(c.Param(param)); err != nil {
		c.JSON(400, gin.H{"error": "invalid " + kind + " id"})
		return id, false
	}
	return id, true
}

// postError answers a failed post query. A post of someone else counts as not found.
func postError(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(404, gin.H{"error": "post not found"})
		return
	}
	serverError(c, err)
}

// postReferenceError answers a failed insert that refers to a post, which may have just been deleted.
func postReferenceError(c *gin.Context, err error) {
	if db.IsMissingReference(err) {
		c.JSON(404, gin.H{"error": "post not found"})
		return
	}
	serverError(c, err)
}

func getPost(q *db.Queries, c *gin.Context) (db.Post, bool) {
	id, ok := postId(c)
	if !ok {
		return db.Post{}, false
	}
	post, err := q.GetPostById(c, id)
	if err != nil {
		postError(c, err)
		return post, false
	}
	return post, true
}

func titleTooLong(title string) bool {
	return utf8.RuneCountInString(title) > 255 // posts.title is VARCHAR(255)
}
