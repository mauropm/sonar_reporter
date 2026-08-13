package sonar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/system/status" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"243B8A4D-AZ_3Ld3Zqg-wf7IpgDEb","version":"26.8.0.126808","status":"UP"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token", false)
	ctx := context.Background()

	status, err := client.GetStatus(ctx)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}

	if status.Version != "26.8.0.126808" {
		t.Errorf("unexpected version: %s", status.Version)
	}

	if status.Status != "UP" {
		t.Errorf("unexpected status: %s", status.Status)
	}
}

func TestGetProject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/projects/search" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"components": [
				{
					"key": "test-project",
					"name": "Test Project",
					"qualifier": "TRK",
					"visibility": "public"
				}
			],
			"paging": {"pageIndex": 1, "pageSize": 500, "total": 1}
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token", false)
	ctx := context.Background()

	project, err := client.GetProject(ctx, "test-project")
	if err != nil {
		t.Fatalf("GetProject failed: %v", err)
	}

	if project.Key != "test-project" {
		t.Errorf("unexpected project key: %s", project.Key)
	}

	if project.Name != "Test Project" {
		t.Errorf("unexpected project name: %s", project.Name)
	}
}

func TestGetProjectNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"components": [], "paging": {"pageIndex": 1, "pageSize": 500, "total": 0}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token", false)
	ctx := context.Background()

	_, err := client.GetProject(ctx, "nonexistent")
	if err == nil {
		t.Fatalf("expected error for nonexistent project")
	}
}

func TestAuthentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, _, ok := r.BasicAuth()
		if !ok || username != "valid-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"test","version":"26.8.0.126808","status":"UP"}`))
	}))
	defer server.Close()

	// Test with valid token
	client := NewClient(server.URL, "valid-token", false)
	ctx := context.Background()
	status, err := client.GetStatus(ctx)
	if err != nil {
		t.Fatalf("GetStatus with valid token failed: %v", err)
	}
	if status == nil {
		t.Fatalf("expected status, got nil")
	}

	// Test with invalid token
	client = NewClient(server.URL, "invalid-token", false)
	_, err = client.GetStatus(ctx)
	if err == nil {
		t.Fatalf("expected authentication error with invalid token")
	}
}
