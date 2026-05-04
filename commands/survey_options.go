package commands

import "github.com/spf13/cobra"

var surveyOptionsCmd = &cobra.Command{
	Use:   "survey-options",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveyOptionsCmd)
}
