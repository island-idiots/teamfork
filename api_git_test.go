package bugstage

import (
	"context"
	"crypto/ed25519"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"github.com/ganigeorgiev/go-git/v6"
	"github.com/ganigeorgiev/go-git/v6/config"
	"github.com/ganigeorgiev/go-git/v6/plumbing"
	"github.com/ganigeorgiev/go-git/v6/plumbing/client"
	githttp "github.com/ganigeorgiev/go-git/v6/plumbing/transport/http"
	gitssh "github.com/ganigeorgiev/go-git/v6/plumbing/transport/ssh"
	"github.com/spf13/cast"
	"golang.org/x/crypto/ssh"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
)

func TestGitRefsList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "missing repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/missing/refs",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "empty repository",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo3/refs",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{`[]`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "public repository",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/refs",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"name":"refs/heads/develop","hash":"101ba0da986bdaba0625216f5aaf65c8ab355566","isHead":false},{"name":"refs/heads/master","hash":"dd410f204c642fa4891484af0e7fb649e3dd8524","isHead":true},{"name":"refs/tags/v0.10.0","hash":"dd410f204c642fa4891484af0e7fb649e3dd8524","isHead":true},{"name":"refs/tags/v0.2.0","hash":"952642c2254544870865ca5374d2c39e7ba0a88e","isHead":false},{"name":"refs/tags/v0.1.0","hash":"6c37cc95d5f45c82ed476ea470c04d51c5242dd8","isHead":false},{"name":"refs/tags/v0.1.0-rc.1","hash":"dd410f204c642fa4891484af0e7fb649e3dd8524","isHead":true}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "private repository as guest",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/refs",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as regular user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/refs",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as maintainer",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/refs",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"name":"refs/heads/master","hash":"36390330ea83db4a22e3fc9eaf45fb49267c661e","isHead":true},{"name":"refs/tags/v1.0.0","hash":"930ed1d33647325bcb54e3b4da015b97983d0856","isHead":false}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestGitArchive(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "missing repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/missing/archive",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "empty repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo3/archive",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "head archive",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/archive",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "application/zip"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`sub/sub.txtUT`,
				`test2.txtUT`,
				`test3.txtUT`,
			},
			NotExpectedContent: []string{
				`test1.txtUT`,
				`test4.txtUT`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "branch archive",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/archive?rev=refs/heads/develop",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "application/zip"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`test2.txt`,
				`test3.txt`,
				`test4.txt`,
			},
			NotExpectedContent: []string{
				`sub/sub.txt`,
				`test.txt`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "tag archive",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/archive?rev=refs/tags/v0.1.0",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "application/zip"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`test.txt`,
				`test2.txt`,
			},
			NotExpectedContent: []string{
				`sub/sub.txt`,
				`test3.txt`,
				`test4.txt`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "commit archive",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/archive?rev=dd410f204c642fa4891484af0e7fb649e3dd8524",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`test2.txt`,
				`test3.txt`,
				`sub/sub.txt`,
			},
			NotExpectedContent: []string{
				`test.txt`,
				`test4.txt`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "private repository as guest",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/archive?rev=head",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "private repository as regular user",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/archive?rev=head&token=" + getFileToken(t, "users", "regular1@example.com"),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:           "private repository as maintainer",
			Method:         http.MethodGet,
			URL:            "/api/git/project_a/a-repo2/archive?rev=head&token=" + getFileToken(t, "users", "test@example.com"),
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "application/zip"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`test.txt`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestGitDirList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "missing repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/missing/tree/",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "empty repository",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo3/tree/",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{`{"path":"","isDir":true}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "public repository",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/tree/",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"path":"","isDir":true,"children":[{"path":"sub","isDir":true},{"path":"test2.txt","isDir":false},{"path":"test3.txt","isDir":false}]}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "public repository with missing subpath",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo1/tree/missing",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "public repository with existing subpath",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/tree/sub",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"path":"sub","isDir":true,"children":[{"path":"sub/sub.txt","isDir":false}]}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "private repository as guest",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/tree/",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as regular user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/tree/",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as maintainer user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/tree/",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"path":"","isDir":true,"children":[{"path":"test.txt","isDir":false}]}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "with unsupported rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/tree/?rev=HEAD~1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "with HEAD rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/tree/sub?rev=hEaD", // HEAD should be case-insensitive
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"path":"sub","isDir":true,"children":[{"path":"sub/sub.txt","isDir":false}]}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with branch rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/tree/?rev=refs/heads/develop",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"path":"","isDir":true,"children":[{"path":"test2.txt","isDir":false},{"path":"test3.txt","isDir":false},{"path":"test4.txt","isDir":false}]}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with tag rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/tree/?rev=refs/tags/v0.10.0",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"path":"","isDir":true,"children":[{"path":"sub","isDir":true},{"path":"test2.txt","isDir":false},{"path":"test3.txt","isDir":false}]}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with commit rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/tree/?rev=6c37cc95d5f45c82ed476ea470c04d51c5242dd8",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"path":"","isDir":true,"children":[{"path":"test.txt","isDir":false},{"path":"test2.txt","isDir":false}]}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestGitFileContent(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "no file",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo1/content/",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "empty repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo3/content/sub/sub.txt",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "missing file in non-empty repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo1/content/missing.txt",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "public file",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/content/sub/sub.txt",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"abc"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "file in private repository as guest",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/content/test.txt",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "file in private repository as regular user",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/content/test.txt?token=" + getFileToken(t, "users", "regular1@example.com"),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "file in private repository as maintainer",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/content/test.txt?token=" + getFileToken(t, "users", "test@example.com"),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"456"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "with unsupported rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/content/test4.txt?rev=HEAD~1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "with valid rev but missing file",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo1/content/test4.txt?rev=hEaD", // HEAD should be case-insensitive
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "with HEAD rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/content/sub/sub.txt?rev=hEaD", // HEAD should be case-insensitive
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"abc"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "with branch rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/content/test4.txt?rev=refs/heads/develop",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"123"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "with tag rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/content/sub/sub.txt?rev=refs/tags/v0.10.0",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"abc"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "with commit rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/content/test3.txt?rev=952642c2254544870865ca5374d2c39e7ba0a88e",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{"123"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "binary file",
			Method: http.MethodGet,
			URL:    "/api/git/project_b/b-repo1/content/placeholder.png",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "image/png"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{"PNG"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "non-binary file",
			Method: http.MethodGet,
			URL:    "/api/git/project_b/b-repo1/content/index.html",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "text/plain; charset=utf-8"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{"<!DOCTYPE html>"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "non-binary file with .svg extension",
			Method: http.MethodGet,
			URL:    "/api/git/project_b/b-repo1/content/placeholder.svg",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "image/svg+xml"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{"<svg xmlns"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "HEAD request (aka. no body)",
			Method: http.MethodHead,
			URL:    "/api/git/project_b/b-repo1/content/placeholder.svg",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "image/svg+xml"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

// -------------------------------------------------------------------

func TestGitCommitsList(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "missing repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/missing/commits",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "empty repository",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo3/commits",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200,
			ExpectedContent: []string{`[]`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "public repository",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"hash":"dd410f204c642fa4891484af0e7fb649e3dd8524","date":"2026-09-30 03:02:54.000Z","message":"added sub\n","author":"Gani Georgiev","isRoot":false},{"hash":"51478cfefb898c62fce2d4ab8e79a8c400c15eb9","date":"2026-09-29 16:10:01.000Z","message":"removed test.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"952642c2254544870865ca5374d2c39e7ba0a88e","date":"2026-09-29 16:09:12.000Z","message":"added test3.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"6c37cc95d5f45c82ed476ea470c04d51c5242dd8","date":"2026-09-29 16:08:28.000Z","message":"updated test2\n","author":"Gani Georgiev","isRoot":false},{"hash":"6a256b376a34805f1f8e0ffad574448a11eee2cb","date":"2026-09-29 16:07:53.000Z","message":"initial commit\n","author":"Gani Georgiev","isRoot":true}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "private repository as guest",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/commits",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as regular user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/commits",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as maintainer user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/commits",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"hash":"36390330ea83db4a22e3fc9eaf45fb49267c661e","date":"2026-10-19 09:51:40.000Z","message":"edited test.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"930ed1d33647325bcb54e3b4da015b97983d0856","date":"2026-09-29 17:01:15.000Z","message":"initial commit in private repo\n","author":"Gani Georgiev","isRoot":true}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "custom perPage",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits?perPage=1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"hash":"dd410f204c642fa4891484af0e7fb649e3dd8524","date":"2026-09-30 03:02:54.000Z","message":"added sub\n","author":"Gani Georgiev","isRoot":false}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with unsupported rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits?rev=HEAD~1",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "with HEAD rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits?rev=hEaD", // HEAD should be case-insensitive
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"hash":"dd410f204c642fa4891484af0e7fb649e3dd8524","date":"2026-09-30 03:02:54.000Z","message":"added sub\n","author":"Gani Georgiev","isRoot":false},{"hash":"51478cfefb898c62fce2d4ab8e79a8c400c15eb9","date":"2026-09-29 16:10:01.000Z","message":"removed test.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"952642c2254544870865ca5374d2c39e7ba0a88e","date":"2026-09-29 16:09:12.000Z","message":"added test3.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"6c37cc95d5f45c82ed476ea470c04d51c5242dd8","date":"2026-09-29 16:08:28.000Z","message":"updated test2\n","author":"Gani Georgiev","isRoot":false},{"hash":"6a256b376a34805f1f8e0ffad574448a11eee2cb","date":"2026-09-29 16:07:53.000Z","message":"initial commit\n","author":"Gani Georgiev","isRoot":true}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with branch rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits?rev=refs/heads/develop",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"hash":"101ba0da986bdaba0625216f5aaf65c8ab355566","date":"2026-09-29 16:11:03.000Z","message":"added test4.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"51478cfefb898c62fce2d4ab8e79a8c400c15eb9","date":"2026-09-29 16:10:01.000Z","message":"removed test.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"952642c2254544870865ca5374d2c39e7ba0a88e","date":"2026-09-29 16:09:12.000Z","message":"added test3.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"6c37cc95d5f45c82ed476ea470c04d51c5242dd8","date":"2026-09-29 16:08:28.000Z","message":"updated test2\n","author":"Gani Georgiev","isRoot":false},{"hash":"6a256b376a34805f1f8e0ffad574448a11eee2cb","date":"2026-09-29 16:07:53.000Z","message":"initial commit\n","author":"Gani Georgiev","isRoot":true}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with tag rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits?rev=refs/tags/v0.2.0",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"hash":"952642c2254544870865ca5374d2c39e7ba0a88e","date":"2026-09-29 16:09:12.000Z","message":"added test3.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"6c37cc95d5f45c82ed476ea470c04d51c5242dd8","date":"2026-09-29 16:08:28.000Z","message":"updated test2\n","author":"Gani Georgiev","isRoot":false},{"hash":"6a256b376a34805f1f8e0ffad574448a11eee2cb","date":"2026-09-29 16:07:53.000Z","message":"initial commit\n","author":"Gani Georgiev","isRoot":true}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with commit rev",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits?rev=952642c2254544870865ca5374d2c39e7ba0a88e",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"hash":"952642c2254544870865ca5374d2c39e7ba0a88e","date":"2026-09-29 16:09:12.000Z","message":"added test3.txt\n","author":"Gani Georgiev","isRoot":false},{"hash":"6c37cc95d5f45c82ed476ea470c04d51c5242dd8","date":"2026-09-29 16:08:28.000Z","message":"updated test2\n","author":"Gani Georgiev","isRoot":false},{"hash":"6a256b376a34805f1f8e0ffad574448a11eee2cb","date":"2026-09-29 16:07:53.000Z","message":"initial commit\n","author":"Gani Georgiev","isRoot":true}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with cursor - ancestor",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits?rev=952642c2254544870865ca5374d2c39e7ba0a88e&cursor=6c37cc95d5f45c82ed476ea470c04d51c5242dd8",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`[{"hash":"6a256b376a34805f1f8e0ffad574448a11eee2cb","date":"2026-09-29 16:07:53.000Z","message":"initial commit\n","author":"Gani Georgiev","isRoot":true}]`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "with cursor - descendant",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits?rev=952642c2254544870865ca5374d2c39e7ba0a88e&cursor=51478cfefb898c62fce2d4ab8e79a8c400c15eb9",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  500,
			ExpectedContent: []string{"Invalid cursor commit hash"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestGitCommitView(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "missing repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/missing/commits/6c37cc95d5f45c82ed476ea470c04d51c5242dd8",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "missing commit",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo1/commits/abcdef1235f45c82ed476ea470c04d51c5242dd8",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "public repository",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits/6c37cc95d5f45c82ed476ea470c04d51c5242dd8",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"hash":"6c37cc95d5f45c82ed476ea470c04d51c5242dd8","date":"2026-09-29 16:08:28.000Z","message":"updated test2\n","author":"Gani Georgiev","isRoot":false}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "private repository as guest",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/commits/930ed1d33647325bcb54e3b4da015b97983d0856",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as regular user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/commits/930ed1d33647325bcb54e3b4da015b97983d0856",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as maintainer user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/commits/930ed1d33647325bcb54e3b4da015b97983d0856",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`{"hash":"930ed1d33647325bcb54e3b4da015b97983d0856","date":"2026-09-29 17:01:15.000Z","message":"initial commit in private repo\n","author":"Gani Georgiev","isRoot":true}`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestGitCommitDiff(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "missing repository",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/missing/commits/6c37cc95d5f45c82ed476ea470c04d51c5242dd8/diff",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "missing commit",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo1/commits/abcdef1235f45c82ed476ea470c04d51c5242dd8/diff",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "public repository",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo1/commits/6c37cc95d5f45c82ed476ea470c04d51c5242dd8/diff",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`diff --git a/test2.txt b/test2.txt`,
				`@@ -1 +1 @@`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:            "private repository as guest",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/commits/36390330ea83db4a22e3fc9eaf45fb49267c661e/diff",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`resource wasn't found`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as regular user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/commits/36390330ea83db4a22e3fc9eaf45fb49267c661e/diff",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "regular1@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`resource wasn't found`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "private repository as regular user (file token)",
			Method:          http.MethodGet,
			URL:             "/api/git/project_a/a-repo2/commits/36390330ea83db4a22e3fc9eaf45fb49267c661e/diff?token=" + getFileToken(t, "users", "regular1@example.com"),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`resource wasn't found`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "private repository as maintainer user",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/commits/36390330ea83db4a22e3fc9eaf45fb49267c661e/diff",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`diff --git a/test.txt b/test.txt`,
				`-123`,
				`+456`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:           "private repository as maintainer user (file token)",
			Method:         http.MethodGet,
			URL:            "/api/git/project_a/a-repo2/commits/36390330ea83db4a22e3fc9eaf45fb49267c661e/diff?token=" + getFileToken(t, "users", "test@example.com"),
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`diff --git a/test.txt b/test.txt`,
				`-123`,
				`+456`,
			},
			ExpectedEvents: map[string]int{"*": 0},
		},
		{
			Name:   "root commit",
			Method: http.MethodGet,
			URL:    "/api/git/project_a/a-repo2/commits/930ed1d33647325bcb54e3b4da015b97983d0856/diff",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  404,
			ExpectedContent: []string{`Root commits don't have diff`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		// ---
		{
			Name:   "HEAD request (aka. no body)",
			Method: http.MethodHead,
			URL:    "/api/git/project_a/a-repo1/commits/6c37cc95d5f45c82ed476ea470c04d51c5242dd8/diff",
			Headers: map[string]string{
				"Authorization": getAuthToken(t, "users", "test@example.com"),
			},
			TestAppFactory: setupTestApp,
			AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
				expected := "text/x-diff"
				contentType := res.Header.Get("content-type")
				if contentType != expected {
					t.Fatalf("Expected Content-Type %q, got %q", expected, contentType)
				}
			},
			ExpectedStatus:  200,
			ExpectedContent: []string{},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

// -------------------------------------------------------------------

func TestGitDefaultRepoAndAutoHEAD(t *testing.T) {
	t.Parallel()

	app := setupTestApp(t)
	defer app.Cleanup()

	server, httpBaseURL, _ := initTestAppServer(t, app)
	defer server.Shutdown(context.Background())

	repositories, err := app.FindCachedCollectionByNameOrId("repositories")
	if err != nil {
		t.Fatal(err)
	}

	project, err := app.FindFirstRecordByData("projects", "name", "project_a")
	if err != nil {
		t.Fatal(err)
	}

	// create a test repo to validate that the default branch is main
	repo := core.NewRecord(repositories)
	repo.Set("project", project.Id)
	repo.Set("name", "abc")
	err = app.Save(repo)
	if err != nil {
		t.Fatal(err)
	}

	gitRepo, err := git.PlainOpen(filepath.Join(hooks.RepositoriesDir(app), repo.Id))
	if err != nil {
		t.Fatal(err)
	}
	defer gitRepo.Close()

	testBranch := "test_branch"

	// push a non-main branch
	branchRef := plumbing.NewHashReference(plumbing.NewBranchReferenceName(testBranch), plumbing.ZeroHash)
	if err = gitRepo.Storer.SetReference(branchRef); err != nil {
		t.Fatalf("Failed to push test branch: %v", err)
	}

	t.Run("default branch before refs list", func(t *testing.T) {
		_, err := gitRepo.Head()
		if err == nil {
			t.Fatal("Expected the empty repo HEAD call to fail")
		}

		ref, err := gitRepo.Reference(plumbing.HEAD, false)
		if err != nil {
			t.Fatalf("Failed to resolve HEAD reference: %v", err)
		}

		name := ref.Name().Short()
		if ref.Type() == plumbing.SymbolicReference {
			name = ref.Target().Short()
		}

		if name != "main" {
			t.Fatalf("Expected HEAD to point to main, got %q", name)
		}
	})

	t.Run("auto HEAD set", func(t *testing.T) {
		// send a dummy refs list request to trigger the HEAD auto assignment
		// (requires readRepositories now - see hooks/gitWebApis.go)
		req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/git/%s/%s/refs", httpBaseURL, project.GetString("name"), repo.GetString("name")), nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", getAuthToken(t, "users", "test@example.com"))

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("Expected the dummy refs request to succeed, got status %d", resp.StatusCode)
		}

		// ensure that the HEAD now points to the test branch
		headRef, err := gitRepo.Head()
		if err != nil {
			t.Fatalf("Expected valid HEAD, got %v", err)
		}

		name := headRef.Name().Short()
		if name != testBranch {
			t.Fatalf("Expected HEAD to point to %q, got %q", testBranch, name)
		}
	})
}

