package cmd

import (
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mathiashsteffensen/secrets-manager/v2/internal/crypto"
	"github.com/mathiashsteffensen/secrets-manager/v2/internal/files"

	"github.com/spf13/cobra"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit your application secrets file",
	Long:  editDescription,
	Run:   runEditCmd,
}

func init() {
	rootCmd.AddCommand(editCmd)
}

func runEditCmd(cmd *cobra.Command, args []string) {
	key := readKeyFile()

	secrets := make([]byte, 0)

	encryptedSecrets, err := files.Load(secretsFile)
	if !errors.Is(err, os.ErrNotExist) {
		cobra.CheckErr(err)

		secrets, err = files.Decrypt(encryptedSecrets, key)
		cobra.CheckErr(err)
	}

	dir, err := os.MkdirTemp(os.TempDir(), "secrets-manager-")
	cobra.CheckErr(err)

	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			logger.Printf("WARN - failed to remove temporary directory: %s\n", dir)
		}
	}()
	tmpFile := createTempFile(secrets, dir)

	plainTextContent := openTempFile(tmpFile)

	encryptedContent, err := crypto.Encrypt(plainTextContent, key)
	cobra.CheckErr(err)

	location := saveEncryptedSecretsFile([]byte(base64.StdEncoding.EncodeToString(encryptedContent)))

	logger.Printf("Saved encrypted secrets to %s\n", location)
}

func readKeyFile() []byte {
	absKeyFile, err := filepath.Abs(keyFile)
	cobra.CheckErr(err)

	key, err := os.ReadFile(absKeyFile)
	if err != nil {
		if strings.Contains(err.Error(), "no such file or directory") {
			logger.Printf("\nNo key file exists in the specified location %s\n\n", absKeyFile)
			logger.Println("To create new key file run: secrets-manager g:key")
			cobra.CheckErr(err)
		} else {
			cobra.CheckErr(err)
		}

		return nil
	}

	return key
}

func saveEncryptedSecretsFile(content []byte) (location string) {
	location, err := filepath.Abs(secretsFile)
	cobra.CheckErr(err)

	err = os.WriteFile(location, content, 0o777)
	cobra.CheckErr(err)

	return
}

func createTempFile(content []byte, dir string) string {
	tmp := filepath.Join(dir, "secrets.edit.yml")

	if err := os.WriteFile(tmp, content, 0o666); err != nil {
		logger.Fatal(err)
	}

	return tmp
}

func openTempFile(location string) []byte {
	editor := env("EDITOR", "subl -w")

	// Like git, let the shell parse EDITOR so it may hold arguments and quoted paths.
	// The file is passed as a positional argument, so its path is never re-parsed.
	cmd := exec.Command("sh", "-c", editor+` "$@"`, editor, location)

	// Terminal editors such as vim or nano need the user's terminal,
	// without it they read from and write to /dev/null.
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	cobra.CheckErr(err)

	content, err := os.ReadFile(location)
	cobra.CheckErr(err)

	return content
}
