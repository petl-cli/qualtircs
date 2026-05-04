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

var surveyQuotasUpdateQuotaGroupDefinitionCmd = &cobra.Command{
	Use:   "update-quota-group-definition",
	Short: "Update Quota Group",
	RunE:  runSurveyQuotasUpdateQuotaGroupDefinition,
}

var surveyQuotasUpdateQuotaGroupDefinitionFlags struct {
	surveyId      string
	quotaGroupId  string
	id            string
	id            string
	multipleMatch string
	name          string
	public        bool
	quotas        []string
	selected      bool
	body          string
}

func init() {
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().StringVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.surveyId, "survey-id", "", "")
	surveyQuotasUpdateQuotaGroupDefinitionCmd.MarkFlagRequired("survey-id")
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().StringVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.quotaGroupId, "quota-group-id", "", "")
	surveyQuotasUpdateQuotaGroupDefinitionCmd.MarkFlagRequired("quota-group-id")
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().StringVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.id, "id", "", "The unique identifier of the Quota Group.")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().StringVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.id, "id", "", "The unique identifier of the Quota Group.")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().StringVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.multipleMatch, "multiple-match", "", "Determines behavior when a single response matches multiple quotas within the group. One of `PlaceInAll`, `LeastFilled`, `MostFilled`, `LeastFilledPercent`, `MostFilledPercent`, `ReverseOrder`, or `CurrentDefinedOrder`")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().StringVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.name, "name", "", "Name of the quota group")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().BoolVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.public, "public", false, "`Public` refers to whether or not the Public Quota Dashboard is enabled. Enabling the Public Quota Dashboard will provide a public page where anyone can view the quotas in that group.")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().StringSliceVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.quotas, "quotas", nil, "A list of all the quotas in the group")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().BoolVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.selected, "selected", false, "Input will not be persisted. It is only used by the Quota Editor UI")
	// Note: body fields are not MarkFlagRequired — --body JSON satisfies them too.
	surveyQuotasUpdateQuotaGroupDefinitionCmd.Flags().StringVar(&surveyQuotasUpdateQuotaGroupDefinitionFlags.body, "body", "", "Full request body as JSON (overrides individual flags)")

	surveyQuotasCmd.AddCommand(surveyQuotasUpdateQuotaGroupDefinitionCmd)
}

func runSurveyQuotasUpdateQuotaGroupDefinition(cmd *cobra.Command, args []string) error {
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
			Name:        "quota-group-id",
			Type:        "string",
			Required:    true,
			Location:    "path",
			Description: "",
		})
		flags = append(flags, flagSchema{
			Name:        "id",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "The unique identifier of the Quota Group.",
		})
		flags = append(flags, flagSchema{
			Name:        "id",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "The unique identifier of the Quota Group.",
		})
		flags = append(flags, flagSchema{
			Name:        "multiple-match",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "Determines behavior when a single response matches multiple quotas within the group. One of `PlaceInAll`, `LeastFilled`, `MostFilled`, `LeastFilledPercent`, `MostFilledPercent`, `ReverseOrder`, or `CurrentDefinedOrder`",
		})
		flags = append(flags, flagSchema{
			Name:        "name",
			Type:        "string",
			Required:    false,
			Location:    "body",
			Description: "Name of the quota group",
		})
		flags = append(flags, flagSchema{
			Name:        "public",
			Type:        "boolean",
			Required:    false,
			Location:    "body",
			Description: "`Public` refers to whether or not the Public Quota Dashboard is enabled. Enabling the Public Quota Dashboard will provide a public page where anyone can view the quotas in that group.",
		})
		flags = append(flags, flagSchema{
			Name:        "quotas",
			Type:        "array",
			Required:    false,
			Location:    "body",
			Description: "A list of all the quotas in the group",
		})
		flags = append(flags, flagSchema{
			Name:        "selected",
			Type:        "boolean",
			Required:    false,
			Location:    "body",
			Description: "Input will not be persisted. It is only used by the Quota Editor UI",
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
			Description: "Quota group definition updated successfully",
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
			Status:      "404",
			ContentType: "application/json",
			Description: "Resource not found",
		})
		responses = append(responses, responseSchema{
			Status:      "500",
			ContentType: "application/json",
			Description: "Internal server error",
		})

		schema := map[string]any{
			"command":     "update-quota-group-definition",
			"description": "Update Quota Group",
			"http": map[string]any{
				"method": "PUT",
				"path":   "/survey-definitions/{surveyId}/quotagroups/{quotaGroupId}",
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
	pathParams["surveyId"] = fmt.Sprintf("%v", surveyQuotasUpdateQuotaGroupDefinitionFlags.surveyId)
	pathParams["quotaGroupId"] = fmt.Sprintf("%v", surveyQuotasUpdateQuotaGroupDefinitionFlags.quotaGroupId)

	req := &httpclient.Request{
		Method:      "PUT",
		Path:        httpclient.SubstitutePath("/survey-definitions/{surveyId}/quotagroups/{quotaGroupId}", pathParams),
		QueryParams: map[string]string{},
		ArrayParams: map[string][]string{},
		Headers:     map[string]string{},
	}

	// Query parameters

	// Header parameters

	// Request body
	bodyMap := map[string]any{}
	if surveyQuotasUpdateQuotaGroupDefinitionFlags.body != "" {
		if err := json.Unmarshal([]byte(surveyQuotasUpdateQuotaGroupDefinitionFlags.body), &bodyMap); err != nil {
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
	if cmd.Flags().Changed("id") {
		bodyMap["ID"] = surveyQuotasUpdateQuotaGroupDefinitionFlags.id
	}
	if cmd.Flags().Changed("id") {
		bodyMap["Id"] = surveyQuotasUpdateQuotaGroupDefinitionFlags.id
	}
	if cmd.Flags().Changed("multiple-match") {
		bodyMap["MultipleMatch"] = surveyQuotasUpdateQuotaGroupDefinitionFlags.multipleMatch
	}
	if cmd.Flags().Changed("name") {
		bodyMap["Name"] = surveyQuotasUpdateQuotaGroupDefinitionFlags.name
	}
	if cmd.Flags().Changed("public") {
		bodyMap["Public"] = surveyQuotasUpdateQuotaGroupDefinitionFlags.public
	}
	if cmd.Flags().Changed("quotas") {
		bodyMap["Quotas"] = surveyQuotasUpdateQuotaGroupDefinitionFlags.quotas
	}
	if cmd.Flags().Changed("selected") {
		bodyMap["Selected"] = surveyQuotasUpdateQuotaGroupDefinitionFlags.selected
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
