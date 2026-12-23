package api

import (
	"github.com/gin-gonic/gin"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
)

// PUT, "/posts/:id/like", auth required
func LikePostHandler(q *db.Queries) gin.HandlerFunc {
	return setLike(q, true)
}

// DELETE, "/posts/:id/like", auth required
func UnlikePostHandler(q *db.Queries) gin.HandlerFunc {
	return setLike(q, false)
}

// setLike can be repeated safely: it sets a state instead of toggling it.
func setLike(q *db.Queries, liked bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, ok := currentUserId(c)
		if !ok {
			return
		}
		post, ok := getPost(q, c)
		if !ok {
			return
		}

		var err error
		if liked {
			err = q.LikePost(c, db.LikePostParams{PostID: post.ID, UserID: userId})
		} else {
			err = q.UnlikePost(c, db.UnlikePostParams{PostID: post.ID, UserID: userId})
		}
		if err != nil {
			postReferenceError(c, err)
			return
		}

		likes, err := q.GetLikes(c, db.GetLikesParams{PostID: post.ID, UserID: userId})
		if err != nil {
			serverError(c, err)
			return
		}
		c.JSON(200, gin.H{"likes": likes.Likes, "liked": likes.Liked})
	}
}
