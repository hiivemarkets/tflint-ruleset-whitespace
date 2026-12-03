package main

import (
	"github.com/terraform-linters/tflint-plugin-sdk/plugin"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/hiivemarkets/tflint-ruleset-whitespace/rules"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{
		RuleSet: &tflint.BuiltinRuleSet{
			Name:    "whitespace",
			Version: "1.0.0",
			Rules:   []tflint.Rule{rules.NewBlockSpacingRule()},
		},
	})
}
