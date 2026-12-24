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
