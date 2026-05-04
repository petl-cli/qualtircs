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

var surveyQuotasListQuotaGroupsCmd = &cobra.Command{
	Use:   "list-quota-groups",
	Short: "Get Quota Groups for Survey",
	RunE:  runSurveyQuotasListQuotaGroups,
}

var surveyQuotasListQuotaGroupsFlags struct {
	surveyId  string
	pageSize  int
	skipToken string
}

func init() {
	surveyQuotasListQuotaGroupsCmd.Flags().StringVar(&surveyQuotasListQuotaGroupsFlags.surveyId, "survey-id", "", "")
	surveyQuotasListQuotaGroupsCmd.MarkFlagRequired("survey-id")
	surveyQuotasListQuotaGroupsCmd.Flags().IntVar(&surveyQuotasListQuotaGroupsFlags.pageSize, "page-size", 0, "")
	surveyQuotasListQuotaGroupsCmd.Flags().StringVar(&surveyQuotasListQuotaGroupsFlags.skipToken, "skip-token", "", "")

	surveyQuotasCmd.AddCommand(surveyQuotasListQuotaGroupsCmd)
}

func runSurveyQuotasListQuotaGroups(cmd *cobra.Command, args []string) error {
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
			Name:        "page-size",
			Type:        "integer",
			Required:    false,
			Location:    "query",
			Description: "",
		})
		flags = append(flags, flagSchema{
			Name:        "skip-token",
			Type:        "string",
			Required:    false,
			Location:    "query",
			Description: "",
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
			Description: "Get all quota group definitions for a survey",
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
			"command":     "list-quota-groups",
			"description": "Get Quota Groups for Survey",
			"http": map[string]any{
				"method": "GET",
				"path":   "/survey-definitions/{surveyId}/quotagroups",
			},
			"input": map[string]any{
				"flags":         flags,
				"body_flag":     false,
				"body_required": false,
			},
			"output": map[string]any{
				"responses": responses,
			},
			"semantics": map[string]any{
				"safe":         true,
				"idempotent":   true,
				"reversible":   true,
				"side_effects": []string{},
				"impact":       "low",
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
	pathParams["surveyId"] = fmt.Sprintf("%v", surveyQuotasListQuotaGroupsFlags.surveyId)

	req := &httpclient.Request{
		Method:      "GET",
		Path:        httpclient.SubstitutePath("/survey-definitions/{surveyId}/quotagroups", pathParams),
		QueryParams: map[string]string{},
		ArrayParams: map[string][]string{},
		Headers:     map[string]string{},
	}

	// Query parameters
	if cmd.Flags().Changed("page-size") {
		req.QueryParams["pageSize"] = fmt.Sprintf("%v", surveyQuotasListQuotaGroupsFlags.pageSize)
	}
	if cmd.Flags().Changed("skip-token") {
		req.QueryParams["skipToken"] = fmt.Sprintf("%v", surveyQuotasListQuotaGroupsFlags.skipToken)
	}

	// Header parameters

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
