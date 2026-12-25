package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Cat].
type Option = gloo.Option[Settings]

// catNumberLinesFlag enables numbering all output lines (-n).
type catNumberLinesFlag bool

const (
	CatNumberLines   catNumberLinesFlag = true
	CatNoNumberLines catNumberLinesFlag = false
)

// catNumberNonBlankFlag enables numbering non-blank lines only (-b).
type catNumberNonBlankFlag bool

const (
	CatNumberNonBlank   catNumberNonBlankFlag = true
	CatNoNumberNonBlank catNumberNonBlankFlag = false
)

// Settings is what the options of one [Cat] call select.
type Settings struct {
	shouldNumberLines    catNumberLinesFlag
	shouldNumberNonBlank catNumberNonBlankFlag
}

// Configure returns the settings with v in effect.
func (v catNumberLinesFlag) Configure(s Settings) Settings { s.shouldNumberLines = v; return s }

// Configure returns the settings with v in effect.
func (v catNumberNonBlankFlag) Configure(s Settings) Settings { s.shouldNumberNonBlank = v; return s }
