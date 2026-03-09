package cmd

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/url"
	"os"

	"github.com/atotto/clipboard"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	length          int
	charset         string
	urlEncode       bool
	copyToClipboard bool
)

const (
	defaultCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var (
	cyan    = color.New(color.FgCyan).SprintFunc()
	green   = color.New(color.FgGreen).SprintFunc()
	magenta = color.New(color.FgMagenta).SprintFunc()
	yellow  = color.New(color.FgYellow).SprintFunc()
	bold    = color.New(color.Bold).SprintFunc()
)

var rootCmd = &cobra.Command{
	Use:   "seckey-gen",
	Short: "A CLI utility to generate secure secret keys",
	Run: func(cmd *cobra.Command, args []string) {
		chars := defaultCharset
		if charset != "" {
			chars = charset
		}

		key, err := generateRandomString(length, chars)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s %v\n", color.RedString("Error:"), err)
			os.Exit(1)
		}

		displayKey := key
		if urlEncode {
			encodedKey := url.QueryEscape(key)
			fmt.Printf("%s %s %s\n", magenta("📜"), yellow("Original:"), bold(key))
			displayKey = encodedKey
		}

		if copyToClipboard {
			if err := clipboard.WriteAll(displayKey); err != nil {
				fmt.Fprintf(os.Stderr, "%s Failed to copy to clipboard: %v\n", yellow("!"), err)
			} else {
				fmt.Printf("%s Key copied to clipboard!\n", green("✔"))
			}
		}

		label := magenta("🔑")
		if urlEncode {
			label = magenta("🔗") + " " + yellow("Encoded:")
		}
		fmt.Printf("%s %s\n", label, bold(cyan(displayKey)))
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().IntVarP(&length, "length", "l", 32, "Length of the generated key")
	rootCmd.Flags().StringVarP(&charset, "charset", "c", "", "Custom character set to use for generation")
	rootCmd.Flags().BoolVarP(&urlEncode, "url-encode", "u", false, "URL encode the generated key")
	rootCmd.Flags().BoolVarP(&copyToClipboard, "copy", "C", false, "Copy the generated key to clipboard")
}

func generateRandomString(length int, charset string) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length must be greater than 0")
	}
	if len(charset) == 0 {
		return "", fmt.Errorf("charset cannot be empty")
	}

	b := make([]byte, length)
	max := big.NewInt(int64(len(charset)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = charset[n.Int64()]
	}
	return string(b), nil
}
