package cmd

import (
	"demo-notice-service/cmd/serve"

	"github.com/spf13/cobra"
)

func Execute() error {
	return newRootCommand().Execute()
}

func newRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "demo-notice-service",
		Short: "Demo notice service",
	}

	rootCmd.AddCommand(serve.NewCommand())
	return rootCmd
}
