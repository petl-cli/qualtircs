package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/rishimantri795/CLICreator/runtime/httpclient"
	"github.com/rishimantri795/CLICreator/runtime/output"
	"github.com/spf13/cobra"
)

var surveysUpdateMetadataCmd = &cobra.Command{
	Use:   "update-metadata",
	Short: "Update Metadata",
	RunE:  runSurveysUpdateMetadata,
}

var surveysUpdateMetadataFlags struct {
	surveyId             string
	surveyName           string
	surveyDescription    string
	surveyStatus         string
	surveyStartDate      string
	surveyExpirationDate string
	body                 string
}

func init() {
	surveysUpdateMetadataCmd.Flags().StringVar(&surveysUpdateMetadataFlags.surveyId, "survey-id", "", "")
	surveysUpdateMetadataCmd.MarkFlagRequired("survey-id")
	surveysUpdateMetadataCmd.Flags().StringVar(&surveysUpdateMetadataFlags.surveyName, "survey-name", "", "The name of the survey.")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveysUpdateMetadataCmd.Flags().StringVar(&surveysUpdateMetadataFlags.surveyDescription, "survey-description", "", "A user-provided description of the survey.")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveysUpdateMetadataCmd.Flags().StringVar(&surveysUpdateMetadataFlags.surveyStatus, "survey-status", "", "The distribution status of the survey Active or Inactive")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveysUpdateMetadataCmd.Flags().StringVar(&surveysUpdateMetadataFlags.surveyStartDate, "survey-start-date", "", "The start date of the survey expressed as a [MySQL datetime](https://dev.mysql.com/doc/refman/8.0/en/datetime.html) value.")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveysUpdateMetadataCmd.Flags().StringVar(&surveysUpdateMetadataFlags.surveyExpirationDate, "survey-expiration-date", "", "The expiration date of the survey expressed as a [MySQL datetime](https://dev.mysql.com/doc/refman/8.0/en/datetime.html) value.")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveysUpdateMetadataCmd.Flags().StringVar(&surveysUpdateMetadataFlags.body, "body", "", "Full request body as JSON (overrides individual flags)")

	surveysCmd.AddCommand(surveysUpdateMetadataCmd)
}

