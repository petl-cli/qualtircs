package commands

import "github.com/spf13/cobra"

var surveyFlowsCmd = &cobra.Command{
	Use:   "survey-flows",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveyFlowsCmd)
}
