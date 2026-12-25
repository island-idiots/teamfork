package teamfork

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestUsersList(t *testing.T) {
	t.Parallel()

	// note1: unverified users are returned to support invites and
	// because the verified auth can be optional
	// note2: users.listRule/viewRule require authentication as of the
	// unrelated, pre-existing migrations/1797880159_require_auth.go
	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/users/records",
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
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/users/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular3@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":7`,
				// auth record own fields
				`"verified":false`,
				`"created":`,
				`"updated":`,
			},
			NotExpectedContent: []string{
				`"verified":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordEnrich":       7,
				"OnRecordsListRequest": 1,
			},
		},
		{
			// hooks/filterUserFields.go dropped its maintainer bypass (the
			// concept doesn't map onto any project-scoped permission - see
			// docs/features/project-roles-rbac.md §3's non-goals): holding
			// a global role no longer unlocks other users' private fields,
			// only the record owner still sees their own created/updated/
			// verified.
			Name:   "global Admin role holder sees only their own private fields",
			Method: http.MethodGet,
			URL:    "/api/collections/users/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":7`,
				// own fields, unfiltered
				`"verified":true`,
			},
			NotExpectedContent: []string{
				`"verified":false`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       7,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestUserView(t *testing.T) {
	t.Parallel()

	// note1: unverified users are returned to support invites and
	// because the verified auth can be optional
	// note2: users.listRule/viewRule require authentication as of the
	// unrelated, pre-existing migrations/1797880159_require_auth.go
	scenarios := []tests.ApiScenario{
		{
			Name:            "view verified user as guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/users/records/j4fpu9osy4a032w",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "view unverified user as guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/users/records/sfknz226tuqvgyx",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "view verified user as regular user (nonowner)",
			Method: http.MethodGet,
			URL:    "/api/collections/users/records/j4fpu9osy4a032w",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"j4fpu9osy4a032w"`,
			},
			NotExpectedContent: []string{
				`"created"`,
				`"updated"`,
				`"verified"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordEnrich":      1,
				"OnRecordViewRequest": 1,
			},
		},
		{
			Name:   "view unverified user as regular user (nonowner)",
			Method: http.MethodGet,
			URL:    "/api/collections/users/records/sfknz226tuqvgyx",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"sfknz226tuqvgyx"`,
			},
			NotExpectedContent: []string{
				`"created"`,
				`"updated"`,
				`"verified"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordEnrich":      1,
				"OnRecordViewRequest": 1,
			},
		},
		{
			Name:   "view user as owner",
			Method: http.MethodGet,
			URL:    "/api/collections/users/records/sfknz226tuqvgyx",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular3@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"sfknz226tuqvgyx"`,
				// no enrich filter
				`"verified":false`,
				`"created":`,
				`"updated":`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordEnrich":      1,
				"OnRecordViewRequest": 1,
			},
		},
		{
			// global Admin role no longer bypasses field filtering for
			// other users' records (see TestUsersList's equivalent note).
			Name:   "view unverified user as global Admin role holder (nonowner)",
			Method: http.MethodGet,
			URL:    "/api/collections/users/records/sfknz226tuqvgyx",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"sfknz226tuqvgyx"`,
			},
			NotExpectedContent: []string{
				`"created"`,
				`"updated"`,
				`"verified"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordEnrich":      1,
				"OnRecordViewRequest": 1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

// registration is closed by default (TEAMFORK_OPEN_REGISTRATION, see
// hooks/openRegistration.go) - unlike the other TEAMFORK_OPEN* settings,
// this one changes the behavior PocketBase ships with out of the box
// (createRule open to anyone), so it's covered by a dedicated test rather
// than a scenario here.
func TestUserCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:   "registration is closed by default",
			Method: http.MethodPost,
			URL:    "/api/collections/users/records",
			Body: strings.NewReader(`{
                "name":            "test_new",
                "email":           "test_new@example.com",
                "password":        "1234567890",
                "passwordConfirm": "1234567890"
            }`),
			TestAppFactory: setupTestApp,
			ExpectedStatus: 403,
			ExpectedContent: []string{
				`"data":{}`,
			},
			ExpectedEvents: map[string]int{
				"*": 0,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

// TestUserCreateOpenRegistrationEnv exercises registration with
// TEAMFORK_OPEN_REGISTRATION enabled - not parallel since t.Setenv forbids it.
func TestUserCreateOpenRegistrationEnv(t *testing.T) {
	t.Setenv("TEAMFORK_OPEN_REGISTRATION", "true")

	scenarios := []tests.ApiScenario{
		{
			Name:   "registration is public",
			Method: http.MethodPost,
			URL:    "/api/collections/users/records",
			Body: strings.NewReader(`{
                "name":            "test_new",
                "email":           "test_new@example.com",
                "password":        "1234567890",
                "passwordConfirm": "1234567890"
            }`),
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				newUser, err := app.FindAuthRecordByEmail("users", "test_new@example.com")
				if err != nil {
					t.Fatal(err)
				}

				_, err = app.FindFirstRecordByData("notificationSettings", "user", newUser.Id)
				if err != nil {
					t.Fatalf("Expected default notificationSettings to be created, got %v", err)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"name":"test_new"`,
			},
			NotExpectedContent: []string{
				`"created"`,
				`"updated"`,
				`"verified"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelValidate":            2, // +1 notificationSettings
				"OnModelCreate":              2,
				"OnModelCreateExecute":       2,
				"OnModelAfterCreateSuccess":  2,
				"OnRecordValidate":           2,
				"OnRecordCreate":             2,
				"OnRecordCreateExecute":      2,
				"OnRecordAfterCreateSuccess": 2,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestTeamforkOpenRegistrationEndpoint(t *testing.T) {
	t.Parallel()

	scenario := tests.ApiScenario{
		Name:           "guest gets the disabled-by-default flag from GET /api/teamfork-open-registration",
		Method:         http.MethodGet,
		URL:            "/api/teamfork-open-registration",
		TestAppFactory: setupTestApp,
		ExpectedStatus: 200,
		ExpectedContent: []string{
			`"enabled":false`,
		},
	}

	scenario.Test(t)
}

func TestUserUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "update user as guest",
			Method:          http.MethodPatch,
			URL:             "/api/collections/users/records/j4fpu9osy4a032w",
			Body:            strings.NewReader(`{"name":"test_update"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "update different user as maintainer (or regular user)",
			Method: http.MethodPatch,
			URL:    "/api/collections/users/records/j4fpu9osy4a032w",
			Body:   strings.NewReader(`{"name":"test_update"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "update as auth owner",
			Method: http.MethodPatch,
			URL:    "/api/collections/users/records/j4fpu9osy4a032w",
			Body:   strings.NewReader(`{"name":"test_update"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"name":"test_update"`,
				// no enrich filter
				`"verified":true`,
				`"created":`,
				`"updated":`,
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

func TestUserDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "delete user as guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/users/records/j4fpu9osy4a032w",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "delete different user as maintainer (only auth owners can delete themselves)",
			Method: http.MethodDelete,
			URL:    "/api/collections/users/records/j4fpu9osy4a032w",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "delete as auth owner",
			Method: http.MethodDelete,
			URL:    "/api/collections/users/records/j4fpu9osy4a032w",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				// ensure that the user still exists and all their data is anonymized
				user, err := app.FindRecordById("users", "j4fpu9osy4a032w")
				if err != nil {
					t.Fatal(err)
				}

				if user.GetString("name") != "" {
					t.Fatalf("Expected anonymized user to have no name, got %s", user.GetString("name"))
				}

				if user.GetString("avatar") != "" {
					t.Fatalf("Expected anonymized user to have no avatar, got %s", user.GetString("avatar"))
				}

				if user.GetString("email") != "" {
					t.Fatalf("Expected anonymized user to have no email, got %s", user.GetString("email"))
				}

				if !strings.HasPrefix(user.GetString("username"), "ghost") {
					t.Fatalf("Expected anonymized user to have ghost username, got %s", user.GetString("username"))
				}

				if user.ValidatePassword("1234567890") {
					t.Fatal("Expected the deleted user password to have changed")
				}

				_, err = app.FindFirstRecordByData("notificationSettings", "user", user.Id)
				if err == nil {
					t.Fatal("Expected notification settings to be deleted")
				}

				eas, err := app.FindAllExternalAuthsByRecord(user)
				if err != nil {
					t.Fatal(err)
				}
				if total := len(eas); total > 0 {
					t.Fatalf("Expected all external auths to have been deleted, found %d", total)
				}
			},
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordDeleteRequest": 1,
				// ---
				"OnModelAfterUpdateSuccess":  2, // user anonymization + @mentions rename
				"OnModelUpdate":              2,
				"OnModelUpdateExecute":       2,
				"OnRecordAfterUpdateSuccess": 2,
				"OnRecordUpdate":             2,
				"OnRecordUpdateExecute":      2,
				"OnModelValidate":            2,
				"OnRecordValidate":           2,
				// ---
				"OnModelCreate":              1, // commentHistory
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
				// ---
				"OnModelDelete":              2, // _externalAuths, notificationSettings
				"OnModelDeleteExecute":       2,
				"OnModelAfterDeleteSuccess":  2,
				"OnRecordDelete":             2,
				"OnRecordDeleteExecute":      2,
				"OnRecordAfterDeleteSuccess": 2,
			},
		},
		{
			Name:   "delete as superuser",
			Method: http.MethodDelete,
			URL:    "/api/collections/users/records/j4fpu9osy4a032w",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				_, err := app.FindRecordById("users", "j4fpu9osy4a032w")
				if err == nil {
					t.Fatal("Expected user to be deleted")
				}
			},
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordDeleteRequest":      1,
				"OnModelDelete":              28, // user + cascade rels (comments, discussions, hinstory of deleted comments and discussions, watch prefs, etc.)
				"OnModelDeleteExecute":       28,
				"OnModelAfterDeleteSuccess":  28,
				"OnRecordDelete":             28,
				"OnRecordDeleteExecute":      28,
				"OnRecordAfterDeleteSuccess": 28,
				"OnModelUpdate":              4, // commentHistory and discussionHistory
				"OnModelUpdateExecute":       4,
				"OnModelAfterUpdateSuccess":  4,
				"OnRecordUpdate":             4,
				"OnRecordUpdateExecute":      4,
				"OnRecordAfterUpdateSuccess": 4,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
