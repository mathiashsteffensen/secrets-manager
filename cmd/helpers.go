package cmd

import (
	"os"
	"strings"
)

// env returns the variable's value, or defaultValue when it is unset or blank
func env(variable string, defaultValue string) (value string) {
	value = strings.TrimSpace(os.Getenv(variable))

	if value == "" {
		return defaultValue
	} else {
		return value
	}
}
