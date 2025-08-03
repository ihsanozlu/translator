package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"translator/gtranslate"
)

var languagesCmd = &cobra.Command{
	Use:   "languages",
	Short: "List supported languages",
	Run: func(cmd *cobra.Command, args []string) {
		langs := gtranslate.SupportedLanguages()
		fmt.Println("Supported languages (code: name):")
		for code, name := range langs {
			fmt.Printf("  %s: %s\n", code, name)
		}
	},
}

func init() {
	rootCmd.AddCommand(languagesCmd)
}

