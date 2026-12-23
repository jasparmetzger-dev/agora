package api

import (
	"errors"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/jasparmetzger-dev/agora/cmd/database"
)

// MaxUploadBytes limits the whole upload request. Keep client_max_body_size in
// frontend/nginx.conf the same.
var MaxUploadBytes int64 = 200 << 20

// POST, "/posts", requires auth
//requires data in form of an .mp4, title and content

func CreatePostHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {

		//get ids
		userId, ok := currentUserId(c)
		if !ok {
			return
		}
		id := MakeId()

		//validate input
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes)
		file, err := c.FormFile("file")
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.JSON(413, gin.H{"error": "the upload is too large"})
			return
		}
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		title := c.PostForm("title")
		if title == "" || titleTooLong(title) {
			c.JSON(400, gin.H{"error": "title must have 1 to 255 characters"})
			return
		}
		mp4, err := isMP4(file)
		if err != nil {
			serverError(c, err)
			return
		}
		if !mp4 {
			c.JSON(415, gin.H{"error": "the file must be an MP4 video"})
			return
		}

		//save video
		url, err := saveVideo(c, file, id.String())
		if err != nil {
			serverError(c, err)
			return
		}

		//create post
		params := db.CreatePostParams{}
		params.ID = id
		params.Url = url
		params.Title = title
		params.Content = c.PostForm("content")
		params.UserID = userId

		created_post, err := q.CreatePost(c, params)
		if err != nil {
			removeVideo(url.String)
			if db.IsMissingReference(err) {
				accountGone(c)
				return
			}
			serverError(c, err)
			return
		}

		c.JSON(200, gin.H{"message": "post created successfully", "post": created_post})
	}
}

// GET, "/posts", requires auth
func GetAllPostsHandler(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, ok := currentUserId(c)
		if !ok {
			return
		}

		posts, err := q.GetPostsByUserId(c, userId)
		if err != nil {
			serverError(c, err)
			return
		}
		if posts == nil {
			posts = []db.Post{} // [] instead of null in the JSON
		}
		c.JSON(200, gin.H{"message": "fetching posts successful", "posts": posts})
	}
}

// isMP4 looks at the content, since the client chooses the file name.
func isMP4(file *multipart.FileHeader) (bool, error) {
	f, err := file.Open()
	if err != nil {
		return false, err
	}
	defer f.Close()
	kind, err := mimetype.DetectReader(f)
	if err != nil {
		return false, err
	}
	return kind.Is("video/mp4"), nil
}

// the saving logic
func saveVideo(c *gin.Context, file *multipart.FileHeader, id string) (pgtype.Text, error) { //returns url

	if err := os.MkdirAll("uploads", 0o750); err != nil {
		return pgtype.Text{}, err
	}
	path := filepath.Join("uploads", id+".mp4")
	if err := c.SaveUploadedFile(file, path); err != nil {
		removeVideo(path) // it may be half written
		return pgtype.Text{}, err
	}

	return pgtype.Text{String: path, Valid: true}, nil
}

// removeVideo only logs failures: a leftover file must not fail the request.
func removeVideo(path string) {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("could not remove video: %v", err)
	}
}
