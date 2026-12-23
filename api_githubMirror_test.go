package teamfork

import (
	"net/http"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// these endpoints no-op down to {"status":"unconfigured"} (or an empty list)
// once past the permission check, since the test app has no GitHub App env
// vars configured - the scenarios below only exercise the permission gate
// itself (see hooks/githubMirror.go's requireManageRepositoriesMiddleware).

func TestGithubInstallationStatus(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/api/github/installation?project=kbsa9ch7hwyx0ck",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
		},
		{
			Name:   "regular user (no role on the project)",
			Method: http.MethodGet,
			URL:    "/api/github/installation?project=kbsa9ch7hwyx0ck",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
		},
		{
			// holding only the global Admin role (manageProjects) is no
			// longer enough on its own - must hold manageRepositories on
			// this specific project
			Name:   "global Admin role holder without manageRepositories on this project",
			Method: http.MethodGet,
			URL:    "/api/github/installation?project=kbsa9ch7hwyx0ck",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantRole(t, app, "regular2@example.com", "", "Admin")
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
		},
		{
			Name:   "project manager (manageRepositories only, not Admin)",
			Method: http.MethodGet,
			URL:    "/api/github/installation?project=kbsa9ch7hwyx0ck",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular3@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantCustomRole(t, app, "regular3@example.com", "kbsa9ch7hwyx0ck", "manageRepositories")
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"status":"unconfigured"`,
			},
		},
		{
			Name:   "missing project query param",
			Method: http.MethodGet,
			URL:    "/api/github/installation",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestGithubAvailableRepositories(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/api/github/repositories/available?project=kbsa9ch7hwyx0ck",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
		},
		{
			Name:   "project manager (manageRepositories only, not Admin)",
			Method: http.MethodGet,
			URL:    "/api/github/repositories/available?project=kbsa9ch7hwyx0ck",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular3@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantCustomRole(t, app, "regular3@example.com", "kbsa9ch7hwyx0ck", "manageRepositories")
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400, // githubMirroringConfigured() is false in tests
			ExpectedContent: []string{`"data":{}`},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
