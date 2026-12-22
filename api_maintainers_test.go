package bugstage

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestMaintainersList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/maintainers/records",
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
		{
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/maintainers/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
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
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/api/collections/maintainers/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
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

func TestMaintainerView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/maintainers/records/amqvcd6xsk558l0",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"amqvcd6xsk558l0"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/maintainers/records/amqvcd6xsk558l0",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"amqvcd6xsk558l0"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/api/collections/maintainers/records/amqvcd6xsk558l0",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"amqvcd6xsk558l0"`,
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

func TestMaintainerCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPost,
			URL:             "/api/collections/maintainers/records",
			Body:            strings.NewReader(`{"user":"j4fpu9osy4a032w"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodPost,
			URL:    "/api/collections/maintainers/records",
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
			Name:   "maintainer (another maintainer rel)",
			Method: http.MethodPost,
			URL:    "/api/collections/maintainers/records",
			Body:   strings.NewReader(`{"user":"j4fpu9osy4a032w"}`),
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

func TestMaintainerUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPatch,
			URL:             "/api/collections/maintainers/records/amqvcd6xsk558l0",
			Body:            strings.NewReader(`{"user":"j4fpu9osy4a032w"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodPatch,
			URL:    "/api/collections/maintainers/records/amqvcd6xsk558l0",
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
			Name:   "maintainer (another maintainer rel)",
			Method: http.MethodPatch,
			URL:    "/api/collections/maintainers/records/amqvcd6xsk558l0",
			Body:   strings.NewReader(`{"user":"hfbbr4l156nrcrm"}`),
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

func TestMaintainerDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/maintainers/records/amqvcd6xsk558l0",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodDelete,
			URL:    "/api/collections/maintainers/records/amqvcd6xsk558l0",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer (another maintainer rel)",
			Method: http.MethodDelete,
			URL:    "/api/collections/maintainers/records/amqvcd6xsk558l0",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer (their own rel)",
			Method: http.MethodDelete,
			URL:    "/api/collections/maintainers/records/ohvc1sy5ptfrc5s",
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
