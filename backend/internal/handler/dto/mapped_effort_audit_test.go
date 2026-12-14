package dto

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestMappedEffortAuditShowsClientEffort(t *testing.T) {
	for _, effort := range []string{"none", "minimal", "low", "medium", "high", "max", "ultra", "persistent"} {
		t.Run(effort, func(t *testing.T) {
			body := []byte(`{"model":"gpt-6.3-astra","reasoning":{"effort":"` + effort + `"}}`)
			requested := service.CanonicalRequestedReasoningEffort(body)
			require.NotNil(t, requested)
			require.Equal(t, effort, *requested)
			effective := "xhigh"
			log := &service.UsageLog{
				Model:                    "gpt-6.3-astra",
				ReasoningEffort:          &effective,
				RequestedReasoningEffort: requested,
			}
			userDTO := UsageLogFromService(log)
			adminDTO := UsageLogFromServiceAdmin(log)
			require.NotNil(t, adminDTO.ReasoningEffort)
			require.Equal(t, effort, *adminDTO.ReasoningEffort)
			require.NotNil(t, adminDTO.UpstreamReasoningEffort)
			require.Equal(t, effective, *adminDTO.UpstreamReasoningEffort)
			require.NotNil(t, userDTO.ReasoningEffort)
			require.Equal(t, effort, *userDTO.ReasoningEffort)
			data, err := json.Marshal(adminDTO)
			require.NoError(t, err)
			require.Contains(t, string(data), `"reasoning_effort":"`+effort+`"`)
			require.Contains(t, string(data), `"upstream_reasoning_effort":"xhigh"`)
		})
	}
	require.Nil(t, service.CanonicalRequestedReasoningEffort([]byte(`{"reasoning":{"effort":"typo"}}`)))
}
