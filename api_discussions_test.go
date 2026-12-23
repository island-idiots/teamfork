package bugstage

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

func TestDiscussionsList(t *testing.T) {
	t.Parallel()

	// discussions.private was removed entirely by the RBAC migration -
	// visibility is now purely project membership (any role at all), not a
	// per-record flag. A user with no role anywhere sees nothing.
	scenarios := []tests.ApiScenario{
		{
			Name:           "guest",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussions/records",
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
			URL:    "/api/collections/discussions/records",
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
			Name:   "banned user (no role on any project)",
			Method: http.MethodGet,
			URL:    "/api/collections/discussions/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular4@example.com"),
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
			// member sees every discussion in the project, not just their own
			Name:           "regular user (member of project_a)",
			Method:         http.MethodGet,
			URL:            "/api/collections/discussions/records",
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":4`,
				`"locked":true`,
				`"locked":false`,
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
			URL:    "/api/collections/discussions/records",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"totalItems":5`,
				`"locked":true`,
				`"locked":false`,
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

func TestDiscussionView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest (no role)",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussions/records/kbsa9ch7hwyx0ck-5",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "regular user without a role on the project",
			Method:          http.MethodGet,
			URL:             "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Headers:         map[string]string{"Authorization": getAuthToken(t, "users", "regular2@example.com")},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			// member sees it even though they're not its author
			Name:   "regular user who is a member of the project, viewing someone else's discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular2@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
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
		{
			Name:   "regular user viewing their own discussion, after being granted a role",
			Method: http.MethodGet,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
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
		{
			Name:   "regular user (member) viewing another discussion in the same project",
			Method: http.MethodGet,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-5",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-5"`,
				`"closed":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		{
			// banned users can still view, only posting/moderation is blocked
			Name:   "banned member viewing a discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-5",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular4@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular4@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-5"`,
				`"closed":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                   0,
				"OnRecordViewRequest": 1,
				"OnRecordEnrich":      1,
			},
		},
		// ---
		{
			Name:   "maintainer viewing someone else's discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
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
		{
			Name:   "maintainer viewing a discussion",
			Method: http.MethodGet,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-5",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-5"`,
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

func TestDiscussionCreate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:   "guest creating discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"title":"new_title",
				"content":"new_content",
				"category":"h0qp8ctvedkh9x5"
			}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user creating discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"j4fpu9osy4a032w",
				"title":"new_title",
				"content":"new_content",
				"category":"h0qp8ctvedkh9x5",
				"closed":true
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				project, err := app.FindRecordById("projects", "kbsa9ch7hwyx0ck")
				if err != nil {
					t.Fatal(err)
				}

				createdDiscussion, err := app.FindFirstRecordByData("discussions", "title", "new_title")
				if err != nil {
					t.Fatal(err)
				}

				expectedId := project.Id + "-" + project.GetString("discussionsCounter")
				if createdDiscussion.Id != expectedId {
					t.Fatalf("Expected discussion id %q, got %q", expectedId, createdDiscussion.Id)
				}

				// ensure that a watch preference has been created for the author
				_, err = app.FindFirstRecordByFilter("discussionWatchers", "discussion={:discussion} && user={:user}", dbx.Params{
					"discussion": createdDiscussion.Id,
					"user":       createdDiscussion.GetString("author"),
				})
				if err != nil {
					t.Fatalf("Expected the discussion author to have a watch rel, got error %v", err)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"author":"j4fpu9osy4a032w"`,
				`"title":"new_title"`,
				`"content":"new_content"`,
				`"category":"h0qp8ctvedkh9x5"`,
				`"closed":true`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordCreateRequest": 1,
				"OnRecordEnrich":        1,
				// discussion + watcher rel + notification
				"OnModelCreate":              3,
				"OnModelCreateExecute":       3,
				"OnModelAfterCreateSuccess":  3,
				"OnRecordCreate":             3,
				"OnRecordCreateExecute":      3,
				"OnRecordAfterCreateSuccess": 3,
				// project counter increment
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				// 3 create + 1 update
				"OnModelValidate":  4,
				"OnRecordValidate": 4,
			},
		},
		{
			Name:   "regular user creating discussion with labels",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"j4fpu9osy4a032w",
				"title":"new_title",
				"content":"new_content",
				"category":"h0qp8ctvedkh9x5",
				"labels":["mxu0xhvxkpla1w7"]
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating discussion with lastActivity",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"j4fpu9osy4a032w",
				"title":"new_title",
				"content":"new_content",
				"category":"h0qp8ctvedkh9x5",
				"lastActivity":"2050-01-02 03:04:05.678Z"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating discussion with pinColor",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"j4fpu9osy4a032w",
				"title":"new_title",
				"content":"new_content",
				"category":"h0qp8ctvedkh9x5",
				"pinColor":"#fff123"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating discussion with another user id",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"1d2c8d5fyd02q67",
				"title":"new_title",
				"content":"new_content",
				"category":"h0qp8ctvedkh9x5"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user creating discussion in locked category",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"j4fpu9osy4a032w",
				"title":"new_title",
				"content":"new_content",
				"category":"565n5bhc011trcn"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "banned user trying to create discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"b2czq1yupxvpcko",
				"title":"new_title",
				"content":"new_content",
				"category":"h0qp8ctvedkh9x5",
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular4@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular4@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "maintainer creating discussion",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"hfbbr4l156nrcrm",
				"title":"new_title",
				"content":"new_content",
				"category":"h0qp8ctvedkh9x5",
				"closed":true,
				"pinColor":"#fff123",
				"labels":["mxu0xhvxkpla1w7"]
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				project, err := app.FindRecordById("projects", "kbsa9ch7hwyx0ck")
				if err != nil {
					t.Fatal(err)
				}

				createdDiscussion, err := app.FindFirstRecordByData("discussions", "title", "new_title")
				if err != nil {
					t.Fatal(err)
				}

				expectedId := project.Id + "-" + project.GetString("discussionsCounter")
				if createdDiscussion.Id != expectedId {
					t.Fatalf("Expected discussion id %q, got %q", expectedId, createdDiscussion.Id)
				}

				// ensure that a watch preference has been created for the author
				_, err = app.FindFirstRecordByFilter("discussionWatchers", "discussion={:discussion} && user={:user}", dbx.Params{
					"discussion": createdDiscussion.Id,
					"user":       createdDiscussion.GetString("author"),
				})
				if err != nil {
					t.Fatalf("Expected the discussion author to have a watch rel, got error %v", err)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"author":"hfbbr4l156nrcrm"`,
				`"title":"new_title"`,
				`"content":"new_content"`,
				`"category":"h0qp8ctvedkh9x5"`,
				`"closed":true`,
				`"pinColor":"#fff123"`,
				`"labels":["mxu0xhvxkpla1w7"]`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordCreateRequest": 1,
				"OnRecordEnrich":        1,
				// discussion + watcher rel + notification
				"OnModelCreate":              3,
				"OnModelCreateExecute":       3,
				"OnModelAfterCreateSuccess":  3,
				"OnRecordCreate":             3,
				"OnRecordCreateExecute":      3,
				"OnRecordAfterCreateSuccess": 3,
				// project counter increment
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				// 3 create + 1 update
				"OnModelValidate":  4,
				"OnRecordValidate": 4,
			},
		},
		{
			Name:   "maintainer creating discussion in locked category",
			Method: http.MethodPost,
			URL:    "/api/collections/discussions/records",
			Body: strings.NewReader(`{
				"author":"hfbbr4l156nrcrm",
				"title":"new_title",
				"content":"new_content",
				"category":"565n5bhc011trcn"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				project, err := app.FindRecordById("projects", "kbsa9ch7hwyx0ck")
				if err != nil {
					t.Fatal(err)
				}

				createdDiscussion, err := app.FindFirstRecordByData("discussions", "title", "new_title")
				if err != nil {
					t.Fatal(err)
				}

				expectedId := project.Id + "-" + project.GetString("discussionsCounter")
				if createdDiscussion.Id != expectedId {
					t.Fatalf("Expected discussion id %q, got %q", expectedId, createdDiscussion.Id)
				}

				// ensure that a watch preference has been created for the author
				_, err = app.FindFirstRecordByFilter("discussionWatchers", "discussion={:discussion} && user={:user}", dbx.Params{
					"discussion": createdDiscussion.Id,
					"user":       createdDiscussion.GetString("author"),
				})
				if err != nil {
					t.Fatalf("Expected the discussion author to have a watch rel, got error %v", err)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"author":"hfbbr4l156nrcrm"`,
				`"title":"new_title"`,
				`"content":"new_content"`,
				`"category":"565n5bhc011trcn"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordCreateRequest": 1,
				"OnRecordEnrich":        1,
				// discussion + watcher rel (no notification: unlike the
				// "maintainer creating discussion" case above, no labels are
				// attached here and the only other project member - test2 -
				// doesn't subscribe to this project/category, so there's no
				// one left to notify once the author is excluded)
				"OnModelCreate":              2,
				"OnModelCreateExecute":       2,
				"OnModelAfterCreateSuccess":  2,
				"OnRecordCreate":             2,
				"OnRecordCreateExecute":      2,
				"OnRecordAfterCreateSuccess": 2,
				// project counter increment
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				// 2 create + 1 update
				"OnModelValidate":  3,
				"OnRecordValidate": 3,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestDiscussionUpdate(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest updating public discussion",
			Method:          http.MethodPatch,
			URL:             "/api/collections/discussions/records/kbsa9ch7hwyx0ck-5",
			Body:            strings.NewReader(`{"title":"updated"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest updating private discussion",
			Method:          http.MethodPatch,
			URL:             "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Body:            strings.NewReader(`{"title":"updated"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user without a role, changing the title of someone else's discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user without a role, changing the title of someone else's discussion in another project",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) changing the title of someone else's discussion in their project",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular2@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user changing the title of their own discussion, after being granted a role",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-4"`,
				`"title":"updated"`,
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
				// discussionHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "regular user changing the title of their own discussion, after being granted a role",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"98k12q3whuqz6bh-1"`,
				`"title":"updated"`,
				`"closed":false`,
				`"locked":false`,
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
				// discussionHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "regular user updating their own locked discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Body:   strings.NewReader(`{"title":"updated","locked":false}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				discussion, err := app.FindRecordById("discussions", "kbsa9ch7hwyx0ck-4")
				if err != nil {
					t.Fatal(err)
				}

				discussion.Set("locked", true)
				err = app.Save(discussion)
				if err != nil {
					t.Fatal(err)
				}

				app.ResetEventCalls()
			},
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) trying to change their discussion locked state",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"locked":true}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) trying to change their discussion pinColor",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"pinColor":"#ffffff"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user trying to change their discussion lastActivity date",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"lastActivity":"2050-01-02 03:04:05.678Z"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) trying to reassign their discussion to another user",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"author":"j4fpu9osy4a032w"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) trying to pin comment from another discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"pinnedComment":"1lufsxtcx1epwg8"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) trying to assign label from another discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"labels":["mxu0xhvxkpla1w7"]}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (member) trying to change the discussion category",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"category":["9hrw7x42jsijy82"]}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user bulk changing allowed fields in their own discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body: strings.NewReader(`{
				"title":"new_title",
				"content":"new_content",
				"closed":true,
				"pinnedComment":"p9cslvk1iv10pnl"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"98k12q3whuqz6bh-1"`,
				`"title":"new_title"`,
				`"content":"new_content"`,
				`"closed":true`,
				`"pinnedComment":"p9cslvk1iv10pnl"`,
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
				// discussionHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "regular user unpinning comment in their discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Body: strings.NewReader(`{
				"pinnedComment":""
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"pinnedComment":""`,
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
			Name:   "banned user trying to change the title of their own public discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory: setupTestAppWithRole("regular2@example.com", "98k12q3whuqz6bh", hooks.RoleMember),
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				bans, err := app.FindCollectionByNameOrId("bans")
				if err != nil {
					t.Fatal(err)
				}

				user, err := app.FindAuthRecordByEmail("users", "regular2@example.com")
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
			Name:   "maintainer changing the title of someone else private discussion",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"kbsa9ch7hwyx0ck-4"`,
				`"title":"updated"`,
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
				// discussionHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "maintainer bulk changing allowed fields",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body: strings.NewReader(`{
				"title":"new_title",
				"content":"new_content",
				"closed":true,
				"locked":true,
				"pinColor":"#fff123",
				"pinnedComment":"p9cslvk1iv10pnl",
				"labels":["mxu0xhvxkpla1w7","tnb66212k421t7h"],
				"category":"h0qp8ctvedkh9x5"
			}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"id":"98k12q3whuqz6bh-1"`,
				`"title":"new_title"`,
				`"content":"new_content"`,
				`"closed":true`,
				`"locked":true`,
				`"pinColor":"#fff123"`,
				`"pinnedComment":"p9cslvk1iv10pnl"`,
				`"labels":["mxu0xhvxkpla1w7","tnb66212k421t7h"]`,
				`"category":"h0qp8ctvedkh9x5"`,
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
				// discussionHistory create
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "maitainer trying to change the discussion author",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"author":"j4fpu9osy4a032w"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maitainer trying to change the discussion lastActivity date",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"lastActivity":"2050-01-02 03:04:05.678Z"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maitainer trying to assign labels from different project",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"labels":["tnb66212k421t7h"]}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 400,
			ExpectedContent: []string{
				`"data":{`,
				`"labels":{"0":{"code":"label_not_in_category_project"`,
			},
			ExpectedEvents: map[string]int{
				"*":                        0,
				"OnRecordUpdateRequest":    1,
				"OnModelUpdate":            1,
				"OnModelValidate":          1,
				"OnModelAfterUpdateError":  1,
				"OnRecordUpdate":           1,
				"OnRecordValidate":         1,
				"OnRecordAfterUpdateError": 1,
			},
		},

		// history rotation
		// -----------------------------------------------------------
		{
			Name:   "updating discussion that has 1 history left before rotation",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				total, err := app.CountRecords("discussionHistory", dbx.HashExp{
					"discussion": "kbsa9ch7hwyx0ck-4",
				})
				if err != nil {
					t.Fatal(err)
				}

				if total != 5 {
					t.Fatalf("Expected %d discussion history records, got %d", 5, total)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"title":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordUpdateRequest": 1,
				// discussion update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				// new discussionHistory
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
			Name:   "updating discussion that has already reached the max allowed history",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-3",
			Body:   strings.NewReader(`{"title":"updated"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				var oldestId string

				err := app.RecordQuery("discussionHistory").
					Select("id").
					Where(dbx.HashExp{"discussion": "kbsa9ch7hwyx0ck-3"}).
					OrderBy("created asc").
					Limit(1).
					Row(&oldestId)
				if err != nil || oldestId == "" {
					t.Fatalf("Expected non-empty history id (%v)", err)
				}

				app.Store().Set("testOldestId", oldestId)
			},
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				total, err := app.CountRecords("discussionHistory", dbx.HashExp{
					"discussion": "kbsa9ch7hwyx0ck-3",
				})
				if err != nil {
					t.Fatal(err)
				}

				if total != 5 {
					t.Fatalf("Expected %d discussion history records, got %d", 5, total)
				}

				_, err = app.FindRecordById("discussionHistory", app.Store().Get("testOldestId").(string))
				if err == nil || !errors.Is(err, sql.ErrNoRows) {
					t.Fatalf("Expected the oldest comment history to be deleted (%v)", err)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"title":"updated"`,
			},
			ExpectedEvents: map[string]int{
				"*":                     0,
				"OnRecordUpdateRequest": 1,
				// discussion update
				"OnModelUpdate":              1,
				"OnModelUpdateExecute":       1,
				"OnModelAfterUpdateSuccess":  1,
				"OnRecordUpdate":             1,
				"OnRecordUpdateExecute":      1,
				"OnRecordAfterUpdateSuccess": 1,
				// old discussionHistory
				"OnModelDelete":              1,
				"OnModelDeleteExecute":       1,
				"OnModelAfterDeleteSuccess":  1,
				"OnRecordDelete":             1,
				"OnRecordDeleteExecute":      1,
				"OnRecordAfterDeleteSuccess": 1,
				// new discussionHistory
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

		// notification thresholds
		// -----------------------------------------------------------
		{
			Name:   "regular update (before threshold)",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				discussion, err := app.FindRecordById("discussions", "98k12q3whuqz6bh-1")
				if err != nil {
					t.Fatal(err)
				}

				// mock the created field to be 3s before the threshold
				now := types.NowDateTime()
				discussion.SetRaw("created", now.Add(-1*30*time.Minute+3*time.Second))
				if err = app.UnsafeWithoutHooks().Save(discussion); err != nil {
					t.Fatal(err)
				}
			},
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				totalNotifications, err := app.CountRecords("discussionNotifications", dbx.HashExp{"discussion": "98k12q3whuqz6bh-1"})
				if err != nil {
					t.Fatal(err)
				}

				if totalNotifications != 1 {
					t.Fatalf("Expected %d notification(s), got %d", 1, totalNotifications)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"id":"98k12q3whuqz6bh-1"`},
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
				// discussionNotifications
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "regular update (after threshold)",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				discussion, err := app.FindRecordById("discussions", "98k12q3whuqz6bh-1")
				if err != nil {
					t.Fatal(err)
				}

				// mock the created field to be 3s after the threshold
				now := types.NowDateTime()
				discussion.SetRaw("created", now.Add(-1*30*time.Minute-3*time.Second))
				if err = app.UnsafeWithoutHooks().Save(discussion); err != nil {
					t.Fatal(err)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"id":"98k12q3whuqz6bh-1"`},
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
				"OnModelValidate":            1,
				"OnRecordValidate":           1,
			},
		},
		// --- category change
		{
			Name:   "changing category (before threshold)",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"category":"9hrw7x42jsijy82"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				discussion, err := app.FindRecordById("discussions", "98k12q3whuqz6bh-1")
				if err != nil {
					t.Fatal(err)
				}

				// mock the created field to be 10s before the threshold
				now := types.NowDateTime()
				discussion.SetRaw("created", now.Add(-1*21*24*time.Hour+10*time.Second))
				if err = app.UnsafeWithoutHooks().Save(discussion); err != nil {
					t.Fatal(err)
				}
			},
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				totalNotifications, err := app.CountRecords("discussionNotifications", dbx.HashExp{"discussion": "98k12q3whuqz6bh-1"})
				if err != nil {
					t.Fatal(err)
				}

				if totalNotifications != 1 {
					t.Fatalf("Expected %d notification(s), got %d", 1, totalNotifications)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"category":"9hrw7x42jsijy82"`},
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
				// discussionNotifications
				"OnModelCreate":              1,
				"OnModelCreateExecute":       1,
				"OnModelAfterCreateSuccess":  1,
				"OnRecordCreate":             1,
				"OnRecordCreateExecute":      1,
				"OnRecordAfterCreateSuccess": 1,
			},
		},
		{
			Name:   "changing category (after threshold)",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/98k12q3whuqz6bh-1",
			Body:   strings.NewReader(`{"category":"9hrw7x42jsijy82"}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				discussion, err := app.FindRecordById("discussions", "98k12q3whuqz6bh-1")
				if err != nil {
					t.Fatal(err)
				}

				// mock the created field to be 10s after the threshold
				now := types.NowDateTime()
				discussion.SetRaw("created", now.Add(-1*21*24*time.Hour-10*time.Second))
				if err = app.UnsafeWithoutHooks().Save(discussion); err != nil {
					t.Fatal(err)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"category":"9hrw7x42jsijy82"`},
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
				"OnModelValidate":            1,
				"OnRecordValidate":           1,
			},
		},
		// --- labels change
		{
			Name:   "remove label (before threshold)",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-3",
			Body:   strings.NewReader(`{"labels":[]}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				discussion, err := app.FindRecordById("discussions", "kbsa9ch7hwyx0ck-3")
				if err != nil {
					t.Fatal(err)
				}

				// mock the created field to be 10s before the threshold
				now := types.NowDateTime()
				discussion.SetRaw("created", now.Add(-1*21*24*time.Hour+10*time.Second))
				if err = app.UnsafeWithoutHooks().Save(discussion); err != nil {
					t.Fatal(err)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"labels":[]`},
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
				"OnModelValidate":            1,
				"OnRecordValidate":           1,
			},
		},
		{
			Name:   "add/replace label (before threshold)",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-3",
			Body:   strings.NewReader(`{"labels":["tnb66212k421t7h"]}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay: 150 * time.Millisecond, // wait for the notifications goroutine
			// regular1 subscribes to project_a via notificationSettings.projects
			// (see fixture data) but now also needs an actual role on it to
			// pass the new membership-based notification-recipient filter.
			TestAppFactory: setupTestAppWithRole("regular1@example.com", "kbsa9ch7hwyx0ck", hooks.RoleMember),
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				discussion, err := app.FindRecordById("discussions", "kbsa9ch7hwyx0ck-3")
				if err != nil {
					t.Fatal(err)
				}

				// mock the created field to be 10s before the threshold
				now := types.NowDateTime()
				discussion.SetRaw("created", now.Add(-1*21*24*time.Hour+10*time.Second))
				if err = app.UnsafeWithoutHooks().Save(discussion); err != nil {
					t.Fatal(err)
				}
			},
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				totalNotifications, err := app.CountRecords("discussionNotifications", dbx.HashExp{"discussion": "kbsa9ch7hwyx0ck-3"})
				if err != nil {
					t.Fatal(err)
				}

				if totalNotifications != 2 {
					t.Fatalf("Expected %d notification(s), got %d", 2, totalNotifications)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"labels":["tnb66212k421t7h"]`},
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
				"OnModelValidate":            3,
				"OnRecordValidate":           3,
				// discussionNotifications (maintainer2 + regular1)
				"OnModelCreate":              2,
				"OnModelCreateExecute":       2,
				"OnModelAfterCreateSuccess":  2,
				"OnRecordCreate":             2,
				"OnRecordCreateExecute":      2,
				"OnRecordAfterCreateSuccess": 2,
			},
		},
		{
			Name:   "add/replace label (after threshold)",
			Method: http.MethodPatch,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-3",
			Body:   strings.NewReader(`{"labels":["tnb66212k421t7h"]}`),
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			Delay:          150 * time.Millisecond, // wait for the notifications goroutine
			TestAppFactory: setupTestApp,
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				discussion, err := app.FindRecordById("discussions", "kbsa9ch7hwyx0ck-3")
				if err != nil {
					t.Fatal(err)
				}

				// mock the created field to be 10s after the threshold
				now := types.NowDateTime()
				discussion.SetRaw("created", now.Add(-1*21*24*time.Hour-10*time.Second))
				if err = app.UnsafeWithoutHooks().Save(discussion); err != nil {
					t.Fatal(err)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"labels":["tnb66212k421t7h"]`},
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
				"OnModelValidate":            1,
				"OnRecordValidate":           1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestDiscussionDelete(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "guest deleting public discussion",
			Method:          http.MethodDelete,
			URL:             "/api/collections/discussions/records/kbsa9ch7hwyx0ck-5",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "guest deleting private discussion",
			Method:          http.MethodDelete,
			URL:             "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "regular user deleting someone else private discussion",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user deleting their own private discussion",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user deleting public discussion",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-5",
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
			Name:   "maintainer deleting private discussion",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-4",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordDeleteRequest":      1,
				"OnModelDelete":              11, // cascade deleted 6 comments and 5 history
				"OnModelDeleteExecute":       11,
				"OnModelAfterDeleteSuccess":  11,
				"OnRecordDelete":             11,
				"OnRecordDeleteExecute":      11,
				"OnRecordAfterDeleteSuccess": 11,
			},
		},
		{
			Name:   "maintainer deleting public discussion",
			Method: http.MethodDelete,
			URL:    "/api/collections/discussions/records/kbsa9ch7hwyx0ck-5",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 204,
			ExpectedEvents: map[string]int{
				"*":                          0,
				"OnRecordDeleteRequest":      1,
				"OnModelDelete":              3, // cascade deleted comments
				"OnModelDeleteExecute":       3,
				"OnModelAfterDeleteSuccess":  3,
				"OnRecordDelete":             3,
				"OnRecordDeleteExecute":      3,
				"OnRecordAfterDeleteSuccess": 3,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
