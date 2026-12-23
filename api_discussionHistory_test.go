package bugstage

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestDiscussionHistoryList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussionHistory/records",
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
			URL:    "/api/collections/discussionHistory/records",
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
			URL:            "/api/collections/discussionHistory/records",
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":9`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       9,
			},
		},
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":11`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       11,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestDiscussionHistoryView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest (no role)",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussionHistory/records/405njfniq66uf8q",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "regular user without a role on the project",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
			Headers:         map[string]string{"Authorization": getAuthToken(t, "users", "regular2@example.com")},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) accessing history in the project",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records/405njfniq66uf8q",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"405njfniq66uf8q"`,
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
			Name:   "regular user accessing their own discussion's history, after being granted a role",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"1dekk5hp7j74n2f"`,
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
			Name:   "maintainer accessing history of public discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records/405njfniq66uf8q",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"405njfniq66uf8q"`,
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
			Name:   "maintainer accessing history of private discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"1dekk5hp7j74n2f"`,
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

func TestDiscussionHistoryCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest trying to create history of a public discussion",
			Method:          http.MethodPost,
			URL:             "/api/collections/discussionHistory/records",
			Body:            strings.NewReader(`{"discussion":"98k12q3whuqz6bh-1","editor":"1d2c8d5fyd02q67","changes":{"a":1}}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to create history of a public discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionHistory/records",
			Body:   strings.NewReader(`{"discussion":"98k12q3whuqz6bh-1","editor":"1d2c8d5fyd02q67","changes":{"a":1}}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer trying to create history of a public discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussionHistory/records",
			Body:   strings.NewReader(`{"discussion":"98k12q3whuqz6bh-1","editor":"1d2c8d5fyd02q67","changes":{"a":1}}`),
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

func TestDiscussionHistoryUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest trying to update history of a public discussion",
			Method:          http.MethodPatch,
			URL:             "/api/collections/discussionHistory/records/405njfniq66uf8q",
			Body:            strings.NewReader(`{"changes":{"a":1}}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to update history of a public discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussionHistory/records/405njfniq66uf8q",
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
			Name:   "maintainer trying to update history of a public discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussionHistory/records/405njfniq66uf8q",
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

func TestDiscussionHistoryDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (owner)",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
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
			URL:    "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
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
