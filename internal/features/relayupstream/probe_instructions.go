package relayupstream

import "github.com/SPHINX998/degrade-check/internal/pkg/openai"

// probeInstructions returns the OpenAI Codex CLI base prompt used on /v1/responses.
func probeInstructions(string) string {
	return openai.DefaultInstructions
}
