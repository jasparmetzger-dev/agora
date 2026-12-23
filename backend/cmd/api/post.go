package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jasparmetzger-dev/agora/cmd/auth"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
)

// GET, "posts/:id", auth required
func GetPostMetaDataHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, ok := currentUserId(c)
		if !ok {
			return
		}
		post, ok := getPost(q, c)
		if !ok {
			return
		}
		likes, err := q.GetLikes(c, db.GetLikesParams{PostID: post.ID, UserID: userId})
		if err != nil {
			serverError(c, err)
			return
		}
		c.JSON(200, gin.H{"post": post, "likes": likes.Likes, "liked": likes.Liked})
	}
}

// GET, "posts/:id/video/url", auth required
func GetVideoURLHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		post, ok := getPost(q, c)
		if !ok {
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(200, gin.H{"url": auth.SignedVideoURL(post.ID, time.Now().Add(auth.VideoURLLifetime))})
	}
}

// GET, "posts/:id/video", auth or a signed URL required
func GetVideoHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		post, ok := getPost(q, c)
		if !ok {
			return
		}
		c.Header("Cache-Control", "private")
		c.File(post.Url.String)
	}
}

// PATCH, "posts/:id", auth required, only for the author
func PatchPostHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		//validate input
		var req struct {
			Title   string `json:"title"`
			Content string `json:"content"`
			// BE ABLE TO CHANGE VIDEO TOO??
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if titleTooLong(req.Title) {
			c.JSON(400, gin.H{"error": "title must be at most 255 characters"})
			return
		}

		//get post
		userId, ok := currentUserId(c)
		if !ok {
			return
		}
		post, ok := getPost(q, c)
		if !ok {
			return
		}

		//prepare post update
		if req.Content != "" {
			post.Content = req.Content
		}
		if req.Title != "" {
			post.Title = req.Title
		}
		params := db.UpdatePostByIdParams{}
		params.ID = post.ID
		params.UserID = userId
		params.Title = post.Title
		params.Content = post.Content

		//update
		new_post, err := q.UpdatePostById(c, params)
		if err != nil {
			postError(c, err)
			return
		}
		c.JSON(200, gin.H{"message": "update successful", "post": new_post})

	}
}

// DELETE, "posts/:id", auth required, only for the author
func DeletePostHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, ok := currentUserId(c)
		if !ok {
			return
		}
		id, ok := postId(c)
		if !ok {
			return
		}
		post, err := q.DeletePostById(c, db.DeletePostByIdParams{ID: id, UserID: userId})
		if err != nil {
			postError(c, err)
			return
		}
		removeVideo(post.Url.String)
		c.JSON(200, gin.H{"message": "successful deletion", "post": post})
	}
}
