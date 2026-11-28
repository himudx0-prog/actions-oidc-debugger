package actionsoidc

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

// sampleClaims mirrors the claims of a GitHub Actions OIDC token.
var sampleClaims = jwt.MapClaims{
	"jti":                   "6f4a4d6e-2a3b-4c5d-8e9f-0a1b2c3d4e5f",
	"sub":                   "repo:octo-org/octo-repo:ref:refs/heads/main",
	"aud":                   "https://github.com/octo-org",
	"ref":                   "refs/heads/main",
	"sha":                   "d6f3a1b2c3d4e5f60718293a4b5c6d7e8f901234",
	"repository":            "octo-org/octo-repo",
	"repository_owner":      "octo-org",
	"repository_owner_id":   "123456",
	"repository_id":         "654321",
	"repository_visibility": "private",
	"run_id":                "9876543210",
	"run_number":            "42",
	"run_attempt":           "1",
	"actor":                 "octocat",
	"actor_id":              "583231",
	"workflow":              "CI",
	"workflow_ref":          "octo-org/octo-repo/.github/workflows/ci.yml@refs/heads/main",
	"workflow_sha":          "d6f3a1b2c3d4e5f60718293a4b5c6d7e8f901234",
	"job_workflow_ref":      "octo-org/octo-repo/.github/workflows/ci.yml@refs/heads/main",
	"job_workflow_sha":      "d6f3a1b2c3d4e5f60718293a4b5c6d7e8f901234",
	"head_ref":              "",
	"base_ref":              "",
	"event_name":            "push",
	"ref_type":              "branch",
	"ref_protected":         "true",
	"environment":           "production",
	"runner_environment":    "github-hosted",
	"iss":                   "https://token.actions.githubusercontent.com",
	"nbf":                   1700000000,
	"exp":                   1700000600,
	"iat":                   1700000300,
}

func sampleToken(b *testing.B) string {
	b.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, sampleClaims).SignedString([]byte("benchmark-key"))
	if err != nil {
		b.Fatal(err)
	}
	return token
}

func BenchmarkBuildTokenURL(b *testing.B) {
	const tokenURL = "https://pipelines.actions.githubusercontent.com/abc123/00000000-0000-0000-0000-000000000000/_apis/distributedtask/hubs/Actions/plans/11111111-1111-1111-1111-111111111111/jobs/22222222-2222-2222-2222-222222222222/idtoken?api-version=2.0"
	for b.Loop() {
		if _, err := NewActionsOIDCClient(tokenURL, "https://github.com/octo-org", "request-token"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParse(b *testing.B) {
	value := sampleToken(b)
	for b.Loop() {
		j := ActionsJWT{Value: value}
		j.Parse()
		if j.ParsedToken == nil {
			b.Fatal("token was not parsed")
		}
	}
}

func BenchmarkPrettyPrintClaims(b *testing.B) {
	j := ActionsJWT{Value: sampleToken(b)}
	j.Parse()
	for b.Loop() {
		if j.PrettyPrintClaims() == "" {
			b.Fatal("no claims printed")
		}
	}
}

// BenchmarkGetJWTAndPrint runs the full flow of the CLI against a local
// HTTP server that stands in for the GitHub Actions token endpoint.
func BenchmarkGetJWTAndPrint(b *testing.B) {
	body, err := json.Marshal(map[string]any{"count": 1, "value": sampleToken(b)})
	if err != nil {
		b.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer request-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	defer server.Close()

	c, err := NewActionsOIDCClient(server.URL+"/idtoken?api-version=2.0", "https://github.com/octo-org", "request-token")
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		j, err := c.GetJWT()
		if err != nil {
			b.Fatal(err)
		}
		j.Parse()
		if j.PrettyPrintClaims() == "" {
			b.Fatal("no claims printed")
		}
	}
}
