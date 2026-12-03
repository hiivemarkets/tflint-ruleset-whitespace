package rules

import (
	"bytes"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// BlockSpacingRule requires exactly one empty line between adjacent sibling blocks.
type BlockSpacingRule struct {
	tflint.DefaultRule
}

func NewBlockSpacingRule() *BlockSpacingRule {
	return &BlockSpacingRule{}
}

func (r *BlockSpacingRule) Name() string {
	return "whitespace_block_spacing"
}

func (r *BlockSpacingRule) Enabled() bool {
	return true
}

func (r *BlockSpacingRule) Severity() tflint.Severity {
	return tflint.ERROR
}

func (r *BlockSpacingRule) Link() string {
	return ""
}

func (r *BlockSpacingRule) Check(runner tflint.Runner) error {
	files, err := runner.GetFiles()
	if err != nil {
		return err
	}

	for name, file := range files {
		if !strings.HasSuffix(name, ".tf") {
			continue
		}
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			continue
		}
		if err := r.checkStart(runner, name, file.Bytes); err != nil {
			return err
		}
		if err := r.checkBody(runner, name, file.Bytes, body); err != nil {
			return err
		}
	}
	return nil
}

func (r *BlockSpacingRule) checkStart(runner tflint.Runner, filename string, source []byte) error {
	prefixLength := len(source) - len(bytes.TrimLeft(source, " \t\r\n"))
	prefix := source[:prefixLength]
	lineStart := bytes.LastIndexByte(prefix, '\n') + 1
	end := lineStart
	if prefixLength == len(source) {
		end = prefixLength
	}
	if end == 0 {
		return nil
	}
	endPos := hcl.Pos{Byte: end, Line: bytes.Count(prefix[:lineStart], []byte{'\n'}) + 1, Column: end - lineStart + 1}
	gap := hcl.Range{Filename: filename, Start: hcl.InitialPos, End: endPos}
	return runner.EmitIssueWithFix(r, "File must not start with a blank line", gap, func(fixer tflint.Fixer) error {
		return fixer.ReplaceText(gap, "")
	})
}

func (r *BlockSpacingRule) checkBody(runner tflint.Runner, filename string, source []byte, body *hclsyntax.Body) error {
	blocks := body.Blocks
	for i := 1; i < len(blocks); i++ {
		previous := blocks[i-1].Range()
		next := blocks[i].Range()
		gap := source[previous.End.Byte:next.Start.Byte]
		if !whitespaceOnly(gap) {
			continue
		}
		fixed, ok := oneBlankLine(gap)
		if !ok {
			continue
		}

		gapRange := hcl.Range{
			Filename: filename,
			Start:    previous.End,
			End:      next.Start,
		}
		if err := runner.EmitIssueWithFix(r, "Blocks must be separated by exactly one blank line", blocks[i].TypeRange, func(fixer tflint.Fixer) error {
			return fixer.ReplaceText(gapRange, fixed)
		}); err != nil {
			return err
		}
	}

	for _, block := range blocks {
		if err := r.checkBody(runner, filename, source, block.Body); err != nil {
			return err
		}
	}
	return nil
}

func whitespaceOnly(gap []byte) bool {
	for _, b := range gap {
		switch b {
		case ' ', '\t', '\r', '\n':
		default:
			return false
		}
	}
	return true
}

// oneBlankLine returns the gap with two line endings and the original indentation.
func oneBlankLine(gap []byte) (string, bool) {
	lineEndings := 0
	lastEnding := -1
	ending := []byte("\n")
	for i := 0; i < len(gap); i++ {
		switch gap[i] {
		case '\r':
			lineEndings++
			lastEnding = i + 1
			ending = []byte("\r")
			if i+1 < len(gap) && gap[i+1] == '\n' {
				i++
				lastEnding = i + 1
				ending = []byte("\r\n")
			}
		case '\n':
			lineEndings++
			lastEnding = i + 1
			ending = []byte("\n")
		}
	}
	if lineEndings == 2 {
		return "", false
	}

	var indent []byte
	if lastEnding >= 0 {
		indent = gap[lastEnding:]
	}
	result := make([]byte, 0, len(ending)*2+len(indent))
	result = append(result, ending...)
	result = append(result, ending...)
	result = append(result, indent...)
	return string(result), true
}
