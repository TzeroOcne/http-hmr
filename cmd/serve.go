/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
	"neenary.me/http-hmr/server"
)

var port string // port flag

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve a directory over HTTP with live-reload",
	Long: `Start an HTTP server to serve files from a directory and watch for changes.
When files are modified, connected browsers are notified via WebSocket and automatically reload.
This is ideal for development with live-reload functionality.`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}

		server.Serve(dir, port) // Use port-aware function
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	// Add a local flag for port
	serveCmd.Flags().StringVarP(&port, "port", "p", "8080", "Port to serve on")
}

