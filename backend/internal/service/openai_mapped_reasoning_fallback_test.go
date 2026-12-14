package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestMappedOpenAIReasoningFallback(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	tests := []struct {
		name, from, target, effort, want string
		mapped                           bool
	}{
		{"same low", "gpt-6.3-astra", "gpt-6-luna", "low", "low", true},
		{"same max", "gpt-6.3-astra", "gpt-6-luna", "max", "max", true},
		{"luna none", "gpt-6.3-astra", "gpt-6-luna", "none", "none", true},
		{"old sol none", "gpt-6-luna", "gpt-6-sol", "none", "none", true},
		{"new sol none", "gpt-6-luna", "gpt-6.2-sol", "none", "xhigh", true},
		{"astra none", "gpt-6-luna", "gpt-6.3-astra", "none", "xhigh", true},
		{"minimal unsupported", "gpt-6-luna", "gpt-6.2-sol", "minimal", "xhigh", true},
		{"ultra fallback", "gpt-6.3-astra", "gpt-6-luna", "ultra", "xhigh", true},
		{"persistent fallback", "gpt-6.3-astra", "gpt-6-luna", "persistent", "xhigh", true},
		{"unmapped", "gpt-6.3-astra", "gpt-6.3-astra", "none", "none", false},
		{"no explicit mapping", "gpt-6-luna", "gpt-6.3-astra", "none", "none", false},
		{"unknown target", "gpt-6.3-astra", "unknown-target", "ultra", "ultra", true},
		{"invalid input", "gpt-6.3-astra", "gpt-6-luna", "typo", "typo", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, path := range []string{"reasoning.effort", "reasoning_effort"} {
				body := []byte(`{"model":"` + tt.from + `","reasoning":{"effort":"` + tt.effort + `"}}`)
				if path == "reasoning_effort" {
					body = []byte(`{"model":"` + tt.from + `","reasoning_effort":"` + tt.effort + `"}`)
				}
				got, changed, err := applyMappedOpenAIReasoningFallback(body, account, tt.from, tt.target, "", tt.mapped)
				require.NoError(t, err)
				require.Equal(t, tt.want, gjson.GetBytes(got, path).String())
				require.Equal(t, tt.from, gjson.GetBytes(got, "model").String())
				require.Equal(t, tt.effort != tt.want, changed)
				if !changed {
					require.Equal(t, body, got)
				}
			}
		})
	}
}

func TestMappedOpenAIReasoningFallbackPolicyAndMetadata(t *testing.T) {
	official := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	body := []byte(`{"model":"gpt-6-luna","reasoning":{"effort":"none"}}`)
	got, changed, err := applyMappedOpenAIReasoningFallback(body, official, "gpt-6-luna", "gpt-6.2-sol", "high", true)
	require.Error(t, err)
	require.False(t, changed)
	require.Equal(t, body, got)

	missing := []byte(`{"model":"gpt-6-luna"}`)
	got, changed, err = applyMappedOpenAIReasoningFallback(missing, official, "gpt-6-luna", "gpt-6.2-sol", "", true)
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, missing, got)

	custom := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"base_url": "https://provider.example/v1"}}
	yes := true
	custom.SetUpstreamModelMetadataSnapshot(UpstreamModelMetadataSnapshot{Models: map[string]UpstreamModelMetadata{
		"target":   {ID: "target", Reasoning: &yes, SupportedReasoningLevels: []string{"low", "high", "xhigh"}},
		"no-xhigh": {ID: "no-xhigh", Reasoning: &yes, SupportedReasoningLevels: []string{"low", "high"}},
	}})
	got, changed, err = applyMappedOpenAIReasoningFallback(body, custom, "gpt-6-luna", "target", "", true)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "xhigh", gjson.GetBytes(got, "reasoning.effort").String())
	got, changed, err = applyMappedOpenAIReasoningFallback(body, custom, "gpt-6-luna", "no-xhigh", "", true)
	require.Error(t, err)
	require.False(t, changed)
	require.Equal(t, body, got)
}
