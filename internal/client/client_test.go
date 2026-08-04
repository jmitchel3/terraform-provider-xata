package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestCreateProject(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.EscapedPath() != "/organizations/org%2Fone/projects" {
			t.Errorf("path = %s, want escaped organization path", r.URL.EscapedPath())
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "terraform-provider-xata/test" {
			t.Errorf("User-Agent = %q", got)
		}
		var body ProjectWrite
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Name == nil || *body.Name != "catalog" {
			t.Errorf("request name = %#v", body.Name)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"p1","name":"catalog","createdAt":"now","updatedAt":"now","configuration":{"scaleToZero":{"baseBranches":{"enabled":false,"inactivityPeriodMinutes":30},"childBranches":{"enabled":true,"inactivityPeriodMinutes":15}}}}`))
	}))
	defer server.Close()

	apiClient, err := New("secret", server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	name := "catalog"
	project, err := apiClient.CreateProject(context.Background(), "org/one", ProjectWrite{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	if project.ID != "p1" || project.Name != name {
		t.Fatalf("unexpected project: %#v", project)
	}
}

func TestListInstanceTypesPreservesQueryString(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/organizations/org/instanceTypes" {
			t.Errorf("path = %q", got)
		}
		if got := r.URL.Query().Get("region"); got != "us-east-1/private" {
			t.Errorf("region = %q", got)
		}
		_, _ = w.Write([]byte(`{"instanceTypes":[]}`))
	}))
	defer server.Close()

	apiClient, err := New("secret", server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := apiClient.ListInstanceTypes(context.Background(), "org", "us-east-1/private"); err != nil {
		t.Fatal(err)
	}
}

func TestGetBranchCredentials(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/organizations/org/projects/project/branches/branch/credentials" {
			t.Errorf("path = %q", got)
		}
		if got := r.URL.Query().Get("username"); got != "app/user" {
			t.Errorf("username = %q", got)
		}
		_, _ = w.Write([]byte(`{"username":"app/user","password":"secret","hostname":"db.example.com","port":5432,"dbname":"xata","connectionString":"postgresql://example"}`))
	}))
	defer server.Close()

	apiClient, err := New("secret", server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	credentials, err := apiClient.GetBranchCredentials(context.Background(), "org", "project", "branch", "app/user")
	if err != nil {
		t.Fatal(err)
	}
	if credentials.Password != "secret" || credentials.Port != 5432 || credentials.Database != "xata" {
		t.Fatalf("unexpected credentials: %#v", credentials)
	}
}

func TestAPIErrorAndNotFound(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("not_found") == "true" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"invalid branch configuration"}`))
	}))
	defer server.Close()

	apiClient, err := New("secret", server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	err = apiClient.do(context.Background(), http.MethodGet, "/failure", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest || apiErr.Message != "invalid branch configuration" {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := apiClient.do(context.Background(), http.MethodGet, "/failure?not_found=true", nil, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	} else if err.Error() == ErrNotFound.Error() {
		t.Fatalf("not-found error did not preserve API response detail: %v", err)
	}
}

func TestDeleteOrganizationAPIKey(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		var body struct {
			IDs []string `json:"ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(body.IDs, []string{"key-1"}) {
			t.Errorf("ids = %#v", body.IDs)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	apiClient, err := New("secret", server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := apiClient.DeleteOrganizationAPIKey(context.Background(), "org", "key-1"); err != nil {
		t.Fatal(err)
	}
}

func TestNewRejectsInvalidEndpoint(t *testing.T) {
	t.Parallel()
	if _, err := New("secret", "ftp://api.example.com", "test"); err == nil {
		t.Fatal("expected endpoint validation error")
	}
	if _, err := New("", "https://api.example.com", "test"); err == nil {
		t.Fatal("expected token validation error")
	}
}

func TestBranchImageUpdateIsIsolated(t *testing.T) {
	t.Parallel()
	image := "postgres:17.8"
	payload, err := json.Marshal(BranchUpdateDetails{Image: &image})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 1 || body["image"] != image {
		t.Fatalf("image update payload = %s, want only image", payload)
	}
}

func TestBranchUpdateCanClearCollections(t *testing.T) {
	t.Parallel()
	parameters := map[string]string{}
	libraries := []string{}
	payload, err := json.Marshal(BranchUpdateDetails{
		PostgresConfigurationParameters: &parameters,
		PreloadLibraries:                &libraries,
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["postgresConfigurationParameters"]; !ok {
		t.Fatalf("payload %s omits postgresConfigurationParameters", payload)
	}
	if _, ok := body["preloadLibraries"]; !ok {
		t.Fatalf("payload %s omits preloadLibraries", payload)
	}
}
