package conf

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateSecret(t *testing.T) {
	old := SECRET_KEY
	t.Cleanup(func() { SECRET_KEY = old })

	for _, weak := range []string{"", "short", strings.Repeat("x", 31)} {
		SECRET_KEY = weak
		assert.Error(t, Validate(), "%d characters", len(weak))
	}
	SECRET_KEY = strings.Repeat("x", 32)
	assert.NoError(t, Validate())
}
