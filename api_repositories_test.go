package bugstage

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ganigeorgiev.com/bugstage/bugstage/hooks"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestRepositoriesList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/repositories/records",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":3`,
			},
			NotExpectedContent: []string{
				`"private":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       3,
			},
		},
		{
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/repositories/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":3`,
			},
			NotExpectedContent: []string{
				`"private":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       3,
			},
		},
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/api/collections/repositories/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":4`,
				`"private":false`,
				`"private":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       4,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestRepositoryView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest accessing public repository",
			Method:         http.MethodGet,
			URL:            "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"dl5gidqxfdkqyhg"`,
				`"private":false`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:            "guest accessing private repository",
			Method:          http.MethodGet,
			URL:             "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user accessing public repository",
			Method: http.MethodGet,
			URL:    "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"dl5gidqxfdkqyhg"`,
				`"private":false`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "regular user accessing private repository",
			Method: http.MethodGet,
			URL:    "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "maintainer accessing public repository",
			Method: http.MethodGet,
			URL:    "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"dl5gidqxfdkqyhg"`,
				`"private":false`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "maintainer accessing private repository",
			Method: http.MethodGet,
			URL:    "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"1ptsfv1ovsn3fmi"`,
				`"private":true`,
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

func TestRepositoryCreate(t *testing.T) {
	t.Parallel()

	validatePostRepoCreate := func(t testing.TB, app *tests.TestApp, repoName string) {
		repo, err := app.FindFirstRecordByData("repositories", "name", repoName)
		if err != nil {
			t.Fatal(err)
		}

		_, err = app.FindFirstRecordByFilter("channels", "repository={:repoId} && name={:defaultName}", dbx.Params{
			"repoId":      repo.Id,
			"defaultName": hooks.DefaultChannelName,
		})
		if err != nil {
			t.Fatalf("Expected default release channel to have been created, got error %v", err)
		}

		repoPath := filepath.Join(hooks.RepositoriesDir(app), repo.Id)
		_, err = os.Stat(repoPath)
		if err != nil {
			t.Fatalf("Expected repository dir %q to exist, got error %v", repoPath, err)
		}
	}

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest creating repository",
			Method:          http.MethodPost,
			URL:             "/api/collections/repositories/records",
			Body:            strings.NewReader(`{"name":"test_new","project":"98k12q3whuqz6bh"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating repository",
			Method: http.MethodPost,
			URL:    "/api/collections/repositories/records",
			Body:   strings.NewReader(`{"name":"test_new","project":"98k12q3whuqz6bh"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer creating public repository",
			Method: http.MethodPost,
			URL:    "/api/collections/repositories/records",
			Body:   strings.NewReader(`{"name":"test_new","project":"98k12q3whuqz6bh"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				validatePostRepoCreate(t, app, "test_new")
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"project":"98k12q3whuqz6bh"`,
				`"private":false`,
				`"name":"test_new"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnModelCreate":              2, // + default channel
				"OnModelValidate":            2,
				"OnModelCreateExecute":       2,
				"OnModelAfterCreateSuccess":  2,
				"OnRecordCreate":             2,
				"OnRecordValidate":           2,
				"OnRecordCreateExecute":      2,
				"OnRecordAfterCreateSuccess": 2,
				"OnRecordEnrich":             1,
			},
		},
		{
			Name:   "maintainer creating private repository",
			Method: http.MethodPost,
			URL:    "/api/collections/repositories/records",
			Body:   strings.NewReader(`{"name":"test_new","project":"98k12q3whuqz6bh","private":true}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				validatePostRepoCreate(t, app, "test_new")
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"project":"98k12q3whuqz6bh"`,
				`"private":true`,
				`"name":"test_new"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnModelCreate":              2, // + default channel
				"OnModelValidate":            2,
				"OnModelCreateExecute":       2,
				"OnModelAfterCreateSuccess":  2,
				"OnRecordCreate":             2,
				"OnRecordValidate":           2,
				"OnRecordCreateExecute":      2,
				"OnRecordAfterCreateSuccess": 2,
				"OnRecordEnrich":             1,
			},
		},
		{
			Name:   "required validators",
			Method: http.MethodPost,
			URL:    "/api/collections/repositories/records",
			Body:   strings.NewReader(`{}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"project":{"code":"validation_required"`,
				`"name":{"code":"validation_required"`,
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
			Name:   "invalid name format",
			Method: http.MethodPost,
			URL:    "/api/collections/repositories/records",
			Body:   strings.NewReader(`{"name":"!invalid@","project":"98k12q3whuqz6bh"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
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
			Name:   "unique name per project",
			Method: http.MethodPost,
			URL:    "/api/collections/repositories/records",
			Body:   strings.NewReader(`{"name":"b-repo1","project":"98k12q3whuqz6bh"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"name":{"code":"validation_not_unique"`,
				`"project":{"code":"validation_not_unique"`,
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

func TestRepositoryUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest updating public repository",
			Method:          http.MethodPatch,
			URL:             "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			Body:            strings.NewReader(`{"name":"updated"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest updating private repository",
			Method:          http.MethodPatch,
			URL:             "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			Body:            strings.NewReader(`{"name":"updated"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user updating public repository",
			Method: http.MethodPatch,
			URL:    "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			Body:   strings.NewReader(`{"name":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user updating private repository",
			Method: http.MethodPatch,
			URL:    "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			Body:   strings.NewReader(`{"name":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "maintainer updating public repository",
			Method: http.MethodPatch,
			URL:    "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			Body:   strings.NewReader(`{"name":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"dl5gidqxfdkqyhg"`,
				`"private":false`,
				`"name":"updated"`,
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
		{
			Name:   "maintainer updating private repository",
			Method: http.MethodPatch,
			URL:    "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			Body:   strings.NewReader(`{"name":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"1ptsfv1ovsn3fmi"`,
				`"private":true`,
				`"name":"updated"`,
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

func TestRepositoryDelete(t *testing.T) {
	t.Parallel()

	repoDirMustNotExist := func(t testing.TB, app core.App, repoId string) {
		repoPath := filepath.Join(hooks.RepositoriesDir(app), repoId)
		info, err := os.Stat(repoPath)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("Expected repository dir %q to no longer exist, found %v (%v)", repoPath, info, err)
		}
	}

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest deleting public repository",
			Method:          http.MethodDelete,
			URL:             "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest deleting private repository",
			Method:          http.MethodDelete,
			URL:             "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user deleting public repository",
			Method: http.MethodDelete,
			URL:    "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user deleting private repository",
			Method: http.MethodDelete,
			URL:    "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "maintainer deleting public repository",
			Method: http.MethodDelete,
			URL:    "/api/collections/repositories/records/dl5gidqxfdkqyhg",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				repoDirMustNotExist(t, app, "dl5gidqxfdkqyhg")
			},
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordDeleteRequest": 1,
				// cascade deleted rels
				"OnModelDelete":              7,
				"OnModelDeleteExecute":       7,
				"OnModelAfterDeleteSuccess":  7,
				"OnRecordDelete":             7,
				"OnRecordDeleteExecute":      7,
				"OnRecordAfterDeleteSuccess": 7,
				// cascade updated rels (e.g. notificationSettings)
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
			},
		},
		{
			Name:   "maintainer deleting private repository",
			Method: http.MethodDelete,
			URL:    "/api/collections/repositories/records/1ptsfv1ovsn3fmi",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				repoDirMustNotExist(t, app, "1ptsfv1ovsn3fmi")
			},
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordDeleteRequest": 1,
				// cascade deleted rels
				"OnModelDelete":              4,
				"OnModelDeleteExecute":       4,
				"OnModelAfterDeleteSuccess":  4,
				"OnRecordDelete":             4,
				"OnRecordDeleteExecute":      4,
				"OnRecordAfterDeleteSuccess": 4,
				// cascade updated rels (e.g. notificationSettings)
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestRepositoryReservedNames(t *testing.T) {
	t.Parallel()

	app := setupTestApp(t)
	defer app.Cleanup()

	repo, err := app.FindFirstRecordByData("repositories", "name", "a-repo1")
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

	for _, name := range hooks.ReservedRepositoryNames {
		scenarios = append(scenarios, scenario{name: name, expectErr: true})
	}

	for _, s := range scenarios {
		t.Run("name:"+s.name, func(t *testing.T) {
			repo.Set("name", s.name)
			err := app.Validate(repo)

			hasErr := err != nil
			if hasErr != s.expectErr {
				t.Fatalf("Expected hasErr %v, got %v (%v)", s.expectErr, hasErr, err)
			}
		})
	}
}
