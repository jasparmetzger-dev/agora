package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jasparmetzger-dev/agora/cmd/api"
	"github.com/jasparmetzger-dev/agora/cmd/database"
	"github.com/jasparmetzger-dev/agora/conf"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const password = "password123"

type app struct {
	t      *testing.T
	pool   *pgxpool.Pool
	router *gin.Engine
}

// newApp runs the real router against a private schema that is dropped afterwards,
// so tests neither see each other's data nor touch existing tables.
func newApp(t *testing.T) *app {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())

	admin, err := pgxpool.New(ctx, url)
	require.NoError(t, err)
	t.Cleanup(admin.Close)
	// Installed up front so the migrations don't put it inside the private schema.
	_, err = admin.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() { admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE") })

	cfg, err := pgxpool.ParseConfig(url)
	require.NoError(t, err)
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	files, err := filepath.Glob("cmd/database/migrations/*.up.sql")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	sort.Strings(files)
	conn, err := pool.Acquire(ctx)
	require.NoError(t, err)
	for _, f := range files {
		sql, err := os.ReadFile(f)
		require.NoError(t, err)
		_, err = conn.Conn().PgConn().Exec(ctx, string(sql)).ReadAll()
		require.NoError(t, err, f)
	}
	conn.Release()

	oldKey := conf.SECRET_KEY
	conf.SECRET_KEY = "test-secret"
	t.Cleanup(func() { conf.SECRET_KEY = oldKey })
	t.Chdir(t.TempDir()) // uploads/ is relative to the working directory

	gin.SetMode(gin.TestMode)
	return &app{t: t, pool: pool, router: newRouter(database.New(pool))}
}

func (a *app) send(req *http.Request, token string) *httptest.ResponseRecorder {
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)
	return w
}

func (a *app) do(method, path, token string, body any) *httptest.ResponseRecorder {
	a.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(a.t, json.NewEncoder(&buf).Encode(body))
	}
	return a.send(httptest.NewRequest(method, path, &buf), token)
}

func (a *app) register(name string) string {
	a.t.Helper()
	w := a.do("POST", "/register", "", gin.H{"username": name, "email": name + "@example.com", "password": password})
	require.Equal(a.t, 200, w.Code, w.Body.String())
	return decode[struct{ Token string }](a.t, w).Token
}

// mp4 is the smallest thing recognisable as an MP4: a file type box, then data.
func mp4(data string) string {
	return "\x00\x00\x00\x18ftypisom\x00\x00\x02\x00isommp42" + data
}

func (a *app) upload(token, title, filename, data string) *httptest.ResponseRecorder {
	a.t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	form.WriteField("title", title)
	form.WriteField("content", "about "+title)
	part, err := form.CreateFormFile("file", filename)
	require.NoError(a.t, err)
	part.Write([]byte(data))
	form.Close()
	req := httptest.NewRequest("POST", "/posts", &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return a.send(req, token)
}

type post struct {
	ID, Title, Content, Username string
}

func (a *app) createPost(token, title string) post {
	a.t.Helper()
	w := a.upload(token, title, "clip.mp4", mp4(title))
	require.Equal(a.t, 200, w.Code, w.Body.String())
	return decode[struct{ Post post }](a.t, w).Post
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &v), w.Body.String())
	return v
}

func uploads(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("uploads/*")
	require.NoError(t, err)
	return files
}

func TestRegisterAndLogin(t *testing.T) {
	a := newApp(t)
	a.register("ada")

	creds := func(user, pwd string) gin.H { return gin.H{"username": user, "password": pwd} }
	w := a.do("POST", "/login", "", creds("ada", password))
	require.Equal(t, 200, w.Code)
	token := decode[struct{ Token string }](t, w).Token
	assert.Equal(t, 200, a.do("GET", "/profile", token, nil).Code)

	assert.Equal(t, 401, a.do("POST", "/login", "", creds("ada", "wrongpassword")).Code)
	assert.Equal(t, 401, a.do("POST", "/login", "", creds("nobody", password)).Code)
}

func TestRegisterRejectsBadInput(t *testing.T) {
	a := newApp(t)
	for name, body := range map[string]gin.H{
		"bad email":      {"username": "ada", "email": "nope", "password": password},
		"short password": {"username": "ada", "email": "a@example.com", "password": "123"},
		"no username":    {"email": "a@example.com", "password": password},
	} {
		assert.Equal(t, 400, a.do("POST", "/register", "", body).Code, name)
	}
}

