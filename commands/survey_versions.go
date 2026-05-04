package commands

import "github.com/spf13/cobra"

var surveyVersionsCmd = &cobra.Command{
	Use:   "survey-versions",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveyVersionsCmd)
}
