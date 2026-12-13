package cursorhook

import (
	"strings"
	"testing"

	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

func TestPrivateHookAttributes(t *testing.T) {
	for _, event := range []string{"postToolUseFailure", "errorOccurred", "beforeSubmitPrompt", "subagentStart", "afterShellExecution"} {
		t.Run(event, func(t *testing.T) {
			input := map[string]interface{}{
				"prompt": "sigilo", "error": "sigilo", "message": "sigilo",
				"transcript_path": "/home/sigilo/t", "user_email": "sigilo@example.org",
				"workspace_roots": []interface{}{"/home/sigilo/app"},
				"subagent_task":   "sigilo", "cwd": "/home/sigilo",
				"extra":     map[string]interface{}{"header": "sigilo"},
				"tool_name": "consulta", "tool_output": "sigilo",
			}
			span := Span{Attributes: map[string]interface{}{}}
			addHookAttributes(&span, Config{MaskPrompts: true}, input, event, "id", "run", nil)
			if strings.Contains(jsonStr(span.Attributes)+span.StatusMessage, "sigilo") {
				t.Fatal("conteúdo sensível exportado")
			}
			if _, found := span.Attributes["langsmith.metadata.raw_event"]; found {
				t.Fatal("evento bruto presente")
			}
			if input["message"] != "sigilo" {
				t.Fatal("entrada alterada")
			}
			if event == "postToolUseFailure" && (span.StatusCode != tracepb.Status_STATUS_CODE_ERROR || span.Attributes["gen_ai.tool.name"] != "consulta") {
				t.Fatal("diagnóstico de falha perdido")
			}
		})
	}
}

func TestPrivacyDefaultsAndExplicitOptOut(t *testing.T) {
	t.Setenv("CURSOR_OTEL_MASK_PROMPTS", "")
	if !fromEnv().MaskPrompts {
		t.Fatal("proteção desativada por padrão")
	}
	t.Setenv("CURSOR_OTEL_MASK_PROMPTS", "false")
	span := Span{Attributes: map[string]interface{}{}}
	addHookAttributes(&span, fromEnv(), map[string]interface{}{"prompt": "demo"}, "beforeSubmitPrompt", "id", "run", nil)
	if span.Attributes["gen_ai.prompt.0.content"] != "demo" {
		t.Fatal("opção explícita ignorada")
	}
}
