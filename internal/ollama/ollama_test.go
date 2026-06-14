package ollama

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGenerateRequestShape(t *testing.T) {
	var got generateRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/generate" {
			t.Errorf("path = %s, want /api/generate", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		json.NewEncoder(w).Encode(generateResponse{Response: "ok"})
	}))
	defer srv.Close()

	if _, err := New(srv.URL, 0.05, 0.95).Generate(context.Background(), "qwen2.5-coder:7b", "sys", "usr"); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if got.Stream {
		t.Error("stream must be false (Ollama streams newline-delimited JSON otherwise)")
	}
	if got.Model != "qwen2.5-coder:7b" {
		t.Errorf("model = %q, want qwen2.5-coder:7b", got.Model)
	}
	if got.System != "sys" {
		t.Errorf("system = %q, want sys", got.System)
	}
	if got.Prompt != "usr" {
		t.Errorf("prompt = %q, want usr", got.Prompt)
	}
	if got.Options["temperature"] != 0.05 {
		t.Errorf("temperature = %v, want 0.05", got.Options["temperature"])
	}
	if got.Options["top_p"] != 0.95 {
		t.Errorf("top_p = %v, want 0.95", got.Options["top_p"])
	}
}

func TestGenerateSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(generateResponse{Response: "translated prompt"})
	}))
	defer srv.Close()

	out, err := New(srv.URL, 0.05, 0.95).Generate(context.Background(), "m", "s", "p")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if out != "translated prompt" {
		t.Errorf("out = %q, want %q", out, "translated prompt")
	}
}

func TestGenerateErrorStatus(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		body         string
		wantNotFound bool
	}{
		{"404 with model-not-found body", http.StatusNotFound, `{"error":"model 'm' not found, try pulling it first"}`, true},
		{"non-404 model-not-found body", http.StatusBadRequest, `{"error":"model 'm' not found"}`, true},
		{"404 wrong endpoint path (non-JSON)", http.StatusNotFound, "404 page not found", false},
		{"500 server error", http.StatusInternalServerError, `{"error":"internal"}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			_, err := New(srv.URL, 0.05, 0.95).Generate(context.Background(), "m", "s", "p")
			if err == nil {
				t.Fatal("Generate() = nil error, want error")
			}
			if got := errors.Is(err, ErrModelNotFound); got != tt.wantNotFound {
				t.Errorf("errors.Is(err, ErrModelNotFound) = %v, want %v (err: %v)", got, tt.wantNotFound, err)
			}
		})
	}
}

func TestGenerateContextDeadline(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := New(srv.URL, 0.05, 0.95).Generate(ctx, "m", "s", "p")
	if !errors.Is(err, ErrEndpointUnreachable) {
		t.Errorf("err = %v, want ErrEndpointUnreachable", err)
	}
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Errorf("ctx.Err() = %v, want context.DeadlineExceeded", ctx.Err())
	}
}

func TestGenerateEndpointUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	_, err := New(url, 0.05, 0.95).Generate(context.Background(), "m", "s", "p")
	if !errors.Is(err, ErrEndpointUnreachable) {
		t.Errorf("err = %v, want ErrEndpointUnreachable", err)
	}
}

func TestListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("path = %s, want /api/tags", r.URL.Path)
		}
		w.Write([]byte(`{"models":[{"name":"qwen2.5:7b"},{"name":"llama3:8b"}]}`))
	}))
	defer srv.Close()

	models, err := New(srv.URL, 0.05, 0.95).ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	want := []string{"qwen2.5:7b", "llama3:8b"}
	if len(models) != len(want) {
		t.Fatalf("models = %v, want %v", models, want)
	}
	for i := range want {
		if models[i] != want[i] {
			t.Errorf("models[%d] = %q, want %q", i, models[i], want[i])
		}
	}
}

func TestListModelsEndpointUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	_, err := New(url, 0.05, 0.95).ListModels(context.Background())
	if !errors.Is(err, ErrEndpointUnreachable) {
		t.Errorf("err = %v, want ErrEndpointUnreachable", err)
	}
}

func TestNewTrimsTrailingSlash(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		json.NewEncoder(w).Encode(generateResponse{Response: "ok"})
	}))
	defer srv.Close()

	if _, err := New(srv.URL+"/", 0.05, 0.95).Generate(context.Background(), "m", "s", "p"); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if path != "/api/generate" {
		t.Errorf("path = %q, want /api/generate", path)
	}
}
