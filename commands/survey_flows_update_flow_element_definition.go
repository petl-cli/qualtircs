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

var surveyFlowsUpdateFlowElementDefinitionCmd = &cobra.Command{
	Use:   "update-flow-element-definition",
	Short: "Updates Flow Element Definition",
	RunE:  runSurveyFlowsUpdateFlowElementDefinition,
}

var surveyFlowsUpdateFlowElementDefinitionFlags struct {
	surveyId string
	flowId   string
	body     string
}

func init() {
	surveyFlowsUpdateFlowElementDefinitionCmd.Flags().StringVar(&surveyFlowsUpdateFlowElementDefinitionFlags.surveyId, "survey-id", "", "")
	surveyFlowsUpdateFlowElementDefinitionCmd.MarkFlagRequired("survey-id")
	surveyFlowsUpdateFlowElementDefinitionCmd.Flags().StringVar(&surveyFlowsUpdateFlowElementDefinitionFlags.flowId, "flow-id", "", "")
	surveyFlowsUpdateFlowElementDefinitionCmd.MarkFlagRequired("flow-id")
	surveyFlowsUpdateFlowElementDefinitionCmd.Flags().StringVar(&surveyFlowsUpdateFlowElementDefinitionFlags.body, "body", "", "Full request body as JSON (overrides individual flags)")

	surveyFlowsCmd.AddCommand(surveyFlowsUpdateFlowElementDefinitionCmd)
}

func runSurveyFlowsUpdateFlowElementDefinition(cmd *cobra.Command, args []string) error {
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
			Name:        "flow-id",
			Type:        "string",
			Required:    true,
			Location:    "path",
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
			Description: "Update flow element response",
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
			"command":     "update-flow-element-definition",
			"description": "Updates Flow Element Definition",
			"http": map[string]any{
				"method": "PUT",
				"path":   "/survey-definitions/{surveyId}/flow/{flowId}",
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
	pathParams["surveyId"] = fmt.Sprintf("%v", surveyFlowsUpdateFlowElementDefinitionFlags.surveyId)
	pathParams["flowId"] = fmt.Sprintf("%v", surveyFlowsUpdateFlowElementDefinitionFlags.flowId)

	req := &httpclient.Request{
		Method:      "PUT",
		Path:        httpclient.SubstitutePath("/survey-definitions/{surveyId}/flow/{flowId}", pathParams),
		QueryParams: map[string]string{},
		ArrayParams: map[string][]string{},
		Headers:     map[string]string{},
	}

	// Query parameters

	// Header parameters

	// Request body
	bodyMap := map[string]any{}
	if surveyFlowsUpdateFlowElementDefinitionFlags.body != "" {
		if err := json.Unmarshal([]byte(surveyFlowsUpdateFlowElementDefinitionFlags.body), &bodyMap); err != nil {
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
