package service

import (
	"fmt"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// officialMappedOpenAIFixedEfforts describes fixed wire values, not client
// workflow choices (ultra/persistent). Keep it separate from model routing.
func officialMappedOpenAIFixedEfforts(model string) []string {
	switch canonicalizeOpenAIModelAliasSpelling(model) {
	case "gpt-6-luna", "gpt-6-sol", "gpt-6.1-terra":
		return []string{"none", "low", "medium", "high", "xhigh", "max"}
	case "gpt-6", "gpt-6-astra", "gpt-6.1-sol", "gpt-6.2-sol", "gpt-6.2-astra", "gpt-6.3-astra":
		return []string{"low", "medium", "high", "xhigh", "max"}
	default:
		return nil
	}
}

// mappedOpenAIReasoningLevels uses documented API capabilities for known
// official models, and explicit account metadata for compatible providers.
// Unknown capabilities must not be guessed from the client-facing alias.
func mappedOpenAIReasoningLevels(account *Account, target string) []string {
	if account == nil || account.Platform != PlatformOpenAI {
		return nil
	}
	if isOfficialOpenAICodexAccount(account) {
		if levels := officialMappedOpenAIFixedEfforts(target); len(levels) != 0 {
			return levels
		}
	}
	metadata, ok := account.GetUpstreamModelMetadata(target)
	if !ok {
		return nil
	}
	if metadata.Reasoning != nil && !*metadata.Reasoning {
		return []string{"none"}
	}
	var fixed []string
	for _, level := range normalizeReasoningLevels(metadata.SupportedReasoningLevels) {
		if level != "ultra" {
			fixed = append(fixed, level)
		}
	}
	return fixed
}

// applyMappedOpenAIReasoningFallback is called only after a concrete mapping
// target has been resolved. It does not change models or selection policy.
// Missing effort stays missing, unknown capabilities stay unchanged, and
// unsupported fixed/workflow values use xhigh only when the target accepts it.
func applyMappedOpenAIReasoningFallback(body []byte, account *Account, requested, target, maxEffort string, mapped bool) ([]byte, bool, error) {
	requested, target = strings.TrimSpace(requested), strings.TrimSpace(target)
	if !mapped || requested == "" || target == "" || strings.EqualFold(requested, target) {
		return body, false, nil
	}
	levels := mappedOpenAIReasoningLevels(account, target)
	if len(levels) == 0 {
		return body, false, nil
	}
	result := body
	changed := false
	for _, path := range []string{"reasoning.effort", "reasoning_effort"} {
		field := gjson.GetBytes(result, path)
		if !field.Exists() || field.Type != gjson.String {
			continue
		}
		raw := strings.ToLower(strings.TrimSpace(field.String()))
		if raw == "" {
			continue
		}
		canonical := normalizeReasoningLevel(raw)
		if canonical == "" && raw != "persistent" {
			continue // do not turn typos/unknown values into expensive requests
		}
		if canonical != "" && stringSliceContains(levels, canonical) {
			continue
		}
		if !stringSliceContains(levels, "xhigh") {
			return body, false, fmt.Errorf("mapped model %s does not support reasoning effort %s or xhigh fallback", target, raw)
		}
		if rank, capped := reasoningEffortRank(maxEffort); capped {
			xhighRank, _ := reasoningEffortRank("xhigh")
			if rank < xhighRank {
				return body, false, &ReasoningEffortOverLimitError{Requested: "xhigh", Max: NormalizeMaxReasoningEffort(maxEffort)}
			}
		}
		next, err := sjson.SetBytes(result, path, "xhigh")
		if err != nil {
			return body, false, err
		}
		result = next
		changed = true
	}
	return result, changed, nil
}

func mappedOpenAIReasoningMax(group *Group) string {
	if group == nil {
		return ""
	}
	return group.MaxReasoningEffort
}
