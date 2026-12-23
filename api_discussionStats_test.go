package bugstage

import (
	"net/http"
	"testing"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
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
			URL:    "/api/collections/discussionStats/records",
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
			// member sees every discussion's stats in the project
			Name:           "regular user (member of project_a)",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussionStats/records",
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":4`,
				`"id":"kbsa9ch7hwyx0ck-5"`,
				`"id":"kbsa9ch7hwyx0ck-6"`,
				`"id":"kbsa9ch7hwyx0ck-3"`,
				`"id":"kbsa9ch7hwyx0ck-4"`,
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       4,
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
			Name:            "guest (no role)",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-6",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "regular user without a role on the project",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-4",
			Headers:         map[string]string{"Authorization": getAuthToken(t, "users", "regular2@example.com")},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) accessing discussion stats in the project",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-6",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular2@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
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
			Name:   "regular user accessing their own discussion's stats, after being granted a role",
			Method: http.MethodGet,
			URL:    "/api/collections/discussionStats/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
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
			Name:   "maintainer accessing discussion stats",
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
			Name:   "maintainer accessing another discussion's stats",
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
