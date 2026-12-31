package jira

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBodyFormatMarkdownConvertsToJiraWikiMarkup(t *testing.T) {
	assert.Equal(t, "h1. Title\n*bold*\n\n", BodyFormatMarkdown.Render("# Title\n\n**bold**"))
}

func TestBodyFormatJiraKeepsTextUnchanged(t *testing.T) {
	assert.Equal(t, "# Title\n\n**bold**", BodyFormatJira.Render("# Title\n\n**bold**"))
}

func TestBodyFormatDefaultUsesFallbackFormat(t *testing.T) {
	assert.Equal(t, BodyFormatMarkdown, BodyFormatDefault.Or(BodyFormatMarkdown))
	assert.Equal(t, BodyFormatJira, BodyFormatJira.Or(BodyFormatMarkdown))
}

func TestParseBodyFormatAcceptsDefaultMarkdownAndJira(t *testing.T) {
	for input, expected := range map[string]BodyFormat{
		"":         BodyFormatDefault,
		"default":  BodyFormatDefault,
		"markdown": BodyFormatMarkdown,
		"jira":     BodyFormatJira,
	} {
		actual, err := ParseBodyFormat(input)
		assert.NoError(t, err)
		assert.Equal(t, expected, actual)
	}
}

func TestParseBodyFormatRejectsUnknownFormat(t *testing.T) {
	_, err := ParseBodyFormat("html")
	assert.EqualError(t, err, `invalid body format "html": use default, markdown, or jira`)
}
