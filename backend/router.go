package main

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jasparmetzger-dev/agora/cmd/api"
	"github.com/jasparmetzger-dev/agora/cmd/auth"
	"github.com/jasparmetzger-dev/agora/cmd/database"
)

// newRouter is separate from main so tests can drive the real routes.
func newRouter(pool *pgxpool.Pool) *gin.Engine {
	q := database.New(pool)
	var r *gin.Engine = gin.New()
	// Query strings stay out of the log: a signed video URL works for anyone who has it.
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}), gin.Recovery())
	r.SetTrustedProxies(nil)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	//auth
	r.POST("/register", auth.RegisterHandler(q))
	r.POST("/login", auth.LoginHandler(q))

	//takes a signed URL or the Authorization header
	r.GET("/posts/:id/video", auth.VideoMiddleware(q), api.GetVideoHandler(q))

	//user routing
	var authorized *gin.RouterGroup = r.Group("/")
	authorized.Use(auth.AuthMiddleware(q))
	{
		authorized.GET("/profile", api.GetProfileHandler(q))
		authorized.GET("/profile/:id", api.GetUserProfileHandler(q))
		authorized.PATCH("/profile", api.UpdateProfileHandler(q))
		authorized.DELETE("/profile", api.DeleteAccountHandler(pool))
		authorized.PATCH("/profile/changepassword", api.ChangePasswordHandler(q))

		authorized.POST("/posts", api.CreatePostHandler(q))
		authorized.GET("/posts", api.GetAllPostsHandler(q))

		authorized.GET("/posts/:id", api.GetPostMetaDataHandler(q))
		authorized.PATCH("/posts/:id", api.PatchPostHandler(q))
		authorized.DELETE("/posts/:id", api.DeletePostHandler(q))

		authorized.GET("/posts/:id/video/url", api.GetVideoURLHandler(q))

		authorized.PUT("/posts/:id/like", api.LikePostHandler(q))
		authorized.DELETE("/posts/:id/like", api.UnlikePostHandler(q))

		authorized.GET("/posts/:id/comments", api.GetCommentsHandler(q))
		authorized.POST("/posts/:id/comments", api.CreateCommentHandler(q))
		authorized.DELETE("/posts/:id/comments/:commentId", api.DeleteCommentHandler(q))

		authorized.GET("/feed", api.ShowFeedHandler(q))

	}

	return r
}
