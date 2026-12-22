package bugstage

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestReleasesList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guests can see only non-draft releases for public repositories",
			Method:         http.MethodGet,
			URL:            "/api/collections/releases/records",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":4`,
			},
			NotExpectedContent: []string{
				`"draft":true`,
				`"meta"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       4,
			},
		},
		{
			Name:   "regular users can see only non-draft releases for public repositories",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":4`,
			},
			NotExpectedContent: []string{
				`"draft":true`,
				`"meta"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       4,
			},
		},
		{
			Name:   "maintainers can see all releases",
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
			NotExpectedContent: []string{
				`"meta"`,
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
			Name:           "guest accessing non-draft release in a public repository",
			Method:         http.MethodGet,
			URL:            "/api/collections/releases/records/atx2z6zdyt5pp0o",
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
			Name:            "guest accessing non-draft release in a private repository",
			Method:          http.MethodGet,
			URL:             "/api/collections/releases/records/054qjsuwul1h576",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest accessing draft release in a public repository",
			Method:          http.MethodGet,
			URL:             "/api/collections/releases/records/ydksb14bz6o16q5",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user accessing non-draft release in a public repository",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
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
			Name:   "regular user accessing non-draft release in a private repository",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/054qjsuwul1h576",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user accessing draft release in a public repository",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/ydksb14bz6o16q5",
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
			Name:   "maintainer accessing non-draft release in a public repository",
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
			Name:   "maintainer accessing non-draft release in a private repository",
			Method: http.MethodGet,
			URL:    "/api/collections/releases/records/054qjsuwul1h576",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"054qjsuwul1h576"`,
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
			Name:   "maintainer accessing draft release in a public repository",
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

	// note: 404 for guests and non-maintainers due to the normalized quick maintainer checks
	scenarios := []tests.ApiScenario{
		{
			Name:            "guest creating release in a public repository",
			Method:          http.MethodPost,
			URL:             "/api/collections/releases/records",
			Body:            strings.NewReader(`{"channel":"sqjha0w4rgzfjj7","tag":"123","content":"456"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest creating release in a private repository",
			Method:          http.MethodPost,
			URL:             "/api/collections/releases/records",
			Body:            strings.NewReader(`{"channel":"w883bkk57g8dcdl","tag":"123","content":"456"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user creating release in a public repository",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{"channel":"sqjha0w4rgzfjj7","tag":"123","content":"456"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating release in a private repository",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{"channel":"w883bkk57g8dcdl","tag":"123","content":"456"}`),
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
			Name:   "maintainer creating release in a public repository",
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

				expectedUsers := []string{
					"hfbbr4l156nrcrm", // maintainer
					"j4fpu9osy4a032w", // regular1
					"1d2c8d5fyd02q67", // regular2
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
				"OnModelCreate":              4, // + 3 notifications
				"OnModelValidate":            4,
				"OnModelCreateExecute":       4,
				"OnModelAfterCreateSuccess":  4,
				"OnRecordCreate":             4,
				"OnRecordValidate":           4,
				"OnRecordCreateExecute":      4,
				"OnRecordAfterCreateSuccess": 4,
				"OnRecordEnrich":             1,
			},
		},
		{
			Name:   "maintainer creating release in a private repository",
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
			Name:   "required validators",
			Method: http.MethodPost,
			URL:    "/api/collections/releases/records",
			Body:   strings.NewReader(`{}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"channel":{"code":"validation_required"`,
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
			Name:            "guest updating release in a public repository",
			Method:          http.MethodPatch,
			URL:             "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Body:            strings.NewReader(`{"content":"new"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest updating release in a private repository",
			Method:          http.MethodPatch,
			URL:             "/api/collections/releases/records/054qjsuwul1h576",
			Body:            strings.NewReader(`{"content":"new"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user updating release in a public repository",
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
			Name:   "regular user updating release in a private repository",
			Method: http.MethodPatch,
			URL:    "/api/collections/releases/records/054qjsuwul1h576",
			Body:   strings.NewReader(`{"content":"new"}`),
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
			Name:   "maintainer updating old release in a public repository",
			Method: http.MethodPatch,
			URL:    "/api/collections/releases/records/atx2z6zdyt5pp0o",
			Body:   strings.NewReader(`{"content":"new @regular2"}`), // shouldn't send notifications because the edit is > 1h after the creation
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
			Name:   "maintainer updating release in a private repository",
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
			Name:            "guest deleting non-draft release in a public repository",
			Method:          http.MethodDelete,
			URL:             "/api/collections/releases/records/atx2z6zdyt5pp0o",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest deleting non-draft release in a private repository",
			Method:          http.MethodDelete,
			URL:             "/api/collections/releases/records/054qjsuwul1h576",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest deleting draft release in a public repository",
			Method:          http.MethodDelete,
			URL:             "/api/collections/releases/records/ydksb14bz6o16q5",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user deleting non-draft release in a public repository",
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
			Name:   "regular user deleting non-draft release in a private repository",
			Method: http.MethodDelete,
			URL:    "/api/collections/releases/records/054qjsuwul1h576",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user deleting draft release in a public repository",
			Method: http.MethodDelete,
			URL:    "/api/collections/releases/records/ydksb14bz6o16q5",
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
			Name:   "maintainer deleting non-draft release in a public repository",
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
			Name:   "maintainer deleting non-draft release in a private repository",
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
			Name:   "maintainer deleting draft release in a public repository",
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
			Name:            "guest accessing non-draft release file in a public repository",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/atx2z6zdyt5pp0o/placeholder.svg",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"svg"},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnFileDownloadRequest": 1,
			},
		},
		{
			Name:            "guest accessing non-draft release file in a private repository",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/054qjsuwul1h576/placeholder.svg",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest accessing draft release file in a public repository",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/ydksb14bz6o16q5/placeholder.svg",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:            "regular user accessing non-draft release file in a public repository",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/atx2z6zdyt5pp0o/placeholder.svg?token=" + regularUserFileToken,
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"svg"},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnFileDownloadRequest": 1,
			},
		},
		{
			Name:            "regular user accessing non-draft release file in a private repository",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/054qjsuwul1h576/placeholder.svg?token=" + regularUserFileToken,
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "regular user accessing draft release in a public repository",
			Method:          http.MethodGet,
			URL:             "/api/files/releases/ydksb14bz6o16q5/placeholder.svg?token=" + regularUserFileToken,
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:            "maintainer accessing non-draft release file in a public repository",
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
			Name:            "maintainer accessing non-draft release file in a private repository",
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
			Name:            "maintainer accessing draft release in a public repository",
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
