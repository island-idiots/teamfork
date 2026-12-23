package bugstage

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// bans is now a superuser-only collection (see
// docs/features/project-roles-rbac.md §8): no permission in the new role
// catalog covers user moderation, so every declarative rule was set to nil
// rather than mapped onto a role permission. Holding the global Admin role
// (e.g. test@example.com) is no longer enough - only an actual superuser
// can list/view/create/update/delete bans.

func TestBansList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/bans/records",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/bans/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "global Admin role holder (not a superuser)",
			Method: http.MethodGet,
			URL:    "/api/collections/bans/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "superuser",
			Method: http.MethodGet,
			URL:    "/api/collections/bans/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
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

func TestBanView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/bans/records/mh23u8wm0l3ihbo",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "global Admin role holder (not a superuser)",
			Method: http.MethodGet,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "superuser",
			Method: http.MethodGet,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"mh23u8wm0l3ihbo"`,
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

func TestBanCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPost,
			URL:             "/api/collections/bans/records",
			Body:            strings.NewReader(`{"user":"j4fpu9osy4a032w"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular same user",
			Method: http.MethodPost,
			URL:    "/api/collections/bans/records",
			Body:   strings.NewReader(`{"user":"j4fpu9osy4a032w"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "global Admin role holder (not a superuser)",
			Method: http.MethodPost,
			URL:    "/api/collections/bans/records",
			Body:   strings.NewReader(`{"user":"j4fpu9osy4a032w"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "superuser - minimal valid data",
			Method: http.MethodPost,
			URL:    "/api/collections/bans/records",
			Body:   strings.NewReader(`{"user":"j4fpu9osy4a032w"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"user":"j4fpu9osy4a032w"`,
				`"note":""`,
				`"until":""`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelCreate":              1,
				"OnModelValidate":            1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordValidate":           1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "duplicated ban",
			Method: http.MethodPost,
			URL:    "/api/collections/bans/records",
			Body:   strings.NewReader(`{"user":"b2czq1yupxvpcko"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"user":{"code":"validation_not_unique"`,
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
		{
			Name:   "banning a global role holder",
			Method: http.MethodPost,
			URL:    "/api/collections/bans/records",
			Body:   strings.NewReader(`{"user":"hfbbr4l156nrcrm"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"user":{"code":"no_global_role_ban"`,
			},
			ExpectedEvents: map[string]int{
				"*":                        0,
				"OnRecordCreateRequest":    1,
				"OnModelCreate":            1,
				"OnModelAfterCreateError":  1,
				"OnRecordCreate":           1,
				"OnRecordAfterCreateError": 1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestBanUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPatch,
			URL:             "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Body:            strings.NewReader(`{"note":"abc"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodPatch,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Body:   strings.NewReader(`{"note":"abc"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "global Admin role holder (not a superuser)",
			Method: http.MethodPatch,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Body:   strings.NewReader(`{"note":"abc"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "superuser",
			Method: http.MethodPatch,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Body:   strings.NewReader(`{"note":"abc"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"mh23u8wm0l3ihbo"`,
				`"note":"abc"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordUpdateRequest":      1,
				"OnModelValidate":            1,
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordValidate":           1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnRecordEnrich":             1,
			},
		},
		{
			Name:   "validators check",
			Method: http.MethodPatch,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Body: strings.NewReader(`{
				"user":"",
				"until":"",
				"note":"` + strings.Repeat("a", 501) + `"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"note":{"code":"validation_max_text_constraint"`,
				`"user":{"code":"validation_required"`,
			},
			NotExpectedContent: []string{
				`"until":`,
			},
			ExpectedEvents: map[string]int{
				"*":                        0,
				"OnRecordUpdateRequest":    1,
				"OnModelUpdate":            1,
				"OnModelValidate":          1,
				"OnModelAfterUpdateError":  1,
				"OnRecordUpdate":           1,
				"OnRecordValidate":         1,
				"OnRecordAfterUpdateError": 1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestBanDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/bans/records/mh23u8wm0l3ihbo",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodDelete,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "global Admin role holder (not a superuser)",
			Method: http.MethodDelete,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "superuser",
			Method: http.MethodDelete,
			URL:    "/api/collections/bans/records/mh23u8wm0l3ihbo",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "_superusers", "test@example.com"),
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
