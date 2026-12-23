package bugstage

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestSSHKeysList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/sshKeys/records",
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
			URL:    "/api/collections/sshKeys/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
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
			Name:   "maintainer (owner)",
			Method: http.MethodGet,
			URL:    "/api/collections/sshKeys/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":2`,
				`"user":"hfbbr4l156nrcrm"`,
				`"name":"key1"`,
				`"name":"key2"`,
			},
			NotExpectedContent: []string{
				"fingerprint",
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       2,
			},
		},
		{
			Name:   "maintainer (different user)",
			Method: http.MethodGet,
			URL:    "/api/collections/sshKeys/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":1`,
				`"user":"i9yke304hd7b1z1"`,
				`"name":"key3"`,
			},
			NotExpectedContent: []string{
				"fingerprint",
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestSSHKeyView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodGet,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer (different user)",
			Method: http.MethodGet,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer (owner)",
			Method: http.MethodGet,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"0dzs70y1ecct7pw"`,
			},
			NotExpectedContent: []string{
				"fingerprint",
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

func TestSSHKeyCreate(t *testing.T) {
	t.Parallel()

	examplePublicKey := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDxFeope3wtWf6VNIsraRnyAgGkTlovA+IAzR5L2X3Pa example"

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPost,
			URL:             "/api/collections/sshKeys/records",
			Body:            strings.NewReader(`{"user":"hfbbr4l156nrcrm","name":"key3","publicKey":"` + examplePublicKey + `"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			// sshKeys.createRule dropped its maintainer gate entirely (see
			// docs/features/project-roles-rbac.md §8): any authenticated user
			// can register their own key now, since actual push authorization
			// is enforced separately per-repo via writeRepositories.
			Name:   "regular user registering their own key",
			Method: http.MethodPost,
			URL:    "/api/collections/sshKeys/records",
			Body:   strings.NewReader(`{"user":"j4fpu9osy4a032w","name":"key3","publicKey":"` + examplePublicKey + `"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"user":"j4fpu9osy4a032w"`,
				`"name":"key3"`,
				`"publicKey":"` + examplePublicKey + `"`,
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
			Name:   "maintainer",
			Method: http.MethodPost,
			URL:    "/api/collections/sshKeys/records",
			Body:   strings.NewReader(`{"user":"hfbbr4l156nrcrm","name":"key3","publicKey":"` + examplePublicKey + `"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"user":"hfbbr4l156nrcrm"`,
				`"name":"key3"`,
				`"publicKey":"` + examplePublicKey + `"`,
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
			Name:   "trying to assign a different maintainer",
			Method: http.MethodPost,
			URL:    "/api/collections/sshKeys/records",
			Body:   strings.NewReader(`{"user":"i9yke304hd7b1z1","name":"new_key","publicKey":"` + examplePublicKey + `"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "required validators",
			Method: http.MethodPost,
			URL:    "/api/collections/sshKeys/records",
			Body:   strings.NewReader(`{"user":"hfbbr4l156nrcrm"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"name":{"code":"validation_required"`,
				`"publicKey":{"code":"validation_required"`,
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
			Name:   "unique name per user",
			Method: http.MethodPost,
			URL:    "/api/collections/sshKeys/records",
			Body:   strings.NewReader(`{"user":"hfbbr4l156nrcrm","name":"key1","publicKey":"` + examplePublicKey + `"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"user":{"code":"validation_not_unique"`,
				`"name":{"code":"validation_not_unique"`,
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
			Name:   "invalid publicKey",
			Method: http.MethodPost,
			URL:    "/api/collections/sshKeys/records",
			Body:   strings.NewReader(`{"user":"hfbbr4l156nrcrm","name":"key3","publicKey":"invalid"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"publicKey":{"code":"invalid_public_key"`,
			},
			ExpectedEvents: map[string]int{
				"*":                        0,
				"OnModelAfterCreateError":  1,
				"OnModelCreate":            1,
				"OnRecordAfterCreateError": 1,
				"OnRecordCreate":           1,
				"OnRecordCreateRequest":    1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestSSHKeyUpdate(t *testing.T) {
	t.Parallel()

	examplePublicKey := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDxFeope3wtWf6VNIsraRnyAgGkTlovA+IAzR5L2X3Pa example"

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodPatch,
			URL:             "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Body:            strings.NewReader(`{"publicKey":"` + examplePublicKey + `"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodPatch,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Body:   strings.NewReader(`{"publicKey":"` + examplePublicKey + `"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer",
			Method: http.MethodPatch,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Body:   strings.NewReader(`{"publicKey":"` + examplePublicKey + `"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"publicKey":"` + examplePublicKey + `"`,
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
			Name:   "trying to change to a different maintainer",
			Method: http.MethodPatch,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Body:   strings.NewReader(`{"publicKey":"` + examplePublicKey + `","user":"i9yke304hd7b1z1"}`),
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

func TestSSHKeyDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest",
			Method:          http.MethodDelete,
			URL:             "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user",
			Method: http.MethodDelete,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer (different user)",
			Method: http.MethodDelete,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer (owner)",
			Method: http.MethodDelete,
			URL:    "/api/collections/sshKeys/records/0dzs70y1ecct7pw",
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
