package cursorhook

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	collectortracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

func TestMaskRequiresExplicitOptOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	for value, want := range map[string]bool{
		"false": false, "\"FALSE\"": false, "true": true,
		"null": true, "0": true, "\"\"": true, "\"flase\"": true,
	} {
		data := []byte("{\"CURSOR_OTEL_MASK_PROMPTS\":" + value + "}")
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := fromFile(path)
		if err != nil || cfg.MaskPrompts != want {
			t.Errorf("valor %s, máscara %v, esperado %v, erro %v", value, cfg.MaskPrompts, want, err)
		}
	}
}

func TestPrivateFailureOverOTLP(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("TEMP", t.TempDir())
	received := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/traces" || r.Header.Get("Content-Type") != "application/x-protobuf" {
			t.Error("requisição OTLP inesperada")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		received <- body
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := Config{Endpoint: server.URL, Protocol: "http/protobuf", ServiceName: "cursor-agent", MaskPrompts: true, Timeout: 5}
	_, err := ProcessHook(cfg, map[string]interface{}{
		"hook_event_name": "postToolUseFailure", "tool_name": "consulta",
		"error": "MARCADOR_ERRO", "tool_input": "MARCADOR_ENTRADA",
		"extra": map[string]interface{}{"field": "MARCADOR_EXTRA"},
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case body := <-received:
		if bytes.Contains(body, []byte("MARCADOR_")) {
			t.Fatal("conteúdo sensível chegou ao receptor")
		}
		var batch collectortracepb.ExportTraceServiceRequest
		if err := proto.Unmarshal(body, &batch); err != nil {
			t.Fatal(err)
		}
		if len(batch.ResourceSpans) != 1 || len(batch.ResourceSpans[0].ScopeSpans) != 1 ||
			len(batch.ResourceSpans[0].ScopeSpans[0].Spans) != 1 {
			t.Fatal("esperado um único span")
		}
		span := batch.ResourceSpans[0].ScopeSpans[0].Spans[0]
		if span.GetStatus().GetCode() != tracepb.Status_STATUS_CODE_ERROR {
			t.Fatal("status de falha ausente")
		}
		for _, attr := range span.Attributes {
			if attr.Key == "gen_ai.tool.name" && attr.Value.GetStringValue() == "consulta" {
				return
			}
		}
		t.Fatal("nome da ferramenta ausente")
	default:
		t.Fatal("nenhuma exportação")
	}
}
