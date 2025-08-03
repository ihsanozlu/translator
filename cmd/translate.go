package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"translator/gtranslate"
)

var targetLang string

// translateCmd represents the translate command
var translateCmd = &cobra.Command{
	Use:   "translate [text to translate]",
	Short: "Translate text between English and Turkish",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		text := strings.Join(args, " ")

		source := "en"
		if targetLang == "en" {
			source = "tr"
		} else if targetLang == "tr" {
			source = "en"
		} else {
			fmt.Println("Target must be 'en' or 'tr'")
			os.Exit(1)
		}

		result, err := gtranslate.Translate(text, source, targetLang, true)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}

		fmt.Println("Translated:", result)
	},
}

func init() {
	rootCmd.AddCommand(translateCmd)
	translateCmd.Flags().StringVarP(&targetLang, "to", "t", "tr", "Target language (en or tr)")
}

