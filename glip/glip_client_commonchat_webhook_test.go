package glip

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grokify/commonchat"
	"github.com/valyala/fasthttp"
)

func TestGlipWebhookErrorStatus(t *testing.T) {
	const failure = `{"status":"error","error":"Invalid Custom payload"}`
	for _, tt := range []struct {
		body    string
		status  int
		options map[string]any
		want    int
	}{
		{failure, 200, nil, 200},
		{failure, 200, map[string]any{"webhookErrorAsBadRequest": true}, 400},
		{`{"status":"ok"}`, 200, map[string]any{"webhookErrorAsBadRequest": true}, 200},
		{"invalid", 200, map[string]any{"webhookErrorAsBadRequest": true}, 200},
		{failure, 503, map[string]any{"webhookErrorAsBadRequest": true}, 503},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tt.status)
			_, _ = w.Write([]byte(tt.body))
		}))
		adapter := NewGlipAdapter(srv.URL+"/fixture", nil)
		adapter.CommonConverter.Config.ActivityIncludeIntegrationName = true
		adapter.CommonConverter.Config.IntegrationName = "Example"
		req, res, err := adapter.SendMessage(commonchat.Message{Activity: "Alert"}, nil, tt.options)
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode() != tt.want || string(res.Body()) != tt.body {
			t.Errorf("response %d %q, want %d %q", res.StatusCode(), res.Body(), tt.want, tt.body)
		}
		if !bytes.Contains(req.Body(), []byte("Alert (Example)")) {
			t.Errorf("missing integration name in %s", req.Body())
		}
		if string(res.Header.StatusMessage()) != http.StatusText(tt.want) {
			t.Errorf("status message %q, want %q", res.Header.StatusMessage(), http.StatusText(tt.want))
		}
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(res)
	}
}
