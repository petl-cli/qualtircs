package commands

import "github.com/spf13/cobra"

var surveyQuestionsCmd = &cobra.Command{
	Use:   "survey-questions",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveyQuestionsCmd)
}
