package cmd

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/go-pg/pg/v10"
	"github.com/spf13/cobra"
	"github.com/vektah/gqlparser/v2/ast"

	"chat-observer/app/graph"
	"chat-observer/config"
)

var runApiCmd = &cobra.Command{
	Use:   "api",
	Short: "run api",
	Run: func(cmd *cobra.Command, _ []string) {
		conf, err := config.NewFromEnv()
		if err != nil {
			panic(err)
		}

		db := pg.Connect(&pg.Options{
			Database: conf.Postgres.Database,
		})
		defer db.Close()

		srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{DB: db}}))

		srv.AddTransport(transport.Options{})
		srv.AddTransport(transport.GET{})
		srv.AddTransport(transport.POST{})

		srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

		srv.Use(extension.Introspection{})
		srv.Use(extension.AutomaticPersistedQuery{
			Cache: lru.New[string](100),
		})

		http.Handle("/", playground.Handler("GraphQL playground", "/query"))
		http.Handle("/query", srv)

		log.Printf("connect to http://localhost:%s/ for GraphQL playground", conf.Port)
		log.Fatal(http.ListenAndServe(":"+conf.Port, nil))
	},
}
