package commands

import "github.com/spf13/cobra"

var surveyQuotasCmd = &cobra.Command{
	Use:   "survey-quotas",
	Short: "",
}

func init() {
	rootCmd.AddCommand(surveyQuotasCmd)
}
