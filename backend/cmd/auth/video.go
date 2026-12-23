package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jasparmetzger-dev/agora/conf"
)

// VideoURLLifetime has to outlast a viewing: seeking sends new requests with the same URL.
const VideoURLLifetime = 2 * time.Hour

// SignedVideoURL lets whoever holds it fetch this one video until it expires.
// It is for <video src>, which can't send an Authorization header.
func SignedVideoURL(postId pgtype.UUID, expires time.Time) string {
	unix := expires.Unix()
	return fmt.Sprintf("/posts/%s/video?expires=%d&signature=%s",
		postId, unix, hex.EncodeToString(videoSignature(postId, unix)))
}

// videoSignature uses the same secret as the JWTs. The prefix keeps the two apart:
// what a JWT signs never contains a colon.
func videoSignature(postId pgtype.UUID, expires int64) []byte {
	mac := hmac.New(sha256.New, []byte(conf.SECRET_KEY))
	fmt.Fprintf(mac, "agora:video:v1:%s:%d", postId, expires)
	return mac.Sum(nil)
}

// VideoMiddleware accepts a signed URL, or else the usual Authorization header.
func VideoMiddleware(users TokenVersions) gin.HandlerFunc {
	withHeader := AuthMiddleware(users)
	return func(c *gin.Context) {
		if c.Query("signature") == "" {
			withHeader(c)
			return
		}
		if !validVideoURL(c.Param("id"), c.Query("expires"), c.Query("signature")) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired video link"})
			return
		}
		c.Next()
	}
}

func validVideoURL(id, expires, signature string) bool {
	var postId pgtype.UUID
	if err := postId.Scan(id); err != nil {
		return false
	}
	unix, err := strconv.ParseInt(expires, 10, 64)
	if err != nil {
		return false
	}
	given, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	return hmac.Equal(given, videoSignature(postId, unix)) && time.Now().Unix() < unix
}