func TestGitCloneOverHTTP(t *testing.T) {
	t.Parallel()

	app := setupTestApp(t)
	defer app.Cleanup()

	server, httpBaseURL, _ := initTestAppServer(t, app)
	defer server.Shutdown(context.Background())

	readerToken := getAuthToken(t, "users", "test@example.com")

	scenarios := []struct {
		name      string
		url       string
		token     string
		expectErr bool
	}{
		{
			"missing repo",
			"/git/project_a/missing",
			"",
			true,
		},
		{
			// repositories.private is gone - anonymous clone requires
			// readRepositories now, which no guest holds (see
			// hooks/gitOverHTTP.go, requireReadRepositoriesMiddleware).
			"repo as guest",
			"/git/project_a/a-repo1",
			"",
			true,
		},
		{
			"repo as a reader",
			"/git/project_a/a-repo1",
			readerToken,
			false,
		},
		{
			"another repo as guest",
			"/git/project_a/a-repo2",
			"",
			true,
		},
		{
			"another repo as a reader",
			"/git/project_a/a-repo2",
			readerToken,
			false,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			tempDir, err := os.MkdirTemp("", "")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(tempDir)

			opts := &git.CloneOptions{
				URL: httpBaseURL + s.url,
			}
			if s.token != "" {
				opts.ClientOptions = []client.Option{
					client.WithHTTPAuth(&githttp.TokenAuth{Token: s.token}),
				}
			}

			_, err = git.PlainClone(tempDir, opts)

			hasErr := err != nil

			if hasErr != s.expectErr {
				t.Fatalf("Expected hasErr %v, got %v (%v)", s.expectErr, hasErr, err)
			}
		})
	}
}

