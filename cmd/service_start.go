// Package cmd implements the command-line interface for HomeDeck using Cobra.
// It provides the main entry point and all available commands.
package cmd

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/TylerDurham/homedeck/internal/config"
	"github.com/TylerDurham/homedeck/internal/db"
	"github.com/TylerDurham/homedeck/internal/web/handlers"
	"github.com/TylerDurham/homedeck/internal/web/server"
	"github.com/spf13/cobra"
)

// serveCmd represents the serve command that starts the HomeDeck web server.
var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the HomeDeck web server",
	Long: `Start the HomeDeck web server to serve the dashboard and API.

The server listens on 127.0.0.1:8080 by default. Set the HTTP_HOSTNAME and
HTTP_PORT environment variables to change this, or use the --hostname and
--port flags, which take precedence over the environment.

Examples:
  # Start server on default host and port (127.0.0.1:8080)
  homedeck serve

  # Start server on all network interfaces, port 3000
  homedeck serve --hostname 0.0.0.0 --port 3000`,
	Run: func(cmd *cobra.Command, args []string) {

		fmt.Printf("%v\n", args)
		run(config.Default(serveOptions(cmd)...))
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
	serviceCmd.AddCommand(startCmd)
	addServeFlags(startCmd)
}

// addServeFlags registers the serve command's flags on cmd.
func addServeFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&webHostname, "hostname", config.DefaultWebHostName, "The hostname for the HTTP server (overrides HTTP_HOSTNAME).")
	cmd.Flags().IntVar(&webPort, "port", config.DefaultWebPort, "The port for the HTTP server (overrides HTTP_PORT).")
}

// serveOptions returns config overrides for the flags that were explicitly
// passed, so that flag defaults never mask values from the environment.
func serveOptions(cmd *cobra.Command) []config.ConfigOption {
	var opts []config.ConfigOption
	if cmd.Flags().Changed("hostname") {
		opts = append(opts, config.WithHostname(webHostname))
	}

	if cmd.Flags().Changed("port") {
		opts = append(opts, config.WithPort(webPort))
	}
	return opts
}

func run(cfg *config.HomeDeckConfig) {
	logger := newLogger(cfg.LogLevel())
	logger.Info("starting homedeck", "hostname", cfg.Web().HostName(), "port", cfg.Web().Port())
	logger.Info("starting with", "cmd", os.Args[1:])
	s1 := cfg.Search().SearxNGURL()
	s2 := os.Getenv("SEARXNG_URL")
	matches := fmt.Sprintf("SEARXNG_URL ENV matches config %t", (s1 == s2))
	logger.Debug(matches, "config", cfg.Search().SearxNGURL(), "env", os.Getenv("SEARXNG_URL"))

	dbPath := cfg.DB().Path()
	logger.Info("opening database", "path", dbPath)

	database, err := db.Open(context.Background(), dbPath)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		logger.Info("closing database", "path", dbPath)
		database.Close()
	}()

	queries := db.New(database)

	logger.Info("calling server.Start()")
	err = server.Start(handlers.NewApp(cfg, logger, queries))
	if err != nil {
		log.Fatalf("error in server.Start(): %v", err)
	}
}

// newLogger builds a JSON slog.Logger that writes to stderr at the given level.
// Recognised levels: debug, info, warn, error. Falls back to info for unknown
// values.
func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: lvl,
	}))
}
