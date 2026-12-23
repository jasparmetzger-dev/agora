package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jasparmetzger-dev/agora/conf"
	"github.com/stretchr/testify/assert"
)

// fakeUsers maps user IDs to token versions.
type fakeUsers map[string]int32

func (f fakeUsers) GetTokenVersion(_ context.Context, id pgtype.UUID) (int32, error) {
	if id.String() == "33333333-3333-3333-3333-333333333333" {
		return 0, errors.New("connection lost")
	}
	version, ok := f[id.String()]
	if !ok {
		return 0, pgx.ErrNoRows
	}
	return version, nil
}

func TestAuthMiddleware(t *testing.T) {
	type tc struct {
		Name       string
		Token      string
		ExpectCode int
	}

	const known = "11111111-1111-1111-1111-111111111111"
	const broken = "33333333-3333-3333-3333-333333333333"
	token := func(user string, version int32) string {
		signed, _ := GenerateJWT(user, version, conf.SECRET_KEY)
		return signed
	}

	noUser, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{}).SignedString([]byte(conf.SECRET_KEY))

	cases := []tc{
		{Name: "token without user", Token: noUser, ExpectCode: 401},
		{Name: "valid token", Token: token(known, 1), ExpectCode: 200},
		{Name: "token from before a password change", Token: token(known, 0), ExpectCode: 401},
		{Name: "deleted user", Token: token("22222222-2222-2222-2222-222222222222", 0), ExpectCode: 401},
		{Name: "user id is not a uuid", Token: token("user123", 1), ExpectCode: 401},
		{Name: "database failure", Token: token(broken, 0), ExpectCode: 500},
		{Name: "invalid token", Token: "badtoken", ExpectCode: 401},
		{Name: "missing token", Token: "", ExpectCode: 401},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)

			ctx.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			if c.Token != "" {
				ctx.Request.Header.Set("Authorization", "Bearer "+c.Token)
			}

			AuthMiddleware(fakeUsers{known: 1})(ctx)

			assert.Equal(t, c.ExpectCode, w.Code)
		})
	}
}
