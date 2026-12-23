package api

import (
	"github.com/gin-gonic/gin"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
)

// FeedSize caps the feed. It has no paging on purpose: the feed is meant to end.
const FeedSize = 30

// GET, "/feed", auth required
func ShowFeedHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		posts, err := q.ListFeed(c, FeedSize)
		if err != nil {
			c.JSON(500, gin.H{"error": "could not load feed"})
			return
		}
		if posts == nil {
			posts = []db.ListFeedRow{} // [] instead of null in the JSON
		}
		c.JSON(200, gin.H{"posts": posts})
	}
}
