package commands

import "github.com/spf13/cobra"

var surveyLanguagesCmd = &cobra.Command{
	Use:   "survey-languages",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveyLanguagesCmd)
}