func TestGitPushOverHTTP(t *testing.T) {
	t.Parallel()

	app := setupTestApp(t)
	defer app.Cleanup()

	server, httpBaseURL, _ := initTestAppServer(t, app)
	defer server.Shutdown(context.Background())

	// init a test public repository
	// ---
	publicRepositoryRecord, err := app.FindFirstRecordByData("repositories", "name", "a-repo1")
	if err != nil {
		t.Fatal(err)
	}

	publicRepository, err := git.PlainOpen(filepath.Join(hooks.RepositoriesDir(app), publicRepositoryRecord.Id))
	if err != nil {
		t.Fatal(err)
	}
	defer publicRepository.Close()

	_ = publicRepository.DeleteRemote("test_origin")
	_, err = publicRepository.CreateRemote(&config.RemoteConfig{
		Name: "test_origin",
		URLs: []string{httpBaseURL + "/git/project_a/a-repo1"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// init a test private repository
	// ---
	privateRepositoryRecord, err := app.FindFirstRecordByData("repositories", "name", "a-repo2")
	if err != nil {
		t.Fatal(err)
	}

	privateRepository, err := git.PlainOpen(filepath.Join(hooks.RepositoriesDir(app), privateRepositoryRecord.Id))
	if err != nil {
		t.Fatal(err)
	}
	defer privateRepository.Close()

	_ = privateRepository.DeleteRemote("test_origin")
	_, err = privateRepository.CreateRemote(&config.RemoteConfig{
		Name: "test_origin",
		URLs: []string{httpBaseURL + "/git/project_a/a-repo2"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// note: currently push is allowed only over SSH
	scenarios := []struct {
		name       string
		repository *git.Repository
		expectErr  bool
	}{
		{
			"public repo",
			publicRepository,
			true,
		},
		{
			"private repo",
			privateRepository,
			true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			err := s.repository.Push(&git.PushOptions{
				RemoteName: "test_origin",
			})

			hasErr := err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate)
			if hasErr != s.expectErr {
				t.Fatalf("Expected hasErr %v, got %v (%v)", s.expectErr, hasErr, err)
			}
		})
	}
}

func TestGitCloneOverSSH(t *testing.T) {
	t.Parallel()

	app := setupTestApp(t)
	defer app.Cleanup()

	server, _, sshBaseURL := initTestAppServer(t, app)
	defer server.Shutdown(context.Background())

	user, err := app.FindAuthRecordByEmail("users", "test@example.com")
	if err != nil {
		t.Fatal(err)
	}

	// create dummy ssh key pairs
	// ---
	validKey := createTestSSHKeys(t)
	invalidKey := createTestSSHKeys(t)

	// insert a valid test SSH key for one of the maintainers
	// ---
	sshKeysCollection, err := app.FindCachedCollectionByNameOrId("sshKeys")
	if err != nil {
		t.Fatal(err)
	}

	newKey := core.NewRecord(sshKeysCollection)
	newKey.Set("user", user.Id)
	newKey.Set("name", "new_test_key")
	newKey.Set("publicKey", ssh.MarshalAuthorizedKey(validKey.Signer.PublicKey()))
	if err = app.Save(newKey); err != nil {
		t.Fatal(err)
	}

	scenarios := []struct {
		name      string
		url       string
		key       *gitssh.PublicKeys
		expectErr bool
	}{
		{
			"missing repo with valid key",
			"/project_a/missing",
			validKey,
			true,
		},
		{
			"public repo with invalid key",
			"/project_a/a-repo1",
			invalidKey,
			true,
		},
		{
			"public repo with valid key",
			"/project_a/a-repo1",
			validKey,
			false,
		},
		{
			"private repo with invalid key",
			"/project_a/a-repo2",
			invalidKey,
			true,
		},
		{
			"private repo with valid key",
			"/project_a/a-repo2",
			validKey,
			false,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			tempDir, err := os.MkdirTemp("", "")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(tempDir)

			_, err = git.PlainClone(tempDir, &git.CloneOptions{
				URL: sshBaseURL + s.url,
				ClientOptions: []client.Option{
					client.WithSSHAuth(s.key),
				},
			})

			hasErr := err != nil

			if hasErr != s.expectErr {
				t.Fatalf("Expected hasErr %v, got %v (%v)", s.expectErr, hasErr, err)
			}
		})
	}
}

func TestGitPushOverSSH(t *testing.T) {
	t.Parallel()

	app := setupTestApp(t)
	defer app.Cleanup()

	server, _, sshBaseURL := initTestAppServer(t, app)
	defer server.Shutdown(context.Background())

	user, err := app.FindAuthRecordByEmail("users", "test@example.com")
	if err != nil {
		t.Fatal(err)
	}

	// create dummy ssh key pairs
	// ---
	validKey := createTestSSHKeys(t)
	invalidKey := createTestSSHKeys(t)

	// insert a valid test SSH key for one of the maintainers
	// ---
	sshKeysCollection, err := app.FindCachedCollectionByNameOrId("sshKeys")
	if err != nil {
		t.Fatal(err)
	}

	newKey := core.NewRecord(sshKeysCollection)
	newKey.Set("user", user.Id)
	newKey.Set("name", "new_test_key")
	newKey.Set("publicKey", ssh.MarshalAuthorizedKey(validKey.Signer.PublicKey()))
	if err = app.Save(newKey); err != nil {
		t.Fatal(err)
	}

	// init a test public repository
	// ---
	publicRepositoryRecord, err := app.FindFirstRecordByData("repositories", "name", "a-repo1")
	if err != nil {
		t.Fatal(err)
	}

	publicRepository, err := git.PlainOpen(filepath.Join(hooks.RepositoriesDir(app), publicRepositoryRecord.Id))
	if err != nil {
		t.Fatal(err)
	}
	defer publicRepository.Close()

	_ = publicRepository.DeleteRemote("test_origin")
	_, err = publicRepository.CreateRemote(&config.RemoteConfig{
		Name: "test_origin",
		URLs: []string{sshBaseURL + "/project_a/a-repo1"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// init a test private repository
	// ---
	privateRepositoryRecord, err := app.FindFirstRecordByData("repositories", "name", "a-repo2")
	if err != nil {
		t.Fatal(err)
	}

	privateRepository, err := git.PlainOpen(filepath.Join(hooks.RepositoriesDir(app), privateRepositoryRecord.Id))
	if err != nil {
		t.Fatal(err)
	}
	defer privateRepository.Close()

	_ = privateRepository.DeleteRemote("test_origin")
	_, err = privateRepository.CreateRemote(&config.RemoteConfig{
		Name: "test_origin",
		URLs: []string{sshBaseURL + "/project_a/a-repo2"},
	})
	if err != nil {
		t.Fatal(err)
	}

	scenarios := []struct {
		name       string
		repository *git.Repository
		key        *gitssh.PublicKeys
		expectErr  bool
	}{
		{
			"public repo with valid key",
			publicRepository,
			validKey,
			false,
		},
		{
			"public repo with invalid key",
			publicRepository,
			invalidKey,
			true,
		},
		{
			"private repo with valid key",
			privateRepository,
			validKey,
			false,
		},
		{
			"private repo with invalid key",
			privateRepository,
			invalidKey,
			true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			err := s.repository.Push(&git.PushOptions{
				RemoteName: "test_origin",
				ClientOptions: []client.Option{
					client.WithSSHAuth(s.key),
				},
			})

			hasErr := err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate)
			if hasErr != s.expectErr {
				t.Fatalf("Expected hasErr %v, got %v (%v)", s.expectErr, hasErr, err)
			}
		})
	}
}

func createTestSSHKeys(t *testing.T) *gitssh.PublicKeys {
	_, privKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	pemBlock, err := ssh.MarshalPrivateKey(privKey, "")
	if err != nil {
		t.Fatal(err)
	}
	privateKeyPEM := pem.EncodeToMemory(pemBlock)

	result, err := gitssh.NewPublicKeys("test", privateKeyPEM, "")
	if err != nil {
		t.Fatal(err)
	}
	result.HostKeyCallback = ssh.InsecureIgnoreHostKey()

	return result
}

// initializes a real/listening test HTTP and SSH server
func initTestAppServer(t *testing.T, app core.App) (*http.Server, string, string) {
	var httpListener net.Listener

	baseRouter, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}

	serveEvent := new(core.ServeEvent)
	serveEvent.App = app
	serveEvent.Router = baseRouter
	serveEvent.Server = &http.Server{
		Addr: "127.0.0.1:0", // assign random free http server port
	}
	serveEvent.Extra = map[string]any{
		hooks.ExtraSSHAddrKey: "127.0.0.1:0", // assign random free ssh server port
	}
	err = app.OnServe().Trigger(serveEvent, func(se *core.ServeEvent) error {
		se.Server.Handler, err = se.Router.BuildMux()
		if err != nil {
			return err
		}

		httpListener, err = net.Listen("tcp", se.Server.Addr)
		if err != nil {
			t.Fatal(err)
		}

		go func() {
			se.Server.Serve(httpListener)
			httpListener.Close()
		}()

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	httpBaseURL := "http://" + httpListener.Addr().String()
	sshBaseURL := "ssh://" + cast.ToString(app.Store().Get(hooks.StoreSSHListenerAddrKey))

	return serveEvent.Server, httpBaseURL, sshBaseURL
}
