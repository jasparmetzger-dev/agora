package main

import (
	"github.com/gin-gonic/gin"
	"github.com/jasparmetzger-dev/agora/cmd/api"
	"github.com/jasparmetzger-dev/agora/cmd/auth"
	"github.com/jasparmetzger-dev/agora/cmd/database"
)

// newRouter is separate from main so tests can drive the real routes.
func newRouter(q *database.Queries) *gin.Engine {
	var r *gin.Engine = gin.Default()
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

	//user routing
	var authorized *gin.RouterGroup = r.Group("/")
	authorized.Use(auth.AuthMiddleware(q))
	{
		authorized.GET("/profile", api.GetProfileHandler(q))
		authorized.PATCH("/profile", api.UpdateProfileHandler(q))
		authorized.PATCH("/profile/changepassword", api.ChangePasswordHandler(q))

		authorized.POST("/posts", api.CreatePostHandler(q))
		authorized.GET("/posts", api.GetAllPostsHandler(q))

		authorized.GET("/posts/:id", api.GetPostMetaDataHandler(q))
		authorized.PATCH("/posts/:id", api.PatchPostHandler(q))
		authorized.DELETE("/posts/:id", api.DeletePostHandler(q))

		authorized.GET("/posts/:id/video", api.GetVideoHandler(q))
		authorized.GET("/feed", api.ShowFeedHandler(q))

	}

	return r
}
