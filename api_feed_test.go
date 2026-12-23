package bugstage

import (
	"net/http"
	"testing"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestFeedReleases(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "missing project",
			Method:          http.MethodGet,
			URL:             "/meta/missing/a-repo1/releases.atom",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "missing repository",
			Method:          http.MethodGet,
			URL:             "/meta/project_a/missing/releases.atom",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			// the feed is gated by readRepositories now (see
			// hooks/atomFeed.go, requireReadRepositoriesMiddleware) - no more
			// anonymous access to a "public" repository's releases.
			Name:            "guest",
			Method:          http.MethodGet,
			URL:             "/meta/project_a/a-repo1/releases.atom",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (no role on this project)",
			Method: http.MethodGet,
			URL:    "/meta/project_a/a-repo1/releases.atom",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user granted only readRepositories",
			Method: http.MethodGet,
			URL:    "/meta/project_a/a-repo1/releases.atom",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			BeforeTestFunc: func(t testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				grantCustomRole(t, app, "regular2@example.com", "kbsa9ch7hwyx0ck", hooks.PermReadRepositories)
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<feed xmlns="http://www.w3.org/2005/Atom">`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg</id>`,
				`<title>project_a/a-repo1 releases</title>`,
				`<entry>`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg_release_rfz3mf3c92ki20w</id>`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg_release_k33at7gdych2478</id>`,
				`<category term="default"></category>`,
				`<category term="experimental"></category>`,
				`0.2.0 `,
				`1.2.0 `,
				`abcd`,
				`style=&#34;white-space:pre-wrap;overflow-wrap:break-word&#34`,
				// ensures that HTML in the markdown content is encoded
				`&amp;lt;strong&amp;gt;1.2.0 bold&amp;lt;/strong&amp;gt;`,
			},
			NotExpectedContent: []string{
				"1.2.0-rc.3", // draft
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "maintainer",
			Method: http.MethodGet,
			URL:    "/meta/project_a/a-repo1/releases.atom",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<feed xmlns="http://www.w3.org/2005/Atom">`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg</id>`,
				`<title>project_a/a-repo1 releases</title>`,
				`<entry>`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg_release_rfz3mf3c92ki20w</id>`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg_release_k33at7gdych2478</id>`,
				`<category term="default"></category>`,
				`<category term="experimental"></category>`,
				`0.2.0 `,
				`1.2.0 `,
				`abcd`,
			},
			NotExpectedContent: []string{
				"1.2.0-rc.3", // draft
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		// ---
		{
			Name:            "guest (private repository)",
			Method:          http.MethodGet,
			URL:             "/meta/project_a/a-repo2/releases.atom",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "regular user (private repository)",
			Method: http.MethodGet,
			URL:    "/meta/project_a/a-repo2/releases.atom",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular2@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "maintainer (private repository)",
			Method: http.MethodGet,
			URL:    "/meta/project_a/a-repo2/releases.atom",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<feed xmlns="http://www.w3.org/2005/Atom">`,
				`<entry>`,
				`<title>project_a/a-repo2 releases</title>`,
				`<id>tag:localhost,2026:repository_1ptsfv1ovsn3fmi</id>`,
				`<id>tag:localhost,2026:repository_1ptsfv1ovsn3fmi_release_054qjsuwul1h576</id>`,
				`<category term="default"></category>`,
				`2.0.0 `,
				`abcd`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "project with no releases",
			Method: http.MethodGet,
			URL:    "/meta/project_a/a-repo3/releases.atom",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<feed xmlns="http://www.w3.org/2005/Atom">`,
				`<id>tag:localhost,2026:repository_iwto8nvm7b1anjy</id>`,
				`<title>project_a/a-repo3 releases</title>`,
			},
			NotExpectedContent: []string{
				// no releases
				`<entry>`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "filter by missing channel",
			Method:          http.MethodGet,
			URL:             "/meta/project_a/a-repo1/releases.atom?channel=missing",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "filter by existing channel",
			Method: http.MethodGet,
			URL:    "/meta/project_a/a-repo1/releases.atom?channel=experimental",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<feed xmlns="http://www.w3.org/2005/Atom">`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg</id>`,
				`<title>project_a/a-repo1 releases (experimental)</title>`,
				`<entry>`,
				`<category term="experimental"></category>`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg_release_k33at7gdych2478</id>`,
				`0.2.0 `,
				`abcd`,
			},
			NotExpectedContent: []string{
				`<category term="default"></category>`,
				`<id>tag:localhost,2026:repository_dl5gidqxfdkqyhg_release_rfz3mf3c92ki20w</id>`,
				`1.2.0 `,
				"1.2.0-rc.3", // draft
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			// ensures that the repository check is part of the chanel filter
			Name:   "filter by existing channel (shared/system name)",
			Method: http.MethodGet,
			URL:    "/meta/project_a/a-repo2/releases.atom?channel=default",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`<feed xmlns="http://www.w3.org/2005/Atom">`,
				`<entry>`,
				`<title>project_a/a-repo2 releases (default)</title>`,
				`<id>tag:localhost,2026:repository_1ptsfv1ovsn3fmi</id>`,
				`<id>tag:localhost,2026:repository_1ptsfv1ovsn3fmi_release_054qjsuwul1h576</id>`,
				`<category term="default"></category>`,
				`2.0.0 `,
				`abcd`,
			},
			NotExpectedContent: []string{
				`<category term="experimental_private"></category>`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
