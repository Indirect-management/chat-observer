package cmd

import (
	"fmt"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"

	"chat-observer/config"
	"chat-observer/migrations"
)

var runMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "run migrations",
	Run: func(_ *cobra.Command, _ []string) {
		conf, err := config.NewFromEnv()
		if err != nil {
			panic(err)
		}

		goose.SetBaseFS(migrations.FS)
		if err := goose.SetDialect("postgres"); err != nil {
			panic(err)
		}

		dsn := fmt.Sprintf(
			"postgres://%s:%s@%s/%s?sslmode=disable",
			conf.Postgres.User,
			conf.Postgres.Password,
			conf.Postgres.Host,
			conf.Postgres.Database,
		)

		db, err := goose.OpenDBWithDriver("postgres", dsn)
		if err != nil {
			panic(err)
		}

		if err := goose.Up(db, ".", goose.WithAllowMissing()); err != nil {
			panic(err)
		}
	},
}
