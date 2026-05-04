package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

// agentInstructionsCmd prints the llms.txt content at runtime so agents can
// include it in their system prompt without needing a separate file:
//
//	INSTRUCTIONS=$(qualtrics-survey-api agent-instructions)
var agentInstructionsCmd = &cobra.Command{
	Use:   "agent-instructions",
	Short: "Print machine-readable instructions for AI agents (llms.txt format)",
	Long: `Prints a complete description of this CLI's commands, flags, exit codes,
and usage patterns optimised for inclusion in an AI agent's system prompt.

Example:
  # Include in Claude Code context:
  qualtrics-survey-api agent-instructions > CLAUDE.md

  # Capture inline:
  INSTRUCTIONS=$(qualtrics-survey-api agent-instructions)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print(agentInstructionsContent)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(agentInstructionsCmd)
}

// agentInstructionsContent is the full llms.txt baked into the binary at build time.
// Regenerate by re-running the CLI generator against the same OpenAPI spec.
const agentInstructionsContent = `# qualtrics-survey-api

The Qualtrics Survey endpoints give you access to the structure of the surveys you create. 

Surveys have a complex structure, and you are encouraged to become familiar with the structure using your brand's Qualtrics page to build surveys at first. Then you can query those surveys using these endpoints. 

Once you are familiar, you can use this API to create surveys on the fly, or modify existing surveys in your library. 

This file is the agent-facing overview of the ` + "`" + `qualtrics-survey-api` + "`" + ` CLI. It explains what the tool does and how to use it well — *not* every flag of every command. For per-command details run ` + "`" + `qualtrics-survey-api <command> --help` + "`" + ` or ` + "`" + `qualtrics-survey-api <command> --schema` + "`" + ` (returns JSON).

## Install

The binary is ` + "`" + `qualtrics-survey-api` + "`" + `. Build from source or download a release.

## Authentication

- API key — set ` + "`" + `QUALTRICS_SURVEY_API_API_KEY` + "`" + ` or pass ` + "`" + `--api-key <key>` + "`" + `

Run ` + "`" + `qualtrics-survey-api configure` + "`" + ` to set credentials interactively.

## Commands

qualtrics-survey-api groups operations by resource. One or two examples per group below — for the full set of commands and flags use ` + "`" + `qualtrics-survey-api <group> --help` + "`" + `.

### ` + "`" + `survey-blocks` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-blocks create-new-block --survey-id <string>    # Create Block
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-blocks get-definition-block --survey-id <string> --block-id <string>    # Get Block
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api survey-blocks --help` + "`" + `

### ` + "`" + `survey-flows` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-flows get-flow-definition --survey-id <string>    # Get Flow
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-flows update-definition --survey-id <string>    # Update Flow
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api survey-flows --help` + "`" + `

### ` + "`" + `survey-languages` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-languages get-available-languages --survey-id <string>    # Get Languages
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-languages update-enabled-languages --survey-id <string>    # Update Languages
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api survey-languages --help` + "`" + `

### ` + "`" + `survey-options` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-options get-options --survey-id <string>    # Get Options
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-options update-options --survey-id <string>    # Update Options
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api survey-options --help` + "`" + `

### ` + "`" + `survey-questions` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-questions create-new-question --survey-id <string>    # Create Question
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-questions get-definition --survey-id <string> --question-id <string>    # Get Question
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api survey-questions --help` + "`" + `

### ` + "`" + `survey-quotas` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-quotas create-new-quota --survey-id <string>    # Create Quota
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-quotas create-quota-group --survey-id <string>    # Create Quota Group
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api survey-quotas --help` + "`" + `

### ` + "`" + `survey-translations` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-translations get-by-survey-id-and-language-code --survey-id <string> --language-code <string>    # Get Survey Translations JSON
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-translations update-translations --survey-id <string> --language-code <string>    # Update Survey Translations
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api survey-translations --help` + "`" + `

### ` + "`" + `survey-versions` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-versions create-new-version --survey-id <string>    # Create Survey Version
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api survey-versions get-definition --survey-id <string> --version-id <string>    # Get Survey Version
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api survey-versions --help` + "`" + `

### ` + "`" + `surveys` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api surveys create-definition    # Create Survey
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api surveys get-definition --survey-id <string>    # Get Survey
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `qualtrics-survey-api surveys --help` + "`" + `


## Output and parsing

All output is JSON by default and goes to stdout. Errors go to stderr as a single-line JSON object — stdout stays clean for piping.

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api <cmd> --jq <path>          # extract fields without jq installed (GJSON syntax)
qualtrics-survey-api <cmd> -o yaml              # change format: json (default), yaml, table, compact, raw, pretty
qualtrics-survey-api <cmd> --dry-run            # print the HTTP request without sending it
qualtrics-survey-api <cmd> --schema             # JSON schema of inputs and outputs for that command
` + "`" + `` + "`" + `` + "`" + `

GJSON path examples:
- ` + "`" + `--jq id` + "`" + ` — scalar
- ` + "`" + `--jq items.#.id` + "`" + ` — every id from an array
- ` + "`" + `--jq "items.#(active==true)#"` + "`" + ` — filter array by condition

## Exit codes

Branch on ` + "`" + `$?` + "`" + ` rather than parsing stderr:

| Code | Meaning |
|------|---------|
| 0 | success |
| 1 | unknown error |
| 2 | auth failed (401 / 403) |
| 3 | not found (404) |
| 4 | validation error (400 / 422) |
| 5 | rate limited (429) |
| 6 | server error (5xx) |
| 7 | network error |

Error JSON shape on stderr:
` + "`" + `` + "`" + `` + "`" + `json
{"error":true,"code":"not_found","status":404,"message":"...","exit_code":3}
` + "`" + `` + "`" + `` + "`" + `

## Common workflows

### List then fetch one
` + "`" + `` + "`" + `` + "`" + `bash
ID=$(qualtrics-survey-api <group> list --jq "items.0.id")
qualtrics-survey-api <group> get --id "$ID"
` + "`" + `` + "`" + `` + "`" + `

### Capture a created ID
` + "`" + `` + "`" + `` + "`" + `bash
ID=$(qualtrics-survey-api <group> create [flags] --jq id)
` + "`" + `` + "`" + `` + "`" + `

### Safe destructive call
` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api <group> delete --id X --dry-run    # inspect first
qualtrics-survey-api <group> delete --id X              # exit 0 = deleted, 3 = not found
` + "`" + `` + "`" + `` + "`" + `

### Branch on exit code
` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api <cmd> [flags]
case $? in
  0) : success ;;
  2) echo "fix credentials" ;;
  3) echo "not found, skip" ;;
  5) sleep 10 ; retry ;;
esac
` + "`" + `` + "`" + `` + "`" + `

## Discovering more

` + "`" + `` + "`" + `` + "`" + `bash
qualtrics-survey-api --help                              # top-level groups
qualtrics-survey-api <group> --help                      # commands in a group
qualtrics-survey-api <group> <cmd> --help                # flags + description
qualtrics-survey-api <group> <cmd> --schema              # JSON schema
qualtrics-survey-api agent-instructions                  # this file, embedded in the binary
` + "`" + `` + "`" + `` + "`" + `

`
