package commands

import "github.com/spf13/cobra"

var surveysCmd = &cobra.Command{
	Use:   "surveys",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveysCmd)
}