func TestRoutesRequireAuth(t *testing.T) {
	a := newApp(t)
	for _, r := range a.router.Routes() {
		switch r.Path {
		case "/health", "/ping", "/login", "/register":
			continue
		}
		path := strings.Replace(r.Path, ":id", "00000000-0000-0000-0000-000000000000", 1)
		assert.Equal(t, 401, a.do(r.Method, path, "", nil).Code, r.Method+" "+r.Path)
	}
}

func TestUpdateProfile(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	w := a.do("PATCH", "/profile", token, gin.H{"username": "lovelace"})
	require.Equal(t, 200, w.Code)

	user := decode[struct {
		User struct{ Username, Email string }
	}](t, a.do("GET", "/profile", token, nil)).User
	assert.Equal(t, "lovelace", user.Username)
	assert.Equal(t, "ada@example.com", user.Email, "omitted fields keep their value")
}

func TestChangePassword(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	change := func(old, new string) int {
		return a.do("PATCH", "/profile/changepassword", token, gin.H{"old_password": old, "new_password": new}).Code
	}
	assert.Equal(t, 401, change("wrongpassword", "newpassword123"))
	require.Equal(t, 200, change(password, "newpassword123"))

	assert.Equal(t, 401, a.do("POST", "/login", "", gin.H{"username": "ada", "password": password}).Code)
	assert.Equal(t, 200, a.do("POST", "/login", "", gin.H{"username": "ada", "password": "newpassword123"}).Code)
}

func TestPostLifecycle(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	p := a.createPost(token, "first")
	assert.Equal(t, "about first", p.Content)

	video := a.do("GET", "/posts/"+p.ID+"/video", token, nil)
	assert.Equal(t, 200, video.Code)
	assert.Equal(t, mp4("first"), video.Body.String())

	w := a.do("PATCH", "/posts/"+p.ID, token, gin.H{"title": "renamed"})
	require.Equal(t, 200, w.Code)
	got := decode[struct{ Post post }](t, a.do("GET", "/posts/"+p.ID, token, nil)).Post
	assert.Equal(t, "renamed", got.Title)
	assert.Equal(t, "about first", got.Content)

	require.Equal(t, 200, a.do("DELETE", "/posts/"+p.ID, token, nil).Code)
	assert.Empty(t, decode[struct{ Posts []post }](t, a.do("GET", "/posts", token, nil)).Posts)
}

func TestVideoSupportsRangeRequests(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	p := a.createPost(token, "clip")
	req := httptest.NewRequest("GET", "/posts/"+p.ID+"/video", nil)
	req.Header.Set("Range", "bytes=4-7")
	w := a.send(req, token)
	assert.Equal(t, 206, w.Code)
	assert.Equal(t, "ftyp", w.Body.String())
}

func TestCreatePostNeedsFile(t *testing.T) {
	a := newApp(t)
	assert.Equal(t, 400, a.do("POST", "/posts", a.register("ada"), gin.H{"title": "x"}).Code)
}

func TestOwnPostsExcludeOthers(t *testing.T) {
	a := newApp(t)
	ada, bob := a.register("ada"), a.register("bob")
	a.createPost(ada, "from ada")
	a.createPost(bob, "from bob")
	posts := decode[struct{ Posts []post }](t, a.do("GET", "/posts", ada, nil)).Posts
	require.Len(t, posts, 1)
	assert.Equal(t, "from ada", posts[0].Title)
}

func TestFeed(t *testing.T) {
	a := newApp(t)
	ada, bob := a.register("ada"), a.register("bob")

	w := a.do("GET", "/feed", ada, nil)
	require.Equal(t, 200, w.Code)
	assert.JSONEq(t, `{"posts":[]}`, w.Body.String(), "empty feed is a list, not null")

	a.createPost(ada, "older")
	a.createPost(bob, "newer")
	w = a.do("GET", "/feed", ada, nil)
	assert.NotContains(t, w.Body.String(), "uploads/", "server paths stay private")
	posts := decode[struct{ Posts []post }](t, w).Posts
	require.Len(t, posts, 2)
	assert.Equal(t, "newer", posts[0].Title)
	assert.Equal(t, "bob", posts[0].Username)
	assert.Equal(t, "older", posts[1].Title)

	for i := 0; i < api.FeedSize; i++ {
		a.createPost(ada, fmt.Sprint("filler ", i))
	}
	posts = decode[struct{ Posts []post }](t, a.do("GET", "/feed", ada, nil)).Posts
	assert.Len(t, posts, api.FeedSize)
}

