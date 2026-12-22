package bugstage

import (
	"net/http"
	"strings"
	"testing"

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
				`"totalItems":7`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       7,
			},
		},
		{
			Name:   "regular user (no private owner)",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":7`,
			},
			NotExpectedContent: []string{
				`"changes"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       7,
			},
		},
		{
			Name:   "regular user (private owner)",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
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
			Name:           "guest accessing history of public discussion",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussionHistory/records/405njfniq66uf8q",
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
			Name:            "guest accessing history of private discussion",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user accessing history of public discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records/405njfniq66uf8q",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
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
			Name:   "regular user accessing history of private discussion that they are not author of",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user accessing history of their own private discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionHistory/records/1dekk5hp7j74n2f",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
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
