package bugstage

import (
	"net/http"
	"strings"
	"testing"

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
			Name:   "regular user (no private owner)",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestApp,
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
			Name:   "regular user (private owner)",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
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
			Name:           "guest accessing history of a comment in public discussion",
			Method:         http.MethodGet,
			URL:            "/api/collections/commentHistory/records/qffgclfev0j816a",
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
			Name:            "guest accessing history of a comment in private discussion",
			Method:          http.MethodGet,
			URL:             "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user accessing history of a comment in public discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records/qffgclfev0j816a",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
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
			Name:   "regular user accessing history of a comment in private discussion that they are not author of",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user accessing history of a comment in their own private discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/commentHistory/records/knnru0mp1s3qhcf",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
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
