package bugstage

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestDiscussionWatchersList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussionWatchers/records",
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
			Name:   "regular user (no watched discussions)",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionWatchers/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular5@example.com"),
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
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionWatchers/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":3`,
				`"user":"j4fpu9osy4a032w"`,
				`"id":"x19x97fydxaa7qa"`,
				`"id":"2toyyzair4jqz1y"`,
				`"id":"1mfocb6hpw4hyc2"`,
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
			URL:    "/api/collections/discussionWatchers/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":3`,
				`"user":"hfbbr4l156nrcrm"`,
				`"id":"hzn6q0rke3dfggc"`,
				`"id":"pf4etcjnrji9ool"`,
				`"id":"re05kl01xr8pr5b"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       3,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestDiscussionWatcherView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user accessing another user watch state",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user accessing their own watch state",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"1mfocb6hpw4hyc2"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		// ---
		{
			Name:   "maintainer accessing another user watch state",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer accessing their own watch state",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionWatchers/records/re05kl01xr8pr5b",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"re05kl01xr8pr5b"`,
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

func TestDiscussionWatcherCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:   "guest",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionWatchers/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-5",
				"user":"b2czq1yupxvpcko",
				"active":true
			}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user creating watch state for another user",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionWatchers/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-5",
				"user":"gv20cwaj5gi2lr8",
				"active":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular4@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating watch state for themself",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionWatchers/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-5",
				"user":"b2czq1yupxvpcko",
				"active":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular4@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-5"`,
				`"user":"b2czq1yupxvpcko"`,
				`"active":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnModelCreate":              1,
				"OnModelValidate":            1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordValidate":           1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
				"OnRecordEnrich":             1,
			},
		},
		{
			Name:   "regular user creating watch state for themself in private discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionWatchers/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-4",
				"user":"b2czq1yupxvpcko",
				"active":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular4@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "maintainer creating watch state for another user",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionWatchers/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-4",
				"user":"gv20cwaj5gi2lr8",
				"active":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer creating watch state for themself in private discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionWatchers/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-4",
				"user":"i9yke304hd7b1z1",
				"active":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-4"`,
				`"user":"i9yke304hd7b1z1"`,
				`"active":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnModelCreate":              1,
				"OnModelValidate":            1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordValidate":           1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
				"OnRecordEnrich":             1,
			},
		},
		{
			Name:   "required validators",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionWatchers/records",
			Body:   strings.NewReader(`{"user":"i9yke304hd7b1z1"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"discussion":{"code":"validation_required"`,
			},
			NotExpectedContent: []string{
				`"active"`,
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
			Name:   "unique state per user and discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionWatchers/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"user":"hfbbr4l156nrcrm",
				"active":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"discussion":{"code":"validation_not_unique"`,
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
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestDiscussionWatcherUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPatch,
			URL:             "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Body:            strings.NewReader(`{"active":false}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user updating another user watch state",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Body:   strings.NewReader(`{"active":false}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user updating their own watch state",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Body:   strings.NewReader(`{"active":false}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"1mfocb6hpw4hyc2"`,
				`"active":false`,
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
		// ---
		{
			Name:   "maintainer updating another user watch state",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Body:   strings.NewReader(`{"active":false}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer updating their own watch state",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussionWatchers/records/re05kl01xr8pr5b",
			Body:   strings.NewReader(`{"active":false}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"re05kl01xr8pr5b"`,
				`"active":false`,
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
			Name:   "disallow discussion reassignment",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussionWatchers/records/re05kl01xr8pr5b",
			Body:   strings.NewReader(`{"discussion":"kbsa9ch7hwyx0ck-5"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "disallow user reassignment",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussionWatchers/records/re05kl01xr8pr5b",
			Body:   strings.NewReader(`{"user":"j4fpu9osy4a032w"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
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

func TestDiscussionWatcherDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user deleting another user watch state",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user deleting their own watch state",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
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
		// ---
		{
			Name:   "maintainer deleting another user watch state",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussionWatchers/records/1mfocb6hpw4hyc2",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer deleting their own watch state",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussionWatchers/records/re05kl01xr8pr5b",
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
