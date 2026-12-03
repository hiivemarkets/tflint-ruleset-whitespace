package rules

import (
	"strings"
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/helper"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

func TestBlockSpacingRuleMetadata(t *testing.T) {
	rule := NewBlockSpacingRule()
	if got := rule.Name(); got != "whitespace_block_spacing" {
		t.Fatalf("got rule name %q", got)
	}
	if got := rule.Severity(); got != tflint.ERROR {
		t.Fatalf("got severity %v, want error", got)
	}
}

func TestBlockSpacingRuleDiagnostics(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		want     int
		jsonFile bool
	}{
		{
			name:   "missing blank line",
			source: "resource \"a\" \"one\" {}\nresource \"a\" \"two\" {}\n",
			want:   1,
		},
		{
			name:   "extra blank lines",
			source: "resource \"a\" \"one\" {}\n\n\nresource \"a\" \"two\" {}\n",
			want:   1,
		},
		{
			name:   "already one blank line",
			source: "resource \"a\" \"one\" {}\n\nresource \"a\" \"two\" {}\n",
			want:   0,
		},
		{
			name:   "nested blocks",
			source: "resource \"a\" \"one\" {\n  lifecycle {}\n  lifecycle {}\n}\n",
			want:   1,
		},
		{
			name:   "attribute boundary",
			source: "resource \"a\" \"one\" {}\nvalue = 1\nresource \"a\" \"two\" {}\n",
			want:   0,
		},
		{
			name:   "comment boundary",
			source: "resource \"a\" \"one\" {}\n# keep this comment\nresource \"a\" \"two\" {}\n",
			want:   0,
		},
		{
			name:   "heredoc body is not a block gap",
			source: "resource \"a\" \"one\" {\n  value = <<-EOT\nresource \"fake\" \"block\" {}\nEOT\n}\n\nresource \"a\" \"two\" {}\n",
			want:   0,
		},
		{
			name:     "JSON is skipped",
			source:   "{\"resource\":{\"a\":{\"one\":{},\"two\":{}}}}\n",
				jsonFile: true,
			want:     0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filename := "main.tf"
			if test.jsonFile {
				filename = "main.tf.json"
			}
			runner := helper.TestRunner(t, map[string]string{filename: test.source})
			if err := NewBlockSpacingRule().Check(runner); err != nil {
				t.Fatal(err)
			}
			if got := len(runner.Issues); got != test.want {
				t.Fatalf("got %d diagnostics, want %d", got, test.want)
			}
			for _, issue := range runner.Issues {
				if issue.Rule.Name() != "whitespace_block_spacing" {
					t.Errorf("unexpected rule %q", issue.Rule.Name())
				}
			}
		})
	}
}

func TestOneBlankLinePreservesLineEndingsAndIndentation(t *testing.T) {
	tests := []struct {
		name string
		gap  string
		want string
	}{
		{name: "missing newline", gap: "", want: "\n\n"},
		{name: "missing blank line", gap: "\n  ", want: "\n\n  "},
		{name: "extra blank lines", gap: "\n\n\n\t", want: "\n\n\t"},
		{name: "CRLF", gap: "\r\n\r\n\r\n\t", want: "\r\n\r\n\t"},
		{name: "bare CR", gap: "\r\r\r  ", want: "\r\r  "},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, changed := oneBlankLine([]byte(test.gap))
			if !changed {
				t.Fatal("expected a whitespace gap to need fixing")
			}
			if got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
			if _, changed := oneBlankLine([]byte(got)); changed {
				t.Error("fix is not idempotent")
			}
		})
	}
}

func TestBlockSpacingRuleFixesOnlyWhitespaceGap(t *testing.T) {
	source := "resource \"a\" \"one\" {}\nresource \"a\" \"two\" {}\n"
	runner := helper.TestRunner(t, map[string]string{"main.tf": source})
	if err := NewBlockSpacingRule().Check(runner); err != nil {
		t.Fatal(err)
	}
	changes := runner.Changes()
	got := string(changes["main.tf"])
	if strings.Count(got, "resource ") != 2 {
		t.Fatalf("fix changed block content unexpectedly: %q", got)
	}
	if !strings.Contains(got, "{}\n\nresource") {
		t.Fatalf("fix did not insert exactly one blank line: %q", got)
	}
}

func TestBlockSpacingRuleFileStart(t *testing.T) {
	for _, test := range []struct {
		name, source, want string
		fix                bool
	}{
		{"blank lines", "\n \t\nlocals {}\n", "locals {}\n", true},
		{"CRLF before comment", " \r\n# Start here\r\nlocals {}\r\n", "# Start here\r\nlocals {}\r\n", true},
		{"only whitespace", " \n\t", "", true},
		{"only spaces", " \t", "", true},
		{"comment first", "# Start here\nlocals {}\n", "", false},
		{"empty file", "", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			runner := helper.TestRunner(t, map[string]string{"main.tf": test.source})
			if err := NewBlockSpacingRule().Check(runner); err != nil {
				t.Fatal(err)
			}
			got, fixed := runner.Changes()["main.tf"]
			if fixed != test.fix || string(got) != test.want {
				t.Fatalf("got %q (fixed: %t), want %q (fixed: %t)", got, fixed, test.want, test.fix)
			}
		})
	}
}
