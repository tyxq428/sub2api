package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestMappedOpenAIReasoningFallbackHTTPForward(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name, source, target, effort, want string
	}{
		{"unsupported none", "gpt-6-luna", "gpt-6.2-sol", "none", "xhigh"},
		{"supported none", "gpt-6.3-astra", "gpt-6-luna", "none", "none"},
		{"supported max", "gpt-6.3-astra", "gpt-6-luna", "max", "max"},
		{"unsupported ultra", "gpt-6.3-astra", "gpt-6-luna", "ultra", "xhigh"},
		{"unsupported persistent", "gpt-6.3-astra", "gpt-6-luna", "persistent", "xhigh"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			group := &Group{Platform: PlatformOpenAI, ModelAllowlist: GroupModelAllowlist{
				ModelMapping: map[string]string{tt.source: tt.target},
			}}
			mapping := ResolveGroupMappingWithoutChannel(group, tt.source)
			require.True(t, mapping.Mapped)
			require.Equal(t, tt.target, mapping.MappedModel)
			clientBody := []byte(`{"model":"` + tt.source + `","stream":false,"input":"hello","reasoning":{"effort":"` + tt.effort + `"}}`)
			forwardBody := ReplaceModelInBody(clientBody, mapping.MappedModel)
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"id":"resp_fallback","object":"response","model":"` + tt.target + `","status":"completed","output":[],"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}`)),
			}}
			cfg := &config.Config{}
			cfg.Security.URLAllowlist.Enabled = false
			svc := &OpenAIGatewayService{cfg: cfg, httpUpstream: upstream}
			account := &Account{
				ID: 99, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Concurrency: 1,
				Credentials: map[string]any{"api_key": "sk-test", "base_url": "https://api.openai.com/v1"},
				Extra:       map[string]any{"use_responses_api": true},
			}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			req := httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
			requested := CanonicalRequestedReasoningEffort(clientBody)
			require.NotNil(t, requested)
			req = req.WithContext(WithRequestedReasoningEffort(req.Context(), *requested))
			req = req.WithContext(WithOpenAIManualResponseModelAlias(req.Context(), tt.source, tt.target))
			c.Request = req
			SetOpenAIClientTransport(c, OpenAIClientTransportHTTP)

			result, err := svc.Forward(context.Background(), c, account, forwardBody)
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, tt.target, gjson.GetBytes(upstream.lastBody, "model").String())
			require.Equal(t, tt.want, gjson.GetBytes(upstream.lastBody, "reasoning.effort").String())
			require.NotNil(t, result.ReasoningEffort)
			require.Equal(t, tt.want, *result.ReasoningEffort)
			require.NotNil(t, RequestedReasoningEffortFromContext(c.Request.Context()))
			require.Equal(t, tt.effort, *RequestedReasoningEffortFromContext(c.Request.Context()))
			require.Equal(t, tt.target, result.UpstreamModel)
			require.Equal(t, tt.source, gjson.Get(rec.Body.String(), "model").String())
			require.Equal(t, tt.effort, gjson.GetBytes(clientBody, "reasoning.effort").String())
			require.Equal(t, tt.effort, gjson.GetBytes(forwardBody, "reasoning.effort").String())
			require.Equal(t, tt.target, group.ModelAllowlist.ModelMapping[tt.source])
		})
	}
}
