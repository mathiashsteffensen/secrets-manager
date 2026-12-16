package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunEditCmd(t *testing.T) {
	t.Setenv("EDITOR", "true")

	originalSecretsFile := secretsFile
	t.Cleanup(func() { secretsFile = originalSecretsFile })

	dir := t.TempDir()
	encryptedSecrets, err := os.ReadFile(originalSecretsFile)
	require.NoError(t, err)

	secretsFile = filepath.Join(dir, "secrets.yml.enc")
	require.NoError(t, os.WriteFile(secretsFile, encryptedSecrets, 0o600))
	runEditCmd(&cobra.Command{}, nil)

	secretsFile = filepath.Join(dir, "new.yml.enc")
	runEditCmd(&cobra.Command{}, nil)
	assert.FileExists(t, secretsFile)
}

func TestOpenTempFileConnectsEditorToTerminal(t *testing.T) {
	dir := t.TempDir()

	editorDir := filepath.Join(dir, "my editor")
	err := os.Mkdir(editorDir, 0755)
	assert.Nil(t, err)

	// Stands in for a terminal editor: it writes what the user types into the file
	editor := filepath.Join(editorDir, "editor.sh")
	err = os.WriteFile(editor, []byte("#!/bin/sh\ncat > \"$1\"\n"), 0755)
	assert.Nil(t, err)

	typed := filepath.Join(dir, "typed")
	err = os.WriteFile(typed, []byte("key: value\n"), 0644)
	assert.Nil(t, err)

	stdin, err := os.Open(typed)
	assert.Nil(t, err)
	defer stdin.Close()

	originalStdin := os.Stdin
	os.Stdin = stdin
	defer func() { os.Stdin = originalStdin }()

	// EDITOR is parsed by the shell: quoted paths with spaces and padding both work
	t.Setenv("EDITOR", `  "`+editor+`"  `)

	// The file path must reach the editor as a single argument
	content := openTempFile(filepath.Join(dir, "secrets edit.yml"))

	assert.Equal(t, "key: value\n", string(content))
}

func TestReadKeyFile(t *testing.T) {
	key := readKeyFile()

	assert.Equal(t, 32, len(key))
}
