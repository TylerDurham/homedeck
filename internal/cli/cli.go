// Package cli wires the homedeck cobra command tree.
package cli

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/TylerDurham/homedeck/internal/config"
	"github.com/TylerDurham/homedeck/internal/log"
	"github.com/TylerDurham/homedeck/internal/server"
	"github.com/TylerDurham/homedeck/internal/store"
)

// version and commit are populated via -ldflags at build time.
var (
	version = "dev"
	commit  = "none"
)

// Execute runs the root command.
func Execute() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "homedeck",
		Short: "homedeck web application",
		Long:  "homedeck is a web application. Run the server subcommand to start it.",
	}

	cmd.AddCommand(newServeCmd())
	cmd.AddCommand(newVersionCmd())
	cmd.AddCommand(newListCmd())

	return cmd
}

func newServeCmd() *cobra.Command {
	var (
		cfg = config.Default()
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP server",
		Long:  "Start the homedeck HTTP server.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg.Version = version
			cfg.GitCommit = commit

			if err := cfg.Validate(); err != nil {
				return err
			}

			logger := log.New(cfg.LogLevel)

			srv, err := server.New(cfg, logger)
			if err != nil {
				return fmt.Errorf("server: %w", err)
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			if err := srv.Start(ctx); err != nil {
				return fmt.Errorf("server: %w", err)
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&cfg.Host, "host", cfg.Host, "Bind host")
	flags.IntVar(&cfg.Port, "port", cfg.Port, "Bind port")
	flags.StringVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "Log level (debug, info, warn, error)")
	flags.StringVar(&cfg.StaticDir, "static-dir", cfg.StaticDir, "Directory of static assets")
	flags.StringVar(&cfg.StoreFile, "store-file", cfg.StoreFile, "Path of the bookmark store")
	flags.StringVar(&cfg.StoreDriver, "store-driver", cfg.StoreDriver, "Store driver (json, sqlite). If empty, inferred from file extension")

	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		RunE: func(_ *cobra.Command, _ []string) error {
			fmt.Printf("homedeck %s (commit %s)\n", version, commit)
			return nil
		},
	}
}

func newListCmd() *cobra.Command {
	var storeFile string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List bookmarks",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			st, err := store.New(storeFile)
			if err != nil {
				return fmt.Errorf("store: %w", err)
			}
			bookmarks := st.All()
			if len(bookmarks) == 0 {
				fmt.Println("no bookmarks")
				return nil
			}

			for _, bk := range bookmarks {
				fmt.Printf("%s  %s\n", shortID(bk.ID), bk.URL)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&storeFile, "store-file", defaultStoreFile(), "Path of the bookmark store")
	return cmd
}

// shortID renders a short form of the ID for display.
func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// defaultStoreFile returns the default path of the bookmark store.
func defaultStoreFile() string {
	return config.Default().StoreFile
}