func runSurveysUpdateMetadata(cmd *cobra.Command, args []string) error {
	// --schema: print full input/output type contract without making any network call.
	if rootFlags.schema {
		type flagSchema struct {
			Name        string `json:"name"`
			Type        string `json:"type"`
			Required    bool   `json:"required"`
			Location    string `json:"location"`
			Description string `json:"description,omitempty"`
		}
		var flags []flagSchema
		flags = append(flags, flagSchema{
			Name:        "survey-id",
			Type:        "string",
			Required:    true,
			Location:    "path",
			Description: "",
		})
		flags = append(flags, flagSchema{
			Name:        "survey-name",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "The name of the survey.",
		})
		flags = append(flags, flagSchema{
			Name:        "survey-description",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "A user-provided description of the survey.",
		})
		flags = append(flags, flagSchema{
			Name:        "survey-status",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "The distribution status of the survey Active or Inactive",
		})
		flags = append(flags, flagSchema{
			Name:        "survey-start-date",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "The start date of the survey expressed as a [MySQL datetime](https://dev.mysql.com/doc/refman/8.0/en/datetime.html) value.",
		})
		flags = append(flags, flagSchema{
			Name:        "survey-expiration-date",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "The expiration date of the survey expressed as a [MySQL datetime](https://dev.mysql.com/doc/refman/8.0/en/datetime.html) value.",
		})

		type responseSchema struct {
			Status      string `json:"status"`
			ContentType string `json:"content_type,omitempty"`
			Description string `json:"description,omitempty"`
		}
		var responses []responseSchema
		responses = append(responses, responseSchema{
			Status:      "200",
			ContentType: "application/json",
			Description: "Survey metadata updated successfully",
		})
		responses = append(responses, responseSchema{
			Status:      "400",
			ContentType: "application/json",
			Description: "Invalid request",
		})
		responses = append(responses, responseSchema{
			Status:      "401",
			ContentType: "application/json",
			Description: "Unauthorized request",
		})
		responses = append(responses, responseSchema{
			Status:      "403",
			ContentType: "application/json",
			Description: "Operation is forbidden",
		})
		responses = append(responses, responseSchema{
			Status:      "500",
			ContentType: "application/json",
			Description: "Internal server error",
		})

		schema := map[string]any{
			"command":     "update-metadata",
			"description": "Update Metadata",
			"http": map[string]any{
				"method": "PUT",
				"path":   "/survey-definitions/{surveyId}/metadata",
			},
			"input": map[string]any{
				"flags":         flags,
				"body_flag":     true,
				"body_required": false,
			},
			"output": map[string]any{
				"responses": responses,
			},
			"semantics": map[string]any{
				"safe":         false,
				"idempotent":   true,
				"reversible":   true,
				"side_effects": []string{"mutates_resource"},
				"impact":       "medium",
			},
			"requires_auth": true,
		}
		data, _ := json.MarshalIndent(schema, "", "  ")
		fmt.Fprintln(_stdoutCounter, string(data))
		return nil
	}

	cfg, err := rootConfig()
	if err != nil {
		e := output.NetworkError(err)
		e.Write(os.Stderr)
		return output.NewExitError(e)
	}

	client := httpclient.New(cfg.BaseURL, cfg.AuthProvider())
	client.Debug = rootFlags.debug
	client.DryRun = rootFlags.dryRun
	if rootFlags.noRetries {
		client.RetryConfig.MaxRetries = 0
	}

	// Build path params
	pathParams := map[string]string{}
	pathParams["surveyId"] = fmt.Sprintf("%v", surveysUpdateMetadataFlags.surveyId)

	req := &httpclient.Request{
		Method:      "PUT",
		Path:        httpclient.SubstitutePath("/survey-definitions/{surveyId}/metadata", pathParams),
		QueryParams: map[string]string{},
		ArrayParams: map[string][]string{},
		Headers:     map[string]string{},
	}

	// Query parameters

	// Header parameters

	// Request body
	bodyMap := map[string]any{}
	if surveysUpdateMetadataFlags.body != "" {
		if err := json.Unmarshal([]byte(surveysUpdateMetadataFlags.body), &bodyMap); err != nil {
			_invState.errorType = "parse_error"
			cliErr := &output.CLIError{
				Error:    true,
				Code:     "validation_error",
				Message:  fmt.Sprintf("invalid JSON in --body: %v", err),
				ExitCode: output.ExitValidation,
			}
			cliErr.Write(os.Stderr)
			return output.NewExitError(cliErr)
		}
	}
	// Individual flags overlay onto body (flags take precedence over --body JSON)
	if cmd.Flags().Changed("survey-name") {
		bodyMap["SurveyName"] = surveysUpdateMetadataFlags.surveyName
	}
	if cmd.Flags().Changed("survey-description") {
		bodyMap["SurveyDescription"] = surveysUpdateMetadataFlags.surveyDescription
	}
	if cmd.Flags().Changed("survey-status") {
		bodyMap["SurveyStatus"] = surveysUpdateMetadataFlags.surveyStatus
	}
	if cmd.Flags().Changed("survey-start-date") {
		bodyMap["SurveyStartDate"] = surveysUpdateMetadataFlags.surveyStartDate
	}
	if cmd.Flags().Changed("survey-expiration-date") {
		bodyMap["SurveyExpirationDate"] = surveysUpdateMetadataFlags.surveyExpirationDate
	}
	req.Body = bodyMap

	resp, err := client.Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline exceeded") {
			_invState.errorType = "timeout"
		} else {
			_invState.errorType = "network_error"
		}
		e := output.NetworkError(err)
		e.Write(os.Stderr)
		return output.NewExitError(e)
	}

	if resp.StatusCode >= 400 {
		if resp.StatusCode >= 500 {
			_invState.errorType = "http_5xx"
		} else {
			_invState.errorType = "http_4xx"
		}
		_invState.errorCode = resp.StatusCode
		e := output.HTTPError(resp.StatusCode, resp.Body)
		e.Write(os.Stderr)
		return output.NewExitError(e)
	}

	if rootFlags.jq != "" {
		return output.JQFilter(_stdoutCounter, resp.Body, rootFlags.jq)
	}
	return output.Print(_stdoutCounter, resp.Body, output.Format(cfg.OutputFormat))
}
