package jira

import (
	"fmt"

	"github.com/ankitpokhrel/jira-cli/pkg/md"
)

// BodyFormat is the format of a description or comment that is sent to Jira.
type BodyFormat string

const (
	// BodyFormatDefault keeps the existing conversion behavior of each request.
	BodyFormatDefault BodyFormat = ""
	// BodyFormatMarkdown converts CommonMark to Jira wiki markup.
	BodyFormatMarkdown BodyFormat = "markdown"
	// BodyFormatJira sends the text to Jira without conversion.
	BodyFormatJira BodyFormat = "jira"
)

// ParseBodyFormat parses a body format name. The value "default" and an
// empty value both return BodyFormatDefault.
func ParseBodyFormat(s string) (BodyFormat, error) {
	switch s {
	case "", "default":
		return BodyFormatDefault, nil
	case string(BodyFormatMarkdown):
		return BodyFormatMarkdown, nil
	case string(BodyFormatJira):
		return BodyFormatJira, nil
	}
	return BodyFormatDefault, fmt.Errorf("invalid body format %q: use default, markdown, or jira", s)
}

// Or returns fallback if f is BodyFormatDefault, else it returns f.
func (f BodyFormat) Or(fallback BodyFormat) BodyFormat {
	if f == BodyFormatDefault {
		return fallback
	}
	return f
}

// Render returns the text that is sent to Jira. Only BodyFormatMarkdown
// converts the text. Use Or to select the format for BodyFormatDefault first.
func (f BodyFormat) Render(text string) string {
	if f == BodyFormatMarkdown {
		return md.ToJiraMD(text)
	}
	return text
}
