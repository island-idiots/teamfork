package bugstage

import (
	"net/http"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestDiscussionStatsList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussionStats/records",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":4`,
				`"id":"kbsa9ch7hwyx0ck-5"`,
				`"id":"kbsa9ch7hwyx0ck-6"`,
				`"id":"kbsa9ch7hwyx0ck-3"`,
				`"id":"98k12q3whuqz6bh-1"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       4,
			},
		},
		{
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":4`,
				`"id":"kbsa9ch7hwyx0ck-5"`,
				`"id":"kbsa9ch7hwyx0ck-6"`,
				`"id":"kbsa9ch7hwyx0ck-3"`,
				`"id":"98k12q3whuqz6bh-1"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       4,
			},
		},
		{
			Name:   "regular user (private discussion owner)",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":5`,
				`"id":"kbsa9ch7hwyx0ck-5"`,
				`"id":"kbsa9ch7hwyx0ck-6"`,
				`"id":"kbsa9ch7hwyx0ck-3"`,
				`"id":"kbsa9ch7hwyx0ck-4"`,
				`"id":"98k12q3whuqz6bh-1"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       5,
			},
		},
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":5`,
				`"id":"kbsa9ch7hwyx0ck-5"`,
				`"id":"kbsa9ch7hwyx0ck-6"`,
				`"id":"kbsa9ch7hwyx0ck-3"`,
				`"id":"kbsa9ch7hwyx0ck-4"`,
				`"id":"98k12q3whuqz6bh-1"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       5,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestDiscussionStatsView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest accessing public discussion stats",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-6",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-6"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:            "guest accessing private discussion stats",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-4",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user accessing public discussion stats",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-6",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-6"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "regular user accessing private discussion stats that they ARE NOT an owner of",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user accessing private discussion stats that they ARE owner of",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-4"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		// ---
		{
			Name:   "maintainer accessing public discussion stats",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-6",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-6"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "maintainer accessing private discussion stats",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-4"`,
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
