package appconfig

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadEncrypted(t *testing.T) {
	err := LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	devConfig := config["development"].(map[string]interface{})
	assert.Equal(t, "hello", devConfig["secret"])

	err = os.Setenv("GO_ENV", "production")
	assert.Nil(t, err)

	err = LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.ErrorIs(t, err, ErrNoGoMasterKey)

	err = os.Setenv("GO_MASTER_KEY", "mvemS1oqdY3fUWNE/DVpkWlyKhWyMw+H")
	assert.Nil(t, err)

	config = Config{}

	err = LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	devConfig = config["development"].(map[string]interface{})
	assert.Equal(t, "hello", devConfig["secret"])

	err = os.Setenv("GO_ENV", "development")
	assert.Nil(t, err)
}

func TestLoad(t *testing.T) {
	err := LoadEncrypted("../config/secrets.yml.enc", "../config/master.key")
	assert.Nil(t, err)

	devConfig := config["development"].(map[string]interface{})
	assert.Equal(t, "hello", devConfig["secret"])

	err = Load("../config/env.yml")
	assert.Nil(t, err)

	devConfig = config["development"].(map[string]interface{})
	assert.Equal(t, "value", devConfig["key"])
	assert.Equal(t, "hello", devConfig["secret"])
}
