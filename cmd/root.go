package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

const (
	ColorRed   = "\033[31;1m"
	ColorBlue  = "\033[34;1m"
	ColorWhite = "\033[37;1m"
	ColorReset = "\033[0m"
)

func ReadFile(fileName string) []byte {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}
	return data
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cprint <file>",
	Short: "Print the contents of a file",

	Args: cobra.ArbitraryArgs, // custom validation

	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			fmt.Println(ColorRed + "Error: No file provided." + ColorReset)
			fmt.Println()
			fmt.Println(ColorBlue + "Usage:" + ColorReset)
			fmt.Println("  cprint <file>")
			return nil
		}

		file := args[0]
		data := ReadFile(file)
		fmt.Println(string(data))
		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.SetHelpTemplate(helpTemplate)
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.cprint.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	// rootCmd.Flags().BoolP("toggle", "t", false, "unused")
}

const helpTemplate = `
` + ColorWhite + `cprint` + ColorReset + ` - Print the contents of a file

` + ColorBlue + `Usage:` + ColorReset + `
  cprint <file>

` + ColorBlue + `Description:` + ColorReset + `
  Reads and prints the contents of a file to stdout.
  Works with absolute and relative paths.

` + ColorBlue + `Examples:` + ColorReset + `
  cprint README.md
  cprint /etc/hosts
  cprint ./notes/todo.txt

` + ColorBlue + `Flags:` + ColorReset + `
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}
`
