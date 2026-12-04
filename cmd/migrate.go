package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"go-template-shrl/config"
	"go-template-shrl/infras"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"
)

const migrationsDir = "migrations"

func init() {
	rootCmd.AddCommand(migrateCmd)
}

var migrateCmd = &cobra.Command{
	Use:   "migrate <up|down|status|redo|version|create NAME sql>",
	Short: "run Postgres migrations from ./migrations (goose)",
	Args:  cobra.MinimumNArgs(1),
	PreRun: func(cmd *cobra.Command, args []string) {
		initConfig()
	},
	Run: func(cmd *cobra.Command, args []string) {
		if err := runMigrate(cmd.Context(), args[0], args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "migrate failed:", err)
			os.Exit(1)
		}
	},
}

func runMigrate(ctx context.Context, command string, args []string) error {
	if command == "create" {
		return goose.RunContext(ctx, command, nil, migrationsDir, args...)
	}

	db, cleanup, err := infras.NewOptionalPostgres(config.NewConfig())
	if err != nil {
		return err
	}
	if db == nil {
		return errors.New("POSTGRES_HOST is empty")
	}
	defer cleanup()

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.RunContext(ctx, command, db, migrationsDir, args...)
}
