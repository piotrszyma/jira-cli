package edit

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ankitpokhrel/jira-cli/pkg/jira"
)

func TestEditableBodyWithDefaultFormatKeepsJiraWikiMarkup(t *testing.T) {
	assert.Equal(t, "h1. Title\n*bold*", editableBody("h1. Title\n*bold*", jira.BodyFormatDefault))
}

func TestEditableBodyWithMarkdownFormatConvertsJiraWikiMarkupToMarkdown(t *testing.T) {
	assert.Equal(t, "# Title\n**bold**\n\n", editableBody("h1. Title\n*bold*", jira.BodyFormatMarkdown))
}
