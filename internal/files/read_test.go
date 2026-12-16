package files

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadEncryptedSecretsFile(t *testing.T) {
	key, err := os.ReadFile("../../config/master.key")
	assert.Nil(t, err)

	secrets, err := Load("../../config/secrets.yml.enc")
	assert.Nil(t, err)

	contents, err := Decrypt(secrets, key)
	assert.Nil(t, err)

	expectedContents := []byte("production:\n  key: other-value\n  super:\n    deeply:\n      nested: value\ndevelopment:\n  secret: hello\n  super:\n    deeply:\n      nested: value")

	assert.Equal(t, expectedContents, contents)
}

func TestLoadFile(t *testing.T) {
	contents, err := Load("../../config/env.yml")
	assert.Nil(t, err)

	expectedContents := `production:
  key: other-value
  secret: hello
development:
  key: value`

	assert.Equal(t, string(contents), expectedContents)
}