func TestOnlyOwnerCanChangePost(t *testing.T) {
	a := newApp(t)
	ada, eve := a.register("ada"), a.register("eve")
	p := a.createPost(ada, "mine")
	assert.Contains(t, []int{403, 404}, a.do("PATCH", "/posts/"+p.ID, eve, gin.H{"title": "hacked"}).Code)
	assert.Contains(t, []int{403, 404}, a.do("DELETE", "/posts/"+p.ID, eve, nil).Code)
}

func TestPasswordHashIsNeverReturned(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	for name, w := range map[string]*httptest.ResponseRecorder{
		"get":    a.do("GET", "/profile", token, nil),
		"update": a.do("PATCH", "/profile", token, gin.H{"username": "ada2"}),
		"password": a.do("PATCH", "/profile/changepassword", token,
			gin.H{"old_password": password, "new_password": "newpassword123"}),
	} {
		assert.NotContains(t, w.Body.String(), "$2a$", name)
	}
}

func TestUploadRejectsNonVideo(t *testing.T) {
	a := newApp(t)
	w := a.upload(a.register("ada"), "page", "page.html", "<script>alert(1)</script>")
	assert.Contains(t, []int{400, 415}, w.Code)
	assert.Empty(t, uploads(t))
}

func TestVideoFileIsRemoved(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	p := a.createPost(token, "gone")
	require.Equal(t, 200, a.do("DELETE", "/posts/"+p.ID, token, nil).Code)
	assert.Empty(t, uploads(t), "after deleting the post")

	w := a.upload(token, "bad\x00title", "clip.mp4", mp4("x")) // Postgres rejects NUL in text
	assert.Equal(t, 500, w.Code)
	assert.Empty(t, uploads(t), "after a failed insert")
}

func TestPasswordLengthLimits(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	// bcrypt can't take more than 72 bytes; "é" is two.
	for _, bad := range []string{"", "x", strings.Repeat("x", 73), strings.Repeat("é", 40)} {
		w := a.do("PATCH", "/profile/changepassword", token, gin.H{"old_password": password, "new_password": bad})
		assert.Equal(t, 400, w.Code, "change to %q", bad)
		w = a.do("POST", "/register", "", gin.H{"username": "bob", "email": "bob@example.com", "password": bad})
		assert.Equal(t, 400, w.Code, "register with %q", bad)
	}
}

func TestErrorStatusCodes(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	missing := "/posts/00000000-0000-0000-0000-000000000000"
	assert.Equal(t, 404, a.do("GET", missing, token, nil).Code)
	assert.Equal(t, 404, a.do("PATCH", missing, token, gin.H{"title": "x"}).Code)
	assert.Equal(t, 404, a.do("DELETE", missing, token, nil).Code)
	assert.Equal(t, 400, a.do("DELETE", "/posts/not-a-uuid", token, nil).Code)
	assert.Equal(t, 404, a.do("GET", missing+"/video", token, nil).Code)
	assert.Equal(t, 400, a.do("GET", "/posts/not-a-uuid/video", token, nil).Code)

	a.register("bob")
	for name, w := range map[string]*httptest.ResponseRecorder{
		"register username": a.do("POST", "/register", "", gin.H{"username": "ada", "email": "new@example.com", "password": password}),
		"register email":    a.do("POST", "/register", "", gin.H{"username": "new", "email": "ada@example.com", "password": password}),
		"profile username":  a.do("PATCH", "/profile", token, gin.H{"username": "bob"}),
	} {
		assert.Equal(t, 409, w.Code, name)
		assert.NotContains(t, w.Body.String(), "SQLSTATE", name)
	}
}

