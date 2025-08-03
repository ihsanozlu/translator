package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"translator/gtranslate"
)

var detectCmd = &cobra.Command{
	Use:   "detect [text]",
	Short: "Detect the language of the given text",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		text := strings.Join(args, " ")

		lang, err := gtranslate.DetectLanguage(text)
		if err != nil {
			fmt.Println("Error detecting language:", err)
			os.Exit(1)
		}

		fmt.Println("Detected language code:", lang)
	},
}

func init() {
	rootCmd.AddCommand(detectCmd)
}

