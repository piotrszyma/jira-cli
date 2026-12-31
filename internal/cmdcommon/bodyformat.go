package cmdcommon

import (
	"github.com/spf13/cobra"

	"github.com/ankitpokhrel/jira-cli/internal/cmdutil"
	"github.com/ankitpokhrel/jira-cli/internal/query"
	"github.com/ankitpokhrel/jira-cli/pkg/jira"
)

const flagBodyFormat = "body-format"

// SetBodyFormatFlag adds the --body-format flag. Use target to name the text
// that the flag controls, eg: "body" or "--comment".
func SetBodyFormatFlag(cmd *cobra.Command, target string) {
	cmd.Flags().String(flagBodyFormat, "default", "Format of "+target+": default, markdown, or jira.\n"+
		"markdown converts Markdown to Jira wiki markup, jira sends the text unchanged,\n"+
		"default keeps the existing behavior of the command")
}

// GetBodyFormat returns the value of the --body-format flag.
func GetBodyFormat(flags query.FlagParser) jira.BodyFormat {
	value, err := flags.GetString(flagBodyFormat)
	cmdutil.ExitIfError(err)

	format, err := jira.ParseBodyFormat(value)
	cmdutil.ExitIfError(err)

	return format
}
