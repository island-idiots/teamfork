package bugstage

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// releases follow the same readRepositories/manageRepositories split as
// repositories/channels, with one nuance: a release *record* (unlike a
// repository/channel one) can also be viewed by a bare manageRepositories
// holder even without readRepositories - see
// migrations/1797980000_project_roles_rbac.go's releasesCollection.ListRule,
// which ORs in the manage branch regardless of draft status. Viewing the
// underlying release *file* still requires readRepositories (see
// TestReleaseFilesAccess). The old `private`-on-repository distinction is
// gone entirely.

func TestReleasesList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/releases/records",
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
			URL:    "/api/collections/releases/records",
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
			// readRepositories alone sees only non-draft releases - the
			// draft bypass requires manageRepositories.
			Name:   "bare Maintainer role (readRepositories only) sees only non-draft releases",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantRole(t, app, "regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMaintainer)
				grantRole(t, app, "regular1@example.com", "98k12q3whuqz6bh", hooks.RoleMaintainer)
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":5`,
			},
			NotExpectedContent: []string{
				`"draft":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       5,
			},
		},
		{
			Name:   "maintainer (has readRepositories and manageRepositories) sees all releases",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":6`,
				`"draft":true`,
				`"draft":false`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       6,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestReleaseView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/releases/records/atx2z6zdyt5pp0o",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest accessing draft release",
			Method:          http.MethodGet,
			URL:             "/api/collections/releases/records/ydksb14bz6o16q5",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (no role on this project)",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			// a custom manageRepositories-only role CAN view the release
			// record even though it can't read the underlying repository
			// content (the seeded Project Manager role now also has
			// readRepositories - see docs/features/project-roles-rbac.md
			// §6 - so this needs a custom role to actually isolate it).
			Name:   "manageRepositories-only role can view a non-draft release without readRepositories",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantCustomRole(t, app, "regular1@example.com", "98k12q3whuqz6bh", hooks.PermManageRepositories)
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"atx2z6zdyt5pp0o"`,
				`"draft":false`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			// same, for a draft release - manageRepositories bypasses the
			// draft=false branch entirely.
			Name:   "manageRepositories-only role can view a draft release",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/ydksb14bz6o16q5",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantCustomRole(t, app, "regular1@example.com", "kbsa9ch7hwyx0ck", hooks.PermManageRepositories)
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"ydksb14bz6o16q5"`,
				`"draft":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			// readRepositories-only cannot see a draft release.
			Name:   "bare Maintainer role cannot view a draft release",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/ydksb14bz6o16q5",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantRole(t, app, "regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMaintainer)
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer accessing non-draft release",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"atx2z6zdyt5pp0o"`,
				`"draft":false`,
			},
			NotExpectedContent: []string{
				`"meta"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "maintainer accessing draft release",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/ydksb14bz6o16q5",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"ydksb14bz6o16q5"`,
				`"draft":true`,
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

func TestReleaseCreate(t *testing.T) {
	t.Parallel()

	// note: the old hooks/quickMaintainerCheck.go short-circuit (404 for
	// non-maintainers on this collection) is gone - rejections now come
	// from the normal createRule, which is a 400 "Failed to create record"
	// like every other collection, not a 404.
	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPost,
			URL:             "/api/collections/releases/records",
			Body:            strings.NewReader(`{"channel":"sqjha0w4rgzfjj7","tag":"123","content":"456"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (no role on this project)",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{"channel":"sqjha0w4rgzfjj7","tag":"123","content":"456"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			// bare Maintainer (readRepositories/writeRepositories) cannot
			// manage release records.
			Name:   "bare Maintainer role cannot create releases",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{"channel":"sqjha0w4rgzfjj7","tag":"123","content":"456"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantRole(t, app, "regular1@example.com", "98k12q3whuqz6bh", hooks.RoleMaintainer)
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer creating release",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{"channel":"sqjha0w4rgzfjj7","tag":"123","content":"456 @regular2"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			Delay:          150 * time.Millisecond, // wait to verify that notifications are created
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				notifications, err := app.FindRecordsByFilter(
					"releaseNotifications",
					"release.tag='123'",
					"",
					0,
					0,
					nil,
				)
				if err != nil {
					t.Fatal(err)
				}

				// regular1/regular2 are no longer notified - they lack
				// readRepositories on this project, so even being
				// @mentioned or previously subscribed doesn't reach them
				// (see hooks/notificationsCreate.go's createReleaseNotifications,
				// now unconditionally restricted to readRepositories holders).
				expectedUsers := []string{
					"hfbbr4l156nrcrm", // maintainer
				}
				if total := len(notifications); total != len(expectedUsers) {
					userIds := make([]string, len(notifications))
					for i, n := range notifications {
						userIds[i] = n.GetString("user")
					}

					t.Fatalf("Expected %d release notification(s) to be created, got %d: %v", len(expectedUsers), total, userIds)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"channel":"sqjha0w4rgzfjj7"`,
				`"tag":"123"`,
				`"semver":"00123.00000.000000-~~~~~~~~~~~~~~~~~~~~~"`,
				`"content":"456 @regular2"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnModelCreate":              2, // + 1 notification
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
			Name:   "maintainer creating another release",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{"channel":"w883bkk57g8dcdl","tag":"v12.3.4-rc.5+abc","content":"456 @maintainer2 @regular2"}`), // tagging regular users should have no effect
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			Delay:          150 * time.Millisecond, // wait to verify that notifications are created
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				notifications, err := app.FindRecordsByFilter(
					"releaseNotifications",
					"release.tag='v12.3.4-rc.5+abc'",
					"",
					0,
					0,
					nil,
				)
				if err != nil {
					t.Fatal(err)
				}

				expectedUsers := []string{
					"hfbbr4l156nrcrm", // maintainer
					"i9yke304hd7b1z1", // maintainer2
				}
				if total := len(notifications); total != len(expectedUsers) {
					userIds := make([]string, len(notifications))
					for i, n := range notifications {
						userIds[i] = n.GetString("user")
					}

					t.Fatalf("Expected %d release notification(s) to be created, got %d: %v", len(expectedUsers), total, userIds)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"channel":"w883bkk57g8dcdl"`,
				`"tag":"v12.3.4-rc.5+abc"`,
				`"semver":"00012.00003.000004-~~~~~~~~~~~~~~~rc.005"`,
				`"content":"456 @maintainer2 @regular2"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnModelCreate":              3, // + 3 notifications
				"OnModelValidate":            3,
				"OnModelCreateExecute":       3,
				"OnModelAfterCreateSuccess":  3,
				"OnRecordCreate":             3,
				"OnRecordValidate":           3,
				"OnRecordCreateExecute":      3,
				"OnRecordAfterCreateSuccess": 3,
				"OnRecordEnrich":             1,
			},
		},
		{
			// a missing channel fails the permission rule before field
			// validation runs - see api_categories_test.go's equivalent note.
			Name:   "required validators (channel supplied so the rule passes)",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{"channel":"sqjha0w4rgzfjj7"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"tag":{"code":"validation_required"`,
				`"content":{"code":"validation_required"`,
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
			Name:   "missing channel fails the permission rule",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "unique tag per repo and channel",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{"channel":"w883bkk57g8dcdl","tag":"2.0.0","content":"456"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"tag":{"code":"not_repo_unique_tag"`,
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

func TestReleaseUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPatch,
			URL:             "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Body:            strings.NewReader(`{"content":"new"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (no role on this project)",
			Method: http.MethodPatch,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Body:   strings.NewReader(`{"content":"new"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer updating old release (no notifications - edit is > 1h after creation)",
			Method: http.MethodPatch,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Body:   strings.NewReader(`{"content":"new @regular2"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			Delay:          150 * time.Millisecond, // wait to verify that no notifications are created
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"new @regular2"`,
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
			Name:   "maintainer updating another release",
			Method: http.MethodPatch,
			URL:    "/api/collections/releases/records/054qjsuwul1h576",
			Body:   strings.NewReader(`{"content":"new"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			Delay:          150 * time.Millisecond, // wait to verify that no notifications are created
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"new"`,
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

func TestReleaseDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/releases/records/atx2z6zdyt5pp0o",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest deleting draft release",
			Method:          http.MethodDelete,
			URL:             "/api/collections/releases/records/ydksb14bz6o16q5",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (no role on this project)",
			Method: http.MethodDelete,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer deleting release",
			Method: http.MethodDelete,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordDeleteRequest":      1,
				"OnModelDelete":              1,
				"OnModelDeleteExecute":       1,
				"OnModelAfterDeleteSuccess":  1,
				"OnRecordDelete":             1,
				"OnRecordDeleteExecute":      1,
				"OnRecordAfterDeleteSuccess": 1,
			},
		},
		{
			Name:   "maintainer deleting another release",
			Method: http.MethodDelete,
			URL:    "/api/collections/releases/records/054qjsuwul1h576",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordDeleteRequest":      1,
				"OnModelDelete":              1,
				"OnModelDeleteExecute":       1,
				"OnModelAfterDeleteSuccess":  1,
				"OnRecordDelete":             1,
				"OnRecordDeleteExecute":      1,
				"OnRecordAfterDeleteSuccess": 1,
			},
		},
		{
			Name:   "maintainer deleting draft release",
			Method: http.MethodDelete,
			URL:    "/api/collections/releases/records/ydksb14bz6o16q5",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordDeleteRequest":      1,
				"OnModelDelete":              1,
				"OnModelDeleteExecute":       1,
				"OnModelAfterDeleteSuccess":  1,
				"OnRecordDelete":             1,
				"OnRecordDeleteExecute":      1,
				"OnRecordAfterDeleteSuccess": 1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestReleaseFilesAccess(t *testing.T) {
	t.Parallel()

	regularUserFileToken := getFileToken(t, "users", "regular1@example.com")
	maintainerFileToken := getFileToken(t, "users", "test@example.com")

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest accessing non-draft release file",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/atx2z6zdyt5pp0o/placeholder.svg",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest accessing draft release file",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/ydksb14bz6o16q5/placeholder.svg",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "regular user accessing non-draft release file (no role on this project)",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/atx2z6zdyt5pp0o/placeholder.svg?token=" + regularUserFileToken,
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "maintainer accessing non-draft release file",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/atx2z6zdyt5pp0o/placeholder.svg?token=" + maintainerFileToken,
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"svg"},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnFileDownloadRequest": 1,
			},
		},
		{
			Name:            "maintainer accessing another non-draft release file",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/054qjsuwul1h576/placeholder.svg?token=" + maintainerFileToken,
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"svg"},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnFileDownloadRequest": 1,
			},
		},
		{
			Name:            "maintainer accessing draft release file",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/ydksb14bz6o16q5/placeholder.svg?token=" + maintainerFileToken,
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"svg"},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnFileDownloadRequest": 1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestReleaseDownloadRedirect(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "missing file",
			Method:          http.MethodGet,
			URL:             "/meta/project_b/b-repo1/download/0.1.0/missing?a=1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:           "existing file",
			Method:         http.MethodGet,
			URL:            "/meta/project_b/b-repo1/download/0.1.0/placeholder.svg?a=1",
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				location := res.Header.Get("location")
				expected := "/api/files/pbc_953728200/atx2z6zdyt5pp0o/placeholder.svg?a=1"
				if location != expected {
					t.Fatalf("Expected Location header\n%q\ngot\n%q", expected, location)
				}
			},
			ExpectedStatus: 307,
			ExpectedEvents: map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
