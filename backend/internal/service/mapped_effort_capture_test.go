package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMappedEffortCapturePreservesExplicitClientValue(t *testing.T) {
	for _, effort := range []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra", "persistent"} {
		t.Run(effort, func(t *testing.T) {
			requested := CanonicalRequestedReasoningEffort([]byte(`{"reasoning":{"effort":"` + effort + `"}}`))
			require.NotNil(t, requested)
			require.Equal(t, effort, *requested)
			requestedFlat := CanonicalRequestedReasoningEffort([]byte(`{"reasoning_effort":"` + effort + `"}`))
			require.NotNil(t, requestedFlat)
			require.Equal(t, effort, *requestedFlat)
			requestedMap := CanonicalRequestedReasoningEffortFromReqBody(map[string]any{"reasoning": map[string]any{"effort": effort}})
			require.NotNil(t, requestedMap)
			require.Equal(t, effort, *requestedMap)
			ctx := WithRequestedReasoningEffort(context.Background(), *requested)
			require.Equal(t, effort, *RequestedReasoningEffortFromContext(ctx))

			meta := newOpenAIWSPassthroughUsageMeta("gpt-6.3-astra", nil)
			meta.captureRequestedReasoningEffort([]byte(`{"reasoning":{"effort":"` + effort + `"}}`))
			require.NotNil(t, meta.requestedReasoningEffort.Load())
			require.Equal(t, effort, *meta.requestedReasoningEffort.Load())
		})
	}
	require.Nil(t, CanonicalRequestedReasoningEffort([]byte(`{"reasoning":{"effort":"typo"}}`)))
	require.Nil(t, CanonicalRequestedReasoningEffort([]byte(`{"model":"gpt-6.3-astra"}`)))
}
