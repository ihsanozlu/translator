package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"translator/gtranslate"
)

var interactiveTarget string

var interactiveCmd = &cobra.Command{
	Use:   "interactive",
	Short: "Interactive translation mode",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Interactive translator started. Type 'exit' to quit.")
		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("Enter text to translate: ")
			if !scanner.Scan() {
				break
			}
			text := scanner.Text()
			if strings.ToLower(text) == "exit" {
				fmt.Println("Goodbye!")
				break
			}

			source := "auto"
			target := interactiveTarget
			if target != "en" && target != "tr" {
				fmt.Println("Target language must be 'en' or 'tr'.")
				continue
			}

			result, err := gtranslate.Translate(text, source, target, false)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("Translated:", result)
		}
	},
}

func init() {
	rootCmd.AddCommand(interactiveCmd)
	interactiveCmd.Flags().StringVarP(&interactiveTarget, "to", "t", "tr", "Target language (en or tr)")
}

