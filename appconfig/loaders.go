// Package appconfig is the Go API for the secrets-manger tool.
// It provides loaders and getters to help you access your secrets and configuration in your Go app.
package appconfig

import (
	"embed"
	"errors"

	"github.com/ghodss/yaml"
	"github.com/ieee0824/go-deepmerge"
	"github.com/mathiashsteffensen/secrets-manager/v2/internal/files"
)

type Config = map[string]any

var (
	config           = Config{}
	ENV              = env("GO_ENV", "development")
	ErrNoGoMasterKey = errors.New("GO_ENV is set to production but no GO_MASTER_KEY is set, not loading encrypted secrets file")

	fs *embed.FS
)

func SetFS(newFs *embed.FS) {
	fs = newFs
}

func loadFile(path string) ([]byte, error) {
	if fs == nil {
		return files.Load(path)
	} else {
		return files.LoadFS(fs, path)
	}
}

func LoadEncrypted(secretsLocation string, keyLocation string) (err error) {
	key, err := getKey(keyLocation)
	if err != nil {
		return
	}

	secrets, err := loadFile(secretsLocation)
	if err != nil {
		return
	}

	decrypted, err := files.Decrypt(secrets, key)
	if err != nil {
		return
	}

	err = mergeConfig(decrypted)

	return
}

func Load(files ...string) error {
	for _, file := range files {
		yamlBytes, err := loadFile(file)
		if err != nil {
			return err
		}

		err = mergeConfig(yamlBytes)
		if err != nil {
			return err
		}
	}
	return nil
}

func getKey(keyLocation string) ([]byte, error) {
	var key []byte

	keyString := env("GO_MASTER_KEY", "")

	if keyString == "" {
		if env("GO_ENV", "development") == "production" {
			return key, ErrNoGoMasterKey
		}
		return loadFile(keyLocation)
	} else {
		return []byte(keyString), nil
	}
}

func mergeConfig(bytes []byte) (err error) {
	newConfig := Config{}

	err = yaml.Unmarshal(bytes, &newConfig)
	if err != nil {
		return
	}

	configInterface, err := deepmerge.Merge(config, newConfig)

	config = configInterface.(map[string]interface{})

	return
}
