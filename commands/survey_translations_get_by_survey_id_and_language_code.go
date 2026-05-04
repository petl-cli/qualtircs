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

var surveyTranslationsGetBySurveyIdAndLanguageCodeCmd = &cobra.Command{
	Use:   "get-by-survey-id-and-language-code",
	Short: "Get Survey Translations JSON",
	RunE:  runSurveyTranslationsGetBySurveyIdAndLanguageCode,
}

var surveyTranslationsGetBySurveyIdAndLanguageCodeFlags struct {
	surveyId     string
	languageCode string
}

func init() {
	surveyTranslationsGetBySurveyIdAndLanguageCodeCmd.Flags().StringVar(&surveyTranslationsGetBySurveyIdAndLanguageCodeFlags.surveyId, "survey-id", "", "")
	surveyTranslationsGetBySurveyIdAndLanguageCodeCmd.MarkFlagRequired("survey-id")
	surveyTranslationsGetBySurveyIdAndLanguageCodeCmd.Flags().StringVar(&surveyTranslationsGetBySurveyIdAndLanguageCodeFlags.languageCode, "language-code", "", "")
	surveyTranslationsGetBySurveyIdAndLanguageCodeCmd.MarkFlagRequired("language-code")

	surveyTranslationsCmd.AddCommand(surveyTranslationsGetBySurveyIdAndLanguageCodeCmd)
}

func runSurveyTranslationsGetBySurveyIdAndLanguageCode(cmd *cobra.Command, args []string) error {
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
			Name:        "language-code",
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
			Description: "The translations for the given survey and language code",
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
			"command":     "get-by-survey-id-and-language-code",
			"description": "Get Survey Translations JSON",
			"http": map[string]any{
				"method": "GET",
				"path":   "/surveys/{surveyId}/translations/{languageCode}",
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
	pathParams["surveyId"] = fmt.Sprintf("%v", surveyTranslationsGetBySurveyIdAndLanguageCodeFlags.surveyId)
	pathParams["languageCode"] = fmt.Sprintf("%v", surveyTranslationsGetBySurveyIdAndLanguageCodeFlags.languageCode)

	req := &httpclient.Request{
		Method:      "GET",
		Path:        httpclient.SubstitutePath("/surveys/{surveyId}/translations/{languageCode}", pathParams),
		QueryParams: map[string]string{},
		ArrayParams: map[string][]string{},
		Headers:     map[string]string{},
	}

	// Query parameters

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
