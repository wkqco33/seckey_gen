package cmd

import (
	"crypto/rand"
	"fmt"
	"net/url"
	"os"

	"github.com/atotto/clipboard"
	"github.com/fatih/color"
	"github.com/wkqco33/wcli"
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

var rootCmd = &wcli.Command{
	Use:   "seckey-gen",
	Short: "A CLI utility to generate secure secret keys",
	Run: func(ctx *wcli.Context) error {
		chars := defaultCharset
		if charset != "" {
			chars = charset
		}

		key, err := generateRandomString(length, chars)
		if err != nil {
			return fmt.Errorf("failed to generate key: %w", err)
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
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}

func init() {
	flags := rootCmd.Flags()
	flags.IntVar(&length, "length", "l", 32, "Length of the generated key")
	flags.StringVar(&charset, "charset", "c", "", "Custom character set to use for generation")
	flags.BoolVar(&urlEncode, "url-encode", "u", false, "URL encode the generated key")
	flags.BoolVar(&copyToClipboard, "copy", "C", false, "Copy the generated key to clipboard")
}

func generateRandomString(length int, charset string) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length must be greater than 0")
	}
	if len(charset) == 0 {
		return "", fmt.Errorf("charset cannot be empty")
	}

	cs := []byte(charset)
	csLen := len(cs)
	// rejection sampling으로 편향 없이 균등 분포를 유지한다.
	// 2^8을 charset 크기로 나눈 최대 배수만큼만 유효한 값으로 사용한다.
	limit := 256 - (256 % csLen)

	b := make([]byte, length)
	buf := make([]byte, length)
	for i := 0; i < length; {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, v := range buf {
			if int(v) >= limit {
				continue
			}
			b[i] = cs[v%byte(csLen)]
			i++
			if i == length {
				break
			}
		}
	}
	return string(b), nil
}
