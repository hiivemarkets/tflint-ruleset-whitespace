# TFLint Whitespace Ruleset

Check whitespace in native Terraform `.tf` files with TFLint 0.63.1 or later.

## Installation

Add this to `.tflint.hcl`, then run `tflint --init` after the release is available.

```hcl
plugin "whitespace" {
  enabled   = true
  version   = "0.1.0"
  source    = "github.com/hiivemarkets/tflint-ruleset-whitespace"
  signature = "attestation"
}
```

`whitespace_block_spacing` rejects leading blank lines and requires exactly one blank line between adjacent sibling blocks, including nested blocks. It leaves gaps with comments or attributes alone. Run `tflint --fix --only=whitespace_block_spacing` to fix violations.

## Local development

Run `make test` and `make build` with Go 1.26.4 or later. To test the local binary in a Terraform module, set `TFLINT_PLUGIN_DIR` to the absolute path of this checkout and omit `version`, `source`, and `signature` from the plugin block.
