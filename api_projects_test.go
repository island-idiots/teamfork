package teamfork

import (
	"net/http"
	"strings"
	"testing"

	"github.com/TrenholmeC/teamfork/hooks"
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestProjectsList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/projects/records",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":0`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
			},
		},
		{
			Name:   "regular user (no role on any project)",
			Method: http.MethodGet,
			URL:    "/api/collections/projects/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":0`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
			},
		},
		{
			Name:   "maintainer (has a role on both projects)",
			Method: http.MethodGet,
			URL:    "/api/collections/projects/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":2`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       2,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestProjectView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/projects/records/kbsa9ch7hwyx0ck",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (no role on this project)",
			Method: http.MethodGet,
			URL:    "/api/collections/projects/records/kbsa9ch7hwyx0ck",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/api/collections/projects/records/kbsa9ch7hwyx0ck",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

// TestProjectsOpenProjectsEnv exercises TEAMFORK_OPEN, which lets visitors
// without an account list/view projects (see hooks/openProjects.go). Not
// parallel: t.Setenv forbids it, and this test needs to control the env var
// the hook reads at OnServe time.
func TestProjectsOpenProjectsEnv(t *testing.T) {
	t.Setenv("TEAMFORK_OPEN", "true")

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest list with TEAMFORK_OPEN enabled",
			Method:         http.MethodGet,
			URL:            "/api/collections/projects/records",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":2`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       2,
			},
		},
		{
			Name:           "guest view with TEAMFORK_OPEN enabled",
			Method:         http.MethodGet,
			URL:            "/api/collections/projects/records/kbsa9ch7hwyx0ck",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			// home is the landing page shown alongside the project list,
			// not "nested project content" - also opened up so pageHome's
			// title/intro aren't silently 403ing for a guest (see
			// hooks/openProjects.go)
			Name:           "guest can view home with TEAMFORK_OPEN enabled",
			Method:         http.MethodGet,
			URL:            "/api/collections/home/records/1",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"1"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:           "guest gets the enabled flag from GET /api/teamfork-open",
			Method:         http.MethodGet,
			URL:            "/api/teamfork-open",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"enabled":true`,
				`"reposEnabled":false`,
			},
		},
		{
			// needed to resolve author names/avatars on discussions/
			// comments for a guest - the require_auth migration's rule was
			// only ever "must be logged in", not "must be your own
			// profile" (see hooks/openProjects.go's authOnlyOpenCollections
			// comment) - sensitive fields stay redacted by
			// hooks/filterUserFields.go regardless
			Name:           "guest can view a user profile with TEAMFORK_OPEN enabled",
			Method:         http.MethodGet,
			URL:            "/api/collections/users/records/hfbbr4l156nrcrm",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"hfbbr4l156nrcrm"`,
				`"username":"maintainer"`,
			},
			NotExpectedContent: []string{
				`"verified"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			// categories/discussions are plain-membership-gated (no
			// specific permission flag beyond "is a project member") - a
			// baseline Member can already see these on every project they
			// belong to, so TEAMFORK_OPEN extends the same to guests
			Name:           "guest can view a category with TEAMFORK_OPEN enabled",
			Method:         http.MethodGet,
			URL:            "/api/collections/categories/records/h0qp8ctvedkh9x5",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"h0qp8ctvedkh9x5"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:           "guest can view a discussion with TEAMFORK_OPEN enabled",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-4"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			// repository content needs the specific readRepositories
			// permission flag, which Member doesn't hold - stays gated for
			// a guest even with TEAMFORK_OPEN enabled (spec §6.3)
			Name:            "repository content stays gated for a guest even with TEAMFORK_OPEN enabled",
			Method:          http.MethodGet,
			URL:             "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

// TestTeamforkOpenEndpointDisabled exercises GET /api/teamfork-open with the
// setting left at its default (disabled) - a separate test (rather than a
// third scenario above) since TestProjectsOpenProjectsEnv's t.Setenv applies
// for that whole test's duration.
func TestTeamforkOpenEndpointDisabled(t *testing.T) {
	t.Parallel()

	scenario := tests.ApiScenario{
		Name:           "guest gets the disabled flag from GET /api/teamfork-open",
		Method:         http.MethodGet,
		URL:            "/api/teamfork-open",
		TestAppFactory: setupTestApp,
		ExpectedStatus: 200,
		ExpectedContent: []string{
			`"enabled":false`,
			`"reposEnabled":false`,
		},
	}

	scenario.Test(t)
}

// TestTeamforkOpenReposRequiresOpen exercises that TEAMFORK_OPEN_REPOS alone
// (without TEAMFORK_OPEN) has no effect - repository content belongs to a
// project, so it shouldn't be readable by a visitor who can't even see the
// project exists (see hooks.teamforkOpenRepos).
func TestTeamforkOpenReposRequiresOpen(t *testing.T) {
	t.Setenv("TEAMFORK_OPEN_REPOS", "true")

	scenarios := []tests.ApiScenario{
		{
			Name:           "reposEnabled stays false without TEAMFORK_OPEN",
			Method:         http.MethodGet,
			URL:            "/api/teamfork-open",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"enabled":false`,
				`"reposEnabled":false`,
			},
		},
		{
			Name:            "repository content still gated for a guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

// TestTeamforkOpenReposEnv exercises TEAMFORK_OPEN_REPOS alongside
// TEAMFORK_OPEN, which makes repository content (code, non-draft releases)
// readable by anyone, on every project - see hooks/openProjects.go and
// requireReadRepositoriesMiddleware in hooks/gitWebApis.go.
func TestTeamforkOpenReposEnv(t *testing.T) {
	t.Setenv("TEAMFORK_OPEN", "true")
	t.Setenv("TEAMFORK_OPEN_REPOS", "true")

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest gets both flags enabled from GET /api/teamfork-open",
			Method:         http.MethodGet,
			URL:            "/api/teamfork-open",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"enabled":true`,
				`"reposEnabled":true`,
			},
		},
		{
			Name:           "guest can view a repository record",
			Method:         http.MethodGet,
			URL:            "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"dl5gidqxfdkqyhg"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			// the actual file-content API/transport has its own separate
			// hardcoded auth check (requireReadRepositoriesMiddleware) -
			// opening the collection rule alone wouldn't be enough
			Name:           "guest can list refs via the git web API",
			Method:         http.MethodGet,
			URL:            "/api/git/project_a/a-repo1/refs",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"name":"refs/heads/master"`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:           "guest can view a non-draft release",
			Method:         http.MethodGet,
			URL:            "/api/collections/releases/records/atx2z6zdyt5pp0o",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"atx2z6zdyt5pp0o"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			// drafts stay hidden regardless - unpublished content, not a
			// permissions question (see releasesOpenRule)
			Name:            "a draft release stays hidden from a guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/releases/records/ydksb14bz6o16q5",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestProjectCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPost,
			URL:             "/api/collections/projects/records",
			Body:            strings.NewReader(`{"title":"new","name":"new","accentColor":"#000000"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodPost,
			URL:    "/api/collections/projects/records",
			Body:   strings.NewReader(`{"title":"new","name":"new","accentColor":"#000000"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer",
			Method: http.MethodPost,
			URL:    "/api/collections/projects/records",
			Body:   strings.NewReader(`{"title":"new","name":"new","accentColor":"#000000"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				newProject, err := app.FindFirstRecordByData("projects", "name", "new")
				if err != nil {
					t.Fatal(err)
				}

				// the creator should be auto-granted Project Manager (the
				// top of the per-project ladder, so a single role is
				// enough - see docs/features/project-roles-rbac.md §6) on
				// their own new project and auto-subscribed to it
				creator, err := app.FindFirstRecordByFilter("users", "email={:email}", dbx.Params{"email": "test@example.com"})
				if err != nil {
					t.Fatal(err)
				}

				totalCreatorRoles, err := app.CountRecords("projectRoles", dbx.HashExp{"project": newProject.Id, "user": creator.Id})
				if err != nil {
					t.Fatal(err)
				}
				if totalCreatorRoles != 1 {
					t.Fatalf("Expected the creator to be granted 1 role on the new project, got %d", totalCreatorRoles)
				}

				_, err = app.FindFirstRecordByFilter("notificationSettings", "user={:user} && projects.id ?= {:newProjectId}", dbx.Params{
					"user":         creator.Id,
					"newProjectId": newProject.Id,
				})
				if err != nil {
					t.Fatalf("Expected the creator to be subscribed to the new project (%v)", err)
				}

				// ensures that default categories were assigned to the created project
				totalCategories, err := app.CountRecords("categories", dbx.HashExp{"project": newProject.Id})
				if err != nil {
					t.Fatal(err)
				}
				if totalCategories != 5 {
					t.Fatalf("Expected %d categories, got %d", 5, totalCategories)
				}

				// ensures that default labels were assigned to the created project
				totalLabels, err := app.CountRecords("labels", dbx.HashExp{"project": newProject.Id})
				if err != nil {
					t.Fatal(err)
				}
				if totalLabels != 1 {
					t.Fatalf("Expected %d categories, got %d", 1, totalLabels)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"title":"new"`,
				`"name":"new"`,
				`"accentColor":"#000000"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelCreate":              8, // project + 1 creator projectRole (Project Manager) + 6 default categories/labels
				"OnModelCreateExecute":       8,
				"OnModelAfterCreateSuccess":  8,
				"OnRecordCreate":             8,
				"OnRecordCreateExecute":      8,
				"OnRecordAfterCreateSuccess": 8,
				// ---
				"OnModelValidate":            9, // create + 1 notificationSettings auto-watch update (for the granted projectRoles row) + 6 default categories/labels
				"OnRecordValidate":           9,
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
			},
		},
		{
			Name:   "minimal validators",
			Method: http.MethodPost,
			URL:    "/api/collections/projects/records",
			Body:   strings.NewReader(`{"name": "!invalid@"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"accentColor":{"code":"validation_required"`,
				`"title":{"code":"validation_required"`,
				`"name":{"code":"validation_invalid_format"`,
			},
			ExpectedEvents: map[string]int{
				"*":                        0,
				"OnRecordCreateRequest":    1,
				"OnModelCreate":            1,
				"OnModelValidate":          1,
				"OnModelAfterCreateError":  1,
				"OnRecordCreate":           1,
				"OnRecordValidate":         1,
				"OnRecordAfterCreateError": 1,
			},
		},
		{
			Name:   "unique name",
			Method: http.MethodPost,
			URL:    "/api/collections/projects/records",
			Body:   strings.NewReader(`{"title":"new","name":"project_a","accentColor":"#000000"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"name":{"code":"validation_not_unique"`,
			},
			NotExpectedContent: []string{
				`"title"`,
			},
			ExpectedEvents: map[string]int{
				"*":                        0,
				"OnRecordCreateRequest":    1,
				"OnModelCreate":            1,
				"OnModelValidate":          1,
				"OnModelCreateExecute":     1,
				"OnModelAfterCreateError":  1,
				"OnRecordCreate":           1,
				"OnRecordValidate":         1,
				"OnRecordCreateExecute":    1,
				"OnRecordAfterCreateError": 1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestProjectUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPatch,
			URL:             "/api/collections/projects/records/98k12q3whuqz6bh",
			Body:            strings.NewReader(`{"title":"updated"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodPatch,
			URL:    "/api/collections/projects/records/98k12q3whuqz6bh",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer",
			Method: http.MethodPatch,
			URL:    "/api/collections/projects/records/98k12q3whuqz6bh",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"98k12q3whuqz6bh"`,
				`"title":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordUpdateRequest":      1,
				"OnModelUpdate":              1,
				"OnModelValidate":            1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordValidate":           1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnRecordEnrich":             1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestProjectDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/projects/records/98k12q3whuqz6bh",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodDelete,
			URL:    "/api/collections/projects/records/98k12q3whuqz6bh",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer",
			Method: http.MethodDelete,
			URL:    "/api/collections/projects/records/98k12q3whuqz6bh",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordDeleteRequest":      1,
				"OnModelDelete":              19, // cascade deleted rels
				"OnModelDeleteExecute":       19,
				"OnModelAfterDeleteSuccess":  19,
				"OnRecordDelete":             19,
				"OnRecordDeleteExecute":      19,
				"OnRecordAfterDeleteSuccess": 19,
				// rels cascade (home sorted projects + notificationSettings)
				"OnRecordUpdate":             3,
				"OnRecordUpdateExecute":      3,
				"OnModelUpdate":              3,
				"OnRecordAfterUpdateSuccess": 3,
				"OnModelUpdateExecute":       3,
				"OnModelAfterUpdateSuccess":  3,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestProjectReservedNames(t *testing.T) {
	t.Parallel()

	app := setupTestApp(t)
	defer app.Cleanup()

	project, err := app.FindFirstRecordByData("projects", "name", "project_a")
	if err != nil {
		t.Fatal(err)
	}

	type scenario struct {
		name      string
		expectErr bool
	}

	scenarios := []scenario{
		{name: "test_valid", expectErr: false},
	}

	for _, name := range hooks.ReservedProjectNames {
		scenarios = append(scenarios, scenario{name: name, expectErr: true})
	}

	for _, s := range scenarios {
		t.Run("name:"+s.name, func(t *testing.T) {
			project.Set("name", s.name)
			err := app.Validate(project)

			hasErr := err != nil
			if hasErr != s.expectErr {
				t.Fatalf("Expected hasErr %v, got %v (%v)", s.expectErr, hasErr, err)
			}
		})
	}
}
