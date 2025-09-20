package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "http-hmr",
	Short: "Serve a directory over HTTP with live-reload",
	Long: `http-hmr is a simple HTTP server that serves files from a directory
and watches for file changes. When a file is modified, connected browsers
are notified via WebSocket and automatically reload. Ideal for development
with live-reload capability.`,
	// Run is defined elsewhere or in rootCmd.Run
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// You can define flags here if needed
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

