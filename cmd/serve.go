// Package cmd implements the command-line interface for HomeDeck using Cobra.
// It provides the main entry point and all available commands.
package cmd

import (
	"fmt"

	"github.com/TylerDurham/homedeck/internal/config"
	"github.com/TylerDurham/homedeck/internal/server"
	"github.com/spf13/cobra"
)

// serveCmd represents the serve command that starts the HomeDeck web server.
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HomeDeck web server",
	Long: `Start the HomeDeck web server to serve the dashboard and API.

The server listens on the specified hostname and port. By default, it binds
to all network interfaces (0.0.0.0) on port 8080. Use the --hostname and
--port flags to customize the network binding.

Examples:
  # Start server on default host and port (0.0.0.0:8080)
  homedeck serve

  # Start server on localhost only, port 3000
  homedeck serve --hostname localhost --port 3000`,
	Run: func(cmd *cobra.Command, args []string) {
		// Create configuration with the provided flags
		cfg := config.Default(
			config.WithPort(webPort),
		)

		// Create a new server instance
		srv, err := server.New(*cfg, nil)
		if err != nil {
			fmt.Printf("Error creating server: %v\n", err)
			return
		}

		// Start the server
		srv.Start()
	},
}

// Flag variables for the serve command
var (
	// webHostname is the hostname/address the server will bind to
	webHostname string

	// webPort is the port number the server will listen on
	webPort int
)

// init registers the serve command and its flags with the root command.
func init() {
	rootCmd.AddCommand(serveCmd)

	// Register command-line flags for the serve command
	serveCmd.Flags().StringVar(&webHostname, "hostname", config.DefaultWebHostName, "The hostname for the HTTP server.")
	serveCmd.Flags().IntVar(&webPort, "port", config.DefaultWebPort, "The port for the HTTP server.")

	// Cobra supports Persistent Flags which work for this command
	// and all subcommands, e.g.:
	// serveCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which only run when this command
	// is called directly, e.g.:
	// serveCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
