// Package files has disk i/o helpers
package files

import (
	"embed"
	"encoding/base64"
	"os"
	"path/filepath"

	"github.com/mathiashsteffensen/secrets-manager/v2/internal/crypto"
)

func Decrypt(secrets []byte, key []byte) (decrypted []byte, err error) {
	decoded, err := base64.StdEncoding.DecodeString(string(secrets))
	if err != nil {
		return
	}

	decrypted, err = crypto.Decrypt(decoded, key)

	return
}

func Load(relativePath string) (contents []byte, err error) {
	absolutePath, err := filepath.Abs(relativePath)
	if err != nil {
		return
	}

	contents, err = os.ReadFile(absolutePath)
	return
}

func LoadFS(fs *embed.FS, path string) (contents []byte, err error) {
	return fs.ReadFile(path)
}
