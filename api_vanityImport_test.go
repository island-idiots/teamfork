package bugstage

import (
	"net/http"
	"testing"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestVanityImport(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "without go-get=1",
			Method:         http.MethodGet,
			URL:            "/project_a/a-repo1?go-get=2",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				// regular static index.html
				`/shablon.iife.js`,
			},
			NotExpectedContent: []string{
				`<meta name="go-import" content="`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			// repositories.private is gone - go-get now needs readRepositories
			// on the target project (see hooks/vanityImport.go), same as every
			// other repository content route.
			Name:   "with go-get=1 as a reader",
			Method: http.MethodGet,
			URL:    "/project_a/a-repo1?go-get=1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<meta name="go-import" content="localhost:8090/project_a/a-repo1 git http://localhost:8090/git/project_a/a-repo1">`,
				`<meta http-equiv="refresh" content="3; url=http://localhost:8090/project_a/a-repo1">`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "with go-get=1 as guest",
			Method:          http.MethodGet,
			URL:             "/project_a/a-repo1?go-get=1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			// a custom manageRepositories-only role (the seeded Project
			// Manager role now also has readRepositories - see
			// docs/features/project-roles-rbac.md §6) is a project member
			// without readRepositories.
			Name:   "with go-get=1 as a project member without readRepositories",
			Method: http.MethodGet,
			URL:    "/project_a/a-repo1?go-get=1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantCustomRole(t, app, "regular1@example.com", "kbsa9ch7hwyx0ck", hooks.PermManageRepositories)
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "invalid versioned segment",
			Method:          http.MethodGet,
			URL:             "/project_a/a-repo1/vabc?go-get=1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "invalid number of segments",
			Method:          http.MethodGet,
			URL:             "/v2?go-get=1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "valid versioned segment",
			Method: http.MethodGet,
			URL:    "/project_a/a-repo1/v23?go-get=1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<meta name="go-import" content="localhost:8090/project_a/a-repo1/v23 git http://localhost:8090/git/project_a/a-repo1">`,
				`<meta http-equiv="refresh" content="3; url=http://localhost:8090/project_a/a-repo1">`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "short alias (repo name = project name)",
			Method: http.MethodGet,
			URL:    "/project_a?go-get=1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				// rename one of the existing repositories
				repo, err := e.App.FindFirstRecordByData("repositories", "name", "a-repo1")
				if err != nil {
					t.Fatal(err)
				}

				repo.Set("name", "project_a")
				err = app.UnsafeWithoutHooks().Save(repo)
				if err != nil {
					t.Fatal(err)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<meta name="go-import" content="localhost:8090/project_a git http://localhost:8090/git/project_a/project_a">`,
				`<meta http-equiv="refresh" content="3; url=http://localhost:8090/project_a/project_a">`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "versioned short alias (repo name = project name)",
			Method: http.MethodGet,
			URL:    "/project_a/v2?go-get=1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				// rename one of the existing repositories
				repo, err := e.App.FindFirstRecordByData("repositories", "name", "a-repo1")
				if err != nil {
					t.Fatal(err)
				}

				repo.Set("name", "project_a")
				err = app.UnsafeWithoutHooks().Save(repo)
				if err != nil {
					t.Fatal(err)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<meta name="go-import" content="localhost:8090/project_a/v2 git http://localhost:8090/git/project_a/project_a">`,
				`<meta http-equiv="refresh" content="3; url=http://localhost:8090/project_a/project_a">`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "missing project",
			Method:          http.MethodGet,
			URL:             "/missing/a-repo1?go-get=1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "missing repo",
			Method:          http.MethodGet,
			URL:             "/project_a/missing?go-get=1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "missing short alias",
			Method:          http.MethodGet,
			URL:             "/project_a?go-get=1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			// repositories.private is gone - a-repo2 is a plain repository
			// now, gated the same as any other by readRepositories.
			Name:   "another repository as a reader",
			Method: http.MethodGet,
			URL:    "/project_a/a-repo2?go-get=1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<meta name="go-import" content="localhost:8090/project_a/a-repo2 git http://localhost:8090/git/project_a/a-repo2">`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
