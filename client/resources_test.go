package client_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/client"
	"github.com/AgoraIO/agora-agents-go/v3/option"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) Do(r *http.Request) (*http.Response, error) { return f(r) }

func TestProjectResources(t *testing.T) {
	var paths []string
	mock := transport(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	c := client.NewClient(option.WithToken("token"), option.WithHTTPClient(mock)).ForAppID("app")
	if c.Agents == nil || c.Sessions == nil || c.Secrets == nil || c.Numbers == nil || c.Campaigns == nil {
		t.Fatal("missing project resource")
	}
	ctx := context.Background()
	if _, err := c.Agents.Get(ctx, "saved"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Sessions.Get(ctx, "run"); err != nil {
		t.Fatal(err)
	}
	const prefix = "GET /conversational-ai/v1/projects/app/"
	if len(paths) != 2 || paths[0] != prefix+"agents/saved" || paths[1] != prefix+"sessions/run" {
		t.Fatalf("unexpected requests %v", paths)
	}
}
