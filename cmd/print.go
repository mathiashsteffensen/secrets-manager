package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/mathiashsteffensen/secrets-manager/v2/appconfig"
	"github.com/spf13/cobra"
)

var (
	// printCmd represents the loadEnv command
	printCmd = &cobra.Command{
		Use:  "print",
		Long: printDescription,
		Run:  runPrintCmd,
	}

	envFiles []string
)

func init() {
	rootCmd.AddCommand(printCmd)
	printCmd.Flags().StringSliceVarP(&envFiles, "env-files", "f", []string{}, "Unencrypted environment yml files to load")
}

func runPrintCmd(_ *cobra.Command, _ []string) {
	err := appconfig.LoadEncrypted(secretsFile, keyFile)
	cobra.CheckErr(err)

	for _, file := range envFiles {
		err = appconfig.Load(file)
		cobra.CheckErr(err)
	}

	jsonBytes, err := json.MarshalIndent(appconfig.GetConfig(), "", "    ")
	cobra.CheckErr(err)

	fmt.Println(string(jsonBytes))
}
