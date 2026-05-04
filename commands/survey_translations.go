package commands

import "github.com/spf13/cobra"

var surveyTranslationsCmd = &cobra.Command{
	Use:   "survey-translations",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveyTranslationsCmd)
}