func TestUploadLimits(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	old := api.MaxUploadBytes
	api.MaxUploadBytes = 5000
	t.Cleanup(func() { api.MaxUploadBytes = old })

	assert.Equal(t, 413, a.upload(token, "big", "clip.mp4", mp4(strings.Repeat("x", 6000))).Code)
	assert.Equal(t, 400, a.upload(token, "", "clip.mp4", mp4("x")).Code, "no title")
	assert.Equal(t, 400, a.upload(token, strings.Repeat("x", 256), "clip.mp4", mp4("x")).Code, "long title")
	assert.Empty(t, uploads(t))

	p := a.createPost(token, strings.Repeat("é", 255)) // the column counts characters, not bytes
	w := a.do("PATCH", "/posts/"+p.ID, token, gin.H{"title": strings.Repeat("x", 256)})
	assert.Equal(t, 400, w.Code, "long title on edit")
}

func TestUploadIgnoresClientExtension(t *testing.T) {
	a := newApp(t)
	require.Equal(t, 200, a.upload(a.register("ada"), "clip", "clip.html", mp4("x")).Code)
	files := uploads(t)
	require.Len(t, files, 1)
	assert.Equal(t, ".mp4", filepath.Ext(files[0]))
}

func TestNoPostWhenVideoCannotBeSaved(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	require.NoError(t, os.WriteFile("uploads", nil, 0o600)) // blocks creating the directory
	assert.Equal(t, 500, a.upload(token, "lost", "clip.mp4", mp4("x")).Code)
	assert.JSONEq(t, `{"posts":[]}`, a.do("GET", "/feed", token, nil).Body.String())
}

func TestLoginDoesNotRevealUsernames(t *testing.T) {
	a := newApp(t)
	a.register("ada")
	wrong := a.do("POST", "/login", "", gin.H{"username": "ada", "password": "wrongpassword"})
	unknown := a.do("POST", "/login", "", gin.H{"username": "nobody", "password": "wrongpassword"})
	assert.Equal(t, wrong.Body.String(), unknown.Body.String())
}

func TestDeletedUserIsSignedOut(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	_, err := a.pool.Exec(context.Background(), "DELETE FROM users")
	require.NoError(t, err)
	assert.Equal(t, 401, a.do("GET", "/profile", token, nil).Code)
}

func TestOwnPostsAreAListWhenEmpty(t *testing.T) {
	a := newApp(t)
	var body struct{ Posts json.RawMessage }
	require.NoError(t, json.Unmarshal(a.do("GET", "/posts", a.register("ada"), nil).Body.Bytes(), &body))
	assert.Equal(t, "[]", string(body.Posts))
}

func TestUnreachableDatabaseIsAnError(t *testing.T) {
	pool, err := database.NewPool("postgresql://nobody@127.0.0.1:1/none?connect_timeout=1")
	if err == nil {
		pool.Close()
	}
	assert.Error(t, err)
}

func TestChangingPasswordSignsOutOtherDevices(t *testing.T) {
	a := newApp(t)
	phone, bob := a.register("ada"), a.register("bob")
	w := a.do("POST", "/login", "", gin.H{"username": "ada", "password": password})
	laptop := decode[struct{ Token string }](t, w).Token

	assert.Equal(t, 401, a.do("PATCH", "/profile/changepassword", laptop,
		gin.H{"old_password": "wrongpassword", "new_password": "newpassword123"}).Code)
	assert.Equal(t, 200, a.do("GET", "/feed", phone, nil).Code, "a failed change signs nobody out")
	assert.Equal(t, 200, a.do("PATCH", "/profile", laptop, gin.H{"username": "ada2"}).Code)
	assert.Equal(t, 200, a.do("GET", "/feed", phone, nil).Code, "nor does editing the profile")

	w = a.do("PATCH", "/profile/changepassword", laptop, gin.H{"old_password": password, "new_password": "newpassword123"})
	require.Equal(t, 200, w.Code)
	fresh := decode[struct{ Token string }](t, w).Token

	assert.Equal(t, 401, a.do("GET", "/feed", phone, nil).Code, "other device")
	assert.Equal(t, 401, a.do("GET", "/feed", laptop, nil).Code, "old token of this device")
	assert.Equal(t, 200, a.do("GET", "/feed", fresh, nil).Code, "new token of this device")
	assert.Equal(t, 200, a.do("GET", "/feed", bob, nil).Code, "other user")
}

func TestTokensOfDeletedUsersAreRejectedEverywhere(t *testing.T) {
	a := newApp(t)
	token := a.register("ada")
	_, err := a.pool.Exec(context.Background(), "DELETE FROM users")
	require.NoError(t, err)
	assert.Equal(t, 401, a.do("GET", "/feed", token, nil).Code)
}
