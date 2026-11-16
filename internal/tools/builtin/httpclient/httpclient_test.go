package httpclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPClientTool_Info(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ID {
		t.Errorf("expected ID %q, got %q", ID, info.ID)
	}
	if info.Name != Name {
		t.Errorf("expected Name %q, got %q", Name, info.Name)
	}
	if len(info.Tags) == 0 {
		t.Error("expected tags to not be empty")
	}
}

func TestHTTPClientTool_Run_GET(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.Header.Get("X-Custom-Test") != "test-val" {
			t.Errorf("expected header X-Custom-Test=test-val, got %s", r.Header.Get("X-Custom-Test"))
		}
		if r.URL.Query().Get("user") != "alice" {
			t.Errorf("expected query param user=alice, got %s", r.URL.Query().Get("user"))
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "xyz123"})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok"}`))
	}))
	defer ts.Close()

	tool := New()
	payload := RequestPayload{
		Method: "GET",
		URL:    ts.URL,
		QueryParams: []KeyValuePair{
			{Key: "user", Value: "alice", Enabled: true},
			{Key: "ignored", Value: "none", Enabled: false},
		},
		Headers: []KeyValuePair{
			{Key: "X-Custom-Test", Value: "test-val", Enabled: true},
		},
	}
	bytes, _ := json.Marshal(payload)
	resAny, err := tool.Run(context.Background(), string(bytes))
	if err != nil {
		t.Fatalf("unexpected run error: %v", err)
	}

	res, ok := resAny.(*ResponseResult)
	if !ok {
		t.Fatalf("expected *ResponseResult, got %T", resAny)
	}

	if !res.Success {
		t.Fatalf("expected success, got error: %s", res.ErrorMessage)
	}
	if res.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", res.StatusCode)
	}
	if len(res.Cookies) == 0 || res.Cookies[0].Name != "session" {
		t.Errorf("expected cookie session, got %v", res.Cookies)
	}
	if res.Timing.TotalDurationMs < 0 {
		t.Errorf("invalid total timing: %d", res.Timing.TotalDurationMs)
	}
}

func TestHTTPClientTool_Run_POST_JSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer secret_token_123" {
			t.Errorf("expected bearer token, got %s", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"created":true}`))
	}))
	defer ts.Close()

	tool := New()
	payload := RequestPayload{
		Method:      "POST",
		URL:         ts.URL,
		BodyType:    "json",
		RawBody:     `{"name":"http-test"}`,
		AuthType:    "bearer",
		BearerToken: "secret_token_123",
	}
	bytes, _ := json.Marshal(payload)
	resAny, err := tool.Run(context.Background(), string(bytes))
	if err != nil {
		t.Fatalf("unexpected run error: %v", err)
	}

	res, ok := resAny.(*ResponseResult)
	if !ok {
		t.Fatalf("expected *ResponseResult, got %T", resAny)
	}
	if !res.Success || res.StatusCode != 201 {
		t.Errorf("expected status 201, got %d (err: %s)", res.StatusCode, res.ErrorMessage)
	}
}

func TestHTTPClientTool_Cancel(t *testing.T) {
	blockCh := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-blockCh
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer ts.Close()
	defer close(blockCh)

	tool := New()
	reqID := "test_cancel_123"
	payload := RequestPayload{
		RequestID: reqID,
		Method:    "GET",
		URL:       ts.URL,
	}
	bytes, _ := json.Marshal(payload)

	doneCh := make(chan *ResponseResult, 1)
	errCh := make(chan error, 1)
	go func() {
		resAny, err := tool.Run(context.Background(), string(bytes))
		if err != nil {
			errCh <- err
			return
		}
		doneCh <- resAny.(*ResponseResult)
	}()

	// 稍微等待请求发起并注册 CancelFunc
	time.Sleep(50 * time.Millisecond)

	// 发起取消
	cancelPayload := RequestPayload{
		Action:    "cancel",
		RequestID: reqID,
	}
	cancelBytes, _ := json.Marshal(cancelPayload)
	_, err := tool.Run(context.Background(), string(cancelBytes))
	if err != nil {
		t.Fatalf("unexpected cancel error: %v", err)
	}

	select {
	case res := <-doneCh:
		if res.Success {
			t.Errorf("expected request to be canceled, got success")
		}
		if res.ErrorMessage != "请求已被用户取消" {
			t.Errorf("expected '请求已被用户取消', got %q", res.ErrorMessage)
		}
	case err := <-errCh:
		t.Fatalf("unexpected error: %v", err)
	}
}
