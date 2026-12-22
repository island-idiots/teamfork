package bugstage

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

func TestCommentsList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/comments/records",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":9`,
			},
			NotExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-4"`, // private
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       9,
			},
		},
		{
			Name:   "regular user (no private author)",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":9`,
			},
			NotExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-4"`, // private
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       9,
			},
		},
		{
			Name:   "regular banned user",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular4@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":9`,
			},
			NotExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-4"`, // private
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       9,
			},
		},
		{
			Name:   "regular user (private author)",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":12`,
				`"discussion":"kbsa9ch7hwyx0ck-4"`, // private
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       12,
			},
		},
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":12`,
				`"discussion":"kbsa9ch7hwyx0ck-4"`, // private
			},
			ExpectedEvents: map[string]int{
				"*":                    0,
				"OnRecordsListRequest": 1,
				"OnRecordEnrich":       12,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestCommentView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:           "guest accessing comment in public discussion",
			Method:         http.MethodGet,
			URL:            "/api/collections/comments/records/c8q22b9xnkhmwh7",
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"c8q22b9xnkhmwh7"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:            "guest accessing comment in private discussion",
			Method:          http.MethodGet,
			URL:             "/api/collections/comments/records/y6q9yvghaiax8v1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user accessing comment in public discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records/c8q22b9xnkhmwh7",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"c8q22b9xnkhmwh7"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "banned user accessing comment in public discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records/c8q22b9xnkhmwh7",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular4@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"c8q22b9xnkhmwh7"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "regular user accessing comment in private discussion that they are not author of",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records/y6q9yvghaiax8v1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user accessing comment in their own private discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records/y6q9yvghaiax8v1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"y6q9yvghaiax8v1"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		// ---
		{
			Name:   "maintainer accessing comment in public discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records/c8q22b9xnkhmwh7",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"c8q22b9xnkhmwh7"`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			Name:   "maintainer accessing comment in private discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/comments/records/y6q9yvghaiax8v1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"y6q9yvghaiax8v1"`,
			},
			NotExpectedContent: []string{
				// test2 id, aka. test that the comment author is somebody else
				`"author":"i9yke304hd7b1z1"`,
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

func TestCommentCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:   "guest creating comment in public discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"author":"j4fpu9osy4a032w",
				"content":"test_new"
			}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user creating comment for someone else",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"author":"j4fpu9osy4a032w",
				"content":"test_new"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating comment for themself",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"author":"j4fpu9osy4a032w",
				"content":"test_new"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			// check at least once that the lastActivity was updated
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				discussion, err := app.FindRecordById("discussions", "kbsa9ch7hwyx0ck-3")
				if err != nil {
					t.Fatal(err)
				}

				now := types.NowDateTime().Add(-3 * time.Second) // now-leeway
				lastActivity := discussion.GetDateTime("lastActivity")
				if lastActivity.Before(now) {
					t.Fatalf("Expected discussion's lastActivity to be update, got %v", lastActivity)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-3"`,
				`"author":"j4fpu9osy4a032w"`,
				`"content":"test_new"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordCreateRequest": 1,
				"OnRecordEnrich":        1,
				// + notification
				"OnModelCreate":              2,
				"OnModelCreateExecute":       2,
				"OnModelAfterCreateSuccess":  2,
				"OnRecordCreate":             2,
				"OnRecordCreateExecute":      2,
				"OnRecordAfterCreateSuccess": 2,
				// discussion's lastActivity update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            3,
				"OnRecordValidate":           3,
			},
		},
		{
			Name:   "regular user creating comment in locked discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-6",
				"author":"1d2c8d5fyd02q67",
				"content":"test_new"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating comment in private discussion they don't have access",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-4",
				"author":"1d2c8d5fyd02q67",
				"content":"test_new"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating comment in private discussion they have access",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-4",
				"author":"j4fpu9osy4a032w",
				"content":"test_new"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-4"`,
				`"author":"j4fpu9osy4a032w"`,
				`"content":"test_new"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordCreateRequest": 1,
				"OnRecordEnrich":        1,
				// + 1 notification
				"OnModelCreate":              2,
				"OnModelCreateExecute":       2,
				"OnModelAfterCreateSuccess":  2,
				"OnRecordCreate":             2,
				"OnRecordCreateExecute":      2,
				"OnRecordAfterCreateSuccess": 2,
				// discussion's lastActivity update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            3,
				"OnRecordValidate":           3,
			},
		},
		{
			Name:   "regular user creating minimized comment",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-4",
				"author":"j4fpu9osy4a032w",
				"content":"test_new",
				"minimized":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating reply to the same discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"98k12q3whuqz6bh-1",
				"author":"j4fpu9osy4a032w",
				"replyTo":"p9cslvk1iv10pnl",
				"content":"test_reply"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"discussion":"98k12q3whuqz6bh-1"`,
				`"author":"j4fpu9osy4a032w"`,
				`"replyTo":"p9cslvk1iv10pnl"`,
				`"content":"test_reply"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordCreateRequest": 1,
				"OnRecordEnrich":        1,
				// create + watch + notification
				"OnModelCreate":              3,
				"OnModelCreateExecute":       3,
				"OnModelAfterCreateSuccess":  3,
				"OnRecordCreate":             3,
				"OnRecordCreateExecute":      3,
				"OnRecordAfterCreateSuccess": 3,
				// discussion's lastActivity update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            4,
				"OnRecordValidate":           4,
			},
		},
		{
			Name:   "regular user creating reply to a different discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"author":"j4fpu9osy4a032w",
				"replyTo":"p9cslvk1iv10pnl",
				"content":"test_reply"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "banned user creating comment for themself",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"author":"b2czq1yupxvpcko",
				"content":"test_new"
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
			Name:   "maintainer creating comment for someone else",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"author":"hfbbr4l156nrcrm",
				"content":"test_new"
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
			Name:   "maintainer creating comment for themself",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"author":"hfbbr4l156nrcrm",
				"content":"test_new",
				"minimized":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-3"`,
				`"author":"hfbbr4l156nrcrm"`,
				`"content":"test_new"`,
				`"minimized":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordCreateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
				// discussion's lastActivity update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            2,
				"OnRecordValidate":           2,
			},
		},
		{
			Name:   "maintainer creating comment for themself in private discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-4",
				"author":"i9yke304hd7b1z1",
				"content":"test_new",
				"minimized":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test2@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"discussion":"kbsa9ch7hwyx0ck-4"`,
				`"author":"i9yke304hd7b1z1"`,
				`"content":"test_new"`,
				`"minimized":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordCreateRequest": 1,
				"OnRecordEnrich":        1,
				// create + watch as new participant
				"OnModelCreate":              2,
				"OnModelCreateExecute":       2,
				"OnModelAfterCreateSuccess":  2,
				"OnRecordCreate":             2,
				"OnRecordCreateExecute":      2,
				"OnRecordAfterCreateSuccess": 2,
				// discussion's lastActivity update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            3,
				"OnRecordValidate":           3,
			},
		},
		{
			Name:   "maintainer creating reply to the same discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"98k12q3whuqz6bh-1",
				"author":"hfbbr4l156nrcrm",
				"replyTo":"p9cslvk1iv10pnl",
				"content":"test_reply"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"discussion":"98k12q3whuqz6bh-1"`,
				`"author":"hfbbr4l156nrcrm"`,
				`"replyTo":"p9cslvk1iv10pnl"`,
				`"content":"test_reply"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordCreateRequest": 1,
				"OnRecordEnrich":        1,
				// create + watch + notification
				"OnModelCreate":              3,
				"OnModelCreateExecute":       3,
				"OnModelAfterCreateSuccess":  3,
				"OnRecordCreate":             3,
				"OnRecordCreateExecute":      3,
				"OnRecordAfterCreateSuccess": 3,
				// discussion's lastActivity update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            4,
				"OnRecordValidate":           4,
			},
		},
		{
			Name:   "maintainer creating reply to a different discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"discussion":"kbsa9ch7hwyx0ck-3",
				"author":"hfbbr4l156nrcrm",
				"replyTo":"p9cslvk1iv10pnl",
				"content":"test_reply"
			}`),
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
			URL:    "/api/collections/comments/records",
			Body: strings.NewReader(`{
				"author":"hfbbr4l156nrcrm"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"discussion":{"code":"validation_required"`,
				`"content":{"code":"validation_required"`,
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
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestCommentUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest updating comment in public discussion",
			Method:          http.MethodPatch,
			URL:             "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:            strings.NewReader(`{"content":"updated"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user updating someone else comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user updating their comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordUpdateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            2,
				"OnRecordValidate":           2,
				// commentHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "regular user updating their comment in private discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/d1ihclpjncdl614",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordUpdateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            2,
				"OnRecordValidate":           2,
				// commentHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "regular user updating their comment in locked discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/aqvfmf1z2ifsgep",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to change the author of their comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"author":"1d2c8d5fyd02q67"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to change the minimized state of their comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"minimized":true}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to change the replyTo of their comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"replyTo":"1lufsxtcx1epwg8"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to change the discussion of their comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"discussion":"p9cslvk1iv10pnl"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "banned user updating their comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				bans, err := app.FindCollectionByNameOrId("bans")
				if err != nil {
					t.Fatal(err)
				}

				user, err := app.FindAuthRecordByEmail("users", "regular1@example.com")
				if err != nil {
					t.Fatal(err)
				}

				ban := core.NewRecord(bans)
				ban.Set("user", user.Id)
				err = app.Save(ban)
				if err != nil {
					t.Fatal(err)
				}
			},
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "maintainer updating someone else comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"content":"updated","minimized":true}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"updated"`,
				`"minimized":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordUpdateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            2,
				"OnRecordValidate":           2,
				// commentHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "maintainer updating comment in locked discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/aqvfmf1z2ifsgep",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordUpdateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            2,
				"OnRecordValidate":           2,
				// commentHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "maintainer updating comment in private discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/d1ihclpjncdl614",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordUpdateRequest":      1,
				"OnRecordEnrich":             1,
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				"OnModelValidate":            2,
				"OnRecordValidate":           2,
				// commentHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "maintainer trying to change the replyTo of a comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"replyTo":"1lufsxtcx1epwg8"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer trying to change the discussion of a comment",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/yqaohgyz15rri5c",
			Body:   strings.NewReader(`{"discussion":"p9cslvk1iv10pnl"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// --- history rotation
		{
			Name:   "updating comment that has 1 history left before rotation",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/p9cslvk1iv10pnl",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				total, err := app.CountRecords("commentHistory", dbx.HashExp{
					"comment": "p9cslvk1iv10pnl",
				})
				if err != nil {
					t.Fatal(err)
				}

				if total != 5 {
					t.Fatalf("Expected %d comment history records, got %d", 5, total)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordUpdateRequest": 1,
				// comment update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				// new history record
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
				// ---
				"OnModelValidate":  2,
				"OnRecordValidate": 2,
				"OnRecordEnrich":   1,
			},
		},
		{
			Name:   "updating comment that has already reached the max allowed history",
			Method: http.MethodPatch,
			URL:    "/api/collections/comments/records/acx0qyrbxeu3ly3",
			Body:   strings.NewReader(`{"content":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				var oldestId string

				err := app.RecordQuery("commentHistory").
					Select("id").
					Where(dbx.HashExp{"comment": "acx0qyrbxeu3ly3"}).
					OrderBy("created asc").
					Limit(1).
					Row(&oldestId)
				if err != nil || oldestId == "" {
					t.Fatalf("Expected non-empty history id (%v)", err)
				}

				app.Store().Set("testOldestId", oldestId)
			},
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				total, err := app.CountRecords("commentHistory", dbx.HashExp{
					"comment": "acx0qyrbxeu3ly3",
				})
				if err != nil {
					t.Fatal(err)
				}

				if total != 5 {
					t.Fatalf("Expected %d comment history records, got %d", 5, total)
				}

				_, err = app.FindRecordById("commentHistory", app.Store().Get("testOldestId").(string))
				if err == nil || !errors.Is(err, sql.ErrNoRows) {
					t.Fatalf("Expected the oldest comment history to be deleted (%v)", err)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"content":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordUpdateRequest": 1,
				// comment update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				// old history record
				"OnModelDelete":              1,
				"OnModelDeleteExecute":       1,
				"OnModelAfterDeleteSuccess":  1,
				"OnRecordDelete":             1,
				"OnRecordDeleteExecute":      1,
				"OnRecordAfterDeleteSuccess": 1,
				// new history record
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
				// ---
				"OnModelValidate":  2,
				"OnRecordValidate": 2,
				"OnRecordEnrich":   1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestCommentDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest deleting comment in public discussion",
			Method:          http.MethodDelete,
			URL:             "/api/collections/comments/records/c8q22b9xnkhmwh7",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest deleting comment in private discussion",
			Method:          http.MethodDelete,
			URL:             "/api/collections/comments/records/y6q9yvghaiax8v1",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user deleting comment of somebody else",
			Method: http.MethodDelete,
			URL:    "/api/collections/comments/records/1lufsxtcx1epwg8",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user deleting their comment",
			Method: http.MethodDelete,
			URL:    "/api/collections/comments/records/1lufsxtcx1epwg8",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "maintainer deleting comment in public discussion (with reply and history)",
			Method: http.MethodDelete,
			URL:    "/api/collections/comments/records/p9cslvk1iv10pnl",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordDeleteRequest":      1,
				"OnModelDelete":              5, // +1 reply +3 history
				"OnModelDeleteExecute":       5,
				"OnModelAfterDeleteSuccess":  5,
				"OnRecordDelete":             5,
				"OnRecordDeleteExecute":      5,
				"OnRecordAfterDeleteSuccess": 5,
			},
		},
		{
			Name:   "maintainer deleting comment in private discussion",
			Method: http.MethodDelete,
			URL:    "/api/collections/comments/records/elg3vil51u4g4uj",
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
		{
			Name:   "maintainer deleting comment in locked discussion",
			Method: http.MethodDelete,
			URL:    "/api/collections/comments/records/aqvfmf1z2ifsgep",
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
