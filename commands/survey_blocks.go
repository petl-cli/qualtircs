package commands

import "github.com/spf13/cobra"

var surveyBlocksCmd = &cobra.Command{
	Use:   "survey-blocks",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveyBlocksCmd)
}
