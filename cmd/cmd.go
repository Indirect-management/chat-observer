package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var (
	Version = "" // Will be set by -ldflags during compile time
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "chat-observer",
	Version: Version,
}

func Execute() {
	//cfgFile := os.Getenv("CHAT_OBSERVER_CONF")
	//if cfgFile != "" {
	//	err := godotenv.Load(cfgFile)
	//	if err != nil {
	//		fmt.Println(err)
	//		os.Exit(1)
	//	}
	//}

	rootCmd.AddCommand(runApiCmd)
	rootCmd.AddCommand(runMigrateCmd)

	//if len(os.Args[1:]) == 0 {
	//	// run server by default
	//	os.Args = append(os.Args, runApplicationCmd.Use)
	//}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		cancel()
		fmt.Println(err)
		os.Exit(1)
	}
	cancel()
}
