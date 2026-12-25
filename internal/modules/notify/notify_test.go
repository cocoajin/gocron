package notify

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/ouqiang/gocron/internal/modules/logger"
)

func TestWebhookJSONEscaping(t *testing.T) {
	msg := Message{
		"task_id": 12,
		"name":    "中文\"<name> &amp;\n",
		"output":  strings.Repeat("\x00\t\r\n\"\\", 1500),
		"status":  "ok",
		"remark":  "test\n\", \"extra\":\"value",
	}
	const source = `{"id":{{.TaskId}},"name":"{{.TaskName}}","out":"{{.Result}}","status":"{{.Status}}","note":"{{.Remark}}"}`
	body, err := renderTemplate(source, msg, webhookJSON)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload) != 5 || payload["id"] != float64(12) || payload["name"] != msg["name"] ||
		payload["out"] != msg["output"] || payload["note"] != msg["remark"] || payload["status"] != msg["status"] {
		t.Fatal("webhook payload changed")
	}
}

func TestSlackAndMailEscaping(t *testing.T) {
	msg := Message{"name": "task", "output": "<tag>&\"\n\x02"}
	body, err := renderTemplate("<b>{{.TaskName}}</b> {{.Result}}", msg, mailHTML)
	if err != nil || !strings.HasPrefix(body, "<b>task</b> &lt;tag&gt;&amp;") {
		t.Fatalf("mail markup: %q %v", body, err)
	}
	text, err := renderTemplate("{{.Result}}", msg, slackText)
	if err != nil || text != msg["output"] {
		t.Fatalf("slack template: %q %v", text, err)
	}
	channel := "#test\"\n\\"
	var payload map[string]string
	if err = json.Unmarshal([]byte(new(Slack).format(text, channel)), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["channel"] != channel || payload["text"] != "&lt;tag&gt;&amp;\"\n\x02" {
		t.Fatalf("slack payload: %v", payload)
	}
	for _, format := range []templateFormat{mailHTML, slackText, webhookJSON} {
		for _, source := range []string{"{{", "partial{{index .TaskName 300}}"} {
			if body, err := renderTemplate(source, msg, format); err == nil || body != "" {
				t.Fatalf("invalid template accepted: %q, %v", body, err)
			}
		}
	}
}

type mockTransport func(*http.Request) (*http.Response, error)

func (f mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestNotificationRetryAndLogs(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "notify.log")
	logger.InitFileLogger(logPath)
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	const url = "https://example.invalid/path-secret"
	const content = `{"data":"task-secret"}`
	for _, statuses := range [][]int{{204}, {401}, {503, 202}, {429, 408, 200}} {
		calls := 0
		http.DefaultTransport = mockTransport(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			req.Body.Close()
			if err != nil || string(body) != content || req.Method != http.MethodPost {
				t.Error("unexpected request body or method")
			}
			calls++
			if calls > len(statuses) {
				t.Error("unexpected retry")
				return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
			}
			return &http.Response{StatusCode: statuses[calls-1], Body: io.NopCloser(strings.NewReader("response-secret"))}, nil
		})
		if len(statuses) == 1 {
			sendJSON("test", url, content)
		} else {
			// 用虚拟时间验证临时错误恢复，测试无需实际等待重试间隔。
			synctest.Test(t, func(*testing.T) { sendJSON("test", url, content) })
		}
		if calls != len(statuses) {
			t.Errorf("HTTP statuses %v: %d requests", statuses, calls)
		}
	}
	logs, err := os.ReadFile(logPath)
	if err != nil || !strings.Contains(string(logs), "401") || strings.Contains(string(logs), "secret") {
		t.Fatalf("notification failure log includes sensitive data or lacks status, err=%v", err)
	}
}
