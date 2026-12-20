// Package openai holds the base instructions carried on the Responses API fingerprint challenge.
// The embedded prompt (instructions.txt) is sourced verbatim from openai/codex
// (codex-rs/core/gpt_5_codex_prompt.md) under Apache-2.0; see THIRD_PARTY_LICENSES.md.
package openai

import _ "embed"

// DefaultInstructions are the OpenAI Codex CLI base instructions used for /v1/responses challenges.
//
//go:embed instructions.txt
var DefaultInstructions string
