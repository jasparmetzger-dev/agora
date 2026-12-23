package api

import (
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
)

// MaxCommentLength is in characters.
const MaxCommentLength = 2000

// GET, "/posts/:id/comments", auth required
func GetCommentsHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		post, ok := getPost(q, c)
		if !ok {
			return
		}
		comments, err := q.ListCommentsByPostId(c, post.ID)
		if err != nil {
			serverError(c, err)
			return
		}
		if comments == nil {
			comments = []db.ListCommentsByPostIdRow{} // [] instead of null in the JSON
		}
		c.JSON(200, gin.H{"comments": comments})
	}
}

// POST, "/posts/:id/comments", auth required
func CreateCommentHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		//validate input
		var req struct {
			Content string `json:"content"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		content := strings.TrimSpace(req.Content)
		if content == "" || utf8.RuneCountInString(content) > MaxCommentLength {
			c.JSON(400, gin.H{"error": "content must have 1 to 2000 characters"})
			return
		}

		userId, ok := currentUserId(c)
		if !ok {
			return
		}
		post, ok := getPost(q, c)
		if !ok {
			return
		}

		comment, err := q.CreateComment(c, db.CreateCommentParams{PostID: post.ID, UserID: userId, Content: content})
		if err != nil {
			postReferenceError(c, err)
			return
		}
		c.JSON(200, gin.H{"message": "comment created successfully", "comment": comment})
	}
}

// DELETE, "/posts/:id/comments/:commentId", auth required, only for the author of the comment or the post
func DeleteCommentHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, ok := currentUserId(c)
		if !ok {
			return
		}
		post, ok := postId(c)
		if !ok {
			return
		}
		id, ok := pathId(c, "commentId", "comment")
		if !ok {
			return
		}
		deleted, err := q.DeleteComment(c, db.DeleteCommentParams{ID: id, PostID: post, UserID: userId})
		if err != nil {
			serverError(c, err)
			return
		}
		if deleted == 0 {
			c.JSON(404, gin.H{"error": "comment not found"})
			return
		}
		c.JSON(200, gin.H{"message": "successful deletion"})
	}
}
