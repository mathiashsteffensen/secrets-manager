package appconfig

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGet(t *testing.T) {
	err := LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	got, err := Get[string]("secret")
	assert.Nil(t, err)
	assert.Equal(t, "hello", got)

	got, err = Get[string]("super.deeply.nested")
	assert.Nil(t, err)
	assert.Equal(t, got, "value")

	_, err = Get[any]("this.is.not.a.real.key")
	assert.Error(t, err)
}

func TestGetOrDefault(t *testing.T) {
	err := LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	got := GetOrDefault("secret", "default")
	assert.Equal(t, "hello", got)

	got = GetOrDefault("super.deeply.nested", "default")
	assert.Equal(t, got, "value")

	got = GetOrDefault("this.is.not.a.real.key", "default")
	assert.Equal(t, got, "default")
}

func TestMustGet(t *testing.T) {
	err := LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	got := MustGet[string]("secret")
	assert.Equal(t, "hello", got)

	got = MustGet[string]("super.deeply.nested")
	assert.Equal(t, got, "value")

	defer func() {
		r := recover()

		assert.NotNil(t, r)
	}()
	_ = MustGet[any]("this.is.not.a.real.key")
}

func TestGetConfig(t *testing.T) {
	err := LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	expectedConfig := Config{
		"secret": "hello",
		"super": Config{
			"deeply": Config{
				"nested": "value",
			},
		},
	}

	actualConfig := GetConfig()

	assert.Equal(t, expectedConfig, actualConfig)
}

func TestExists(t *testing.T) {
	err := LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	got := Exists("secret")
	assert.Equal(t, true, got)

	got = Exists("this.is.not.a.real.key")
	assert.Equal(t, false, got)
}

func TestAllKeys(t *testing.T) {
	err := LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	for _, s := range AllKeys() {
		assert.Equal(t, true, Exists(s))
	}
}
