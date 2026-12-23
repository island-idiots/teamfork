package bugstage

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestCommentHistoryList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/commentHistory/records",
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
			URL:    "/api/collections/commentHistory/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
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
			Name:           "regular user (member of project_a)",
			Method:         http.MethodGet,
			URL:            "/api/collections/commentHistory/records",
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":6`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       6,
			},
		},
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":10`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       10,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestCommentHistoryView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest (no role)",
			Method:          http.MethodGet,
			URL:             "/api/collections/commentHistory/records/qffgclfev0j816a",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "regular user without a role on the project",
			Method:          http.MethodGet,
			URL:             "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			Headers:         map[string]string{"Authorization": getAuthToken(t, "users", "regular2@example.com")},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) accessing comment history in the project",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records/qffgclfev0j816a",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"qffgclfev0j816a"`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "regular user accessing their own comment history, after being granted a role",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"knnru0mp1s3qhcf"`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		// ---
		{
			Name:   "maintainer accessing history of a comment in public discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records/qffgclfev0j816a",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"qffgclfev0j816a"`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "maintainer accessing history of a comment in private discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"knnru0mp1s3qhcf"`,
			},
			NotExpectedContent: []string{
				`"changes"`,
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

func TestCommentHistoryCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest trying to create history of a comment in a public discussion",
			Method:          http.MethodPost,
			URL:             "/api/collections/commentHistory/records",
			Body:            strings.NewReader(`{"comment":"p9cslvk1iv10pnl","editor":"1d2c8d5fyd02q67","changes":{"a":1}}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to create history of a comment in a public discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/commentHistory/records",
			Body:   strings.NewReader(`{"comment":"p9cslvk1iv10pnl","editor":"1d2c8d5fyd02q67","changes":{"a":1}}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer trying to create history of a comment in a public discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/commentHistory/records",
			Body:   strings.NewReader(`{"comment":"p9cslvk1iv10pnl","editor":"1d2c8d5fyd02q67","changes":{"a":1}}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestCommentHistoryUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest trying to update history of a comment in a public discussion",
			Method:          http.MethodPatch,
			URL:             "/api/collections/commentHistory/records/qffgclfev0j816a",
			Body:            strings.NewReader(`{"changes":{"a":1}}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to update history of a comment in a public discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/commentHistory/records/qffgclfev0j816a",
			Body:   strings.NewReader(`{"changes":{"a":1}}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer trying to update history of a comment in a public discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/commentHistory/records/qffgclfev0j816a",
			Body:   strings.NewReader(`{"changes":{"a":1}}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestCommentHistoryDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (owner)",
			Method: http.MethodDelete,
			URL:    "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer",
			Method: http.MethodDelete,
			URL:    "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
