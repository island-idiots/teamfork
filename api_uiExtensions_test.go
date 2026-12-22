package bugstage

import (
	"net/http"
	"testing"
	"testing/fstest"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestUIExtensions_Mainjs(t *testing.T) {
	t.Parallel()

	successAfterTestFunc := func(t testing.TB, app *tests.TestApp, res *http.Response) {
		expected := "text/javascript"
		if ct := res.Header.Get("content-type"); ct != expected {
			t.Fatalf("Expected response Content-Type %q, got %q", expected, ct)
		}
	}

	scenarios := []tests.ApiScenario{
		{
			Name:            "no extensions",
			Method:          http.MethodGet,
			URL:             "/@extensions/extensions.js",
			TestAppFactory:  setupTestApp,
			AfterTestFunc:   successAfterTestFunc,
			ExpectedStatus:  200,
			ExpectedContent: []string{},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:   "with extensions",
			Method: http.MethodGet,
			URL:    "/@extensions/extensions.js",
			TestAppFactory: func(t testing.TB) *tests.TestApp {
				app := setupTestApp(t)

				app.OnServe().BindFunc(func(e *core.ServeEvent) error {
					if e.Extra == nil {
						e.Extra = map[string]any{}
					}
					e.Extra[hooks.ExtraUIExtensionsKey] = createTestExtensions()

					return e.Next()
				})

				return app
			},
			AfterTestFunc:   successAfterTestFunc,
			ExpectedStatus:  200,
			ExpectedContent: []string{"await (async function(){ext1_main})();await (async function(){ext3_main})();"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func TestUIExtensions_Files(t *testing.T) {
	t.Parallel()

	testAppFactory := func(t testing.TB) *tests.TestApp {
		app := setupTestApp(t)

		app.OnServe().BindFunc(func(e *core.ServeEvent) error {
			if e.Extra == nil {
				e.Extra = map[string]any{}
			}
			e.Extra[hooks.ExtraUIExtensionsKey] = createTestExtensions()

			return e.Next()
		})

		return app
	}

	scenarios := []tests.ApiScenario{
		{
			Name:            "no extensions",
			Method:          http.MethodGet,
			URL:             "/@extensions/ext1/test.txt",
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  200, // index fallback
			ExpectedContent: []string{`<head>`, "/shablon.iife.js"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "with missing extension file",
			Method:          http.MethodGet,
			URL:             "/@extensions/ext1/missing",
			TestAppFactory:  testAppFactory,
			ExpectedStatus:  404,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "with existing extension file (ext1)",
			Method:          http.MethodGet,
			URL:             "/@extensions/ext1/test.txt",
			TestAppFactory:  testAppFactory,
			ExpectedStatus:  200,
			ExpectedContent: []string{"ext1_txt"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
		{
			Name:            "with existing extension file (extension name escape)",
			Method:          http.MethodGet,
			URL:             "/@extensions/ext3%20with%20spaces/test.txt",
			TestAppFactory:  testAppFactory,
			ExpectedStatus:  200,
			ExpectedContent: []string{"ext3_txt"},
			ExpectedEvents:  map[string]int{"*": 0},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

func createTestExtensions() []core.UIExtension {
	return []core.UIExtension{
		{
			Name: "ext1",
			FS: fstest.MapFS{
				"main.js": &fstest.MapFile{
					Data: []byte("ext1_main"),
				},
				"test.txt": &fstest.MapFile{
					Data: []byte("ext1_txt"),
				},
			},
		},
		{
			Name: "ext2",
			FS: fstest.MapFS{
				"test.txt": &fstest.MapFile{
					Data: []byte("ext2_txt"),
				},
			},
		},
		{
			Name: "ext3 with spaces",
			FS: fstest.MapFS{
				"main.js": &fstest.MapFile{
					Data: []byte("ext3_main"),
				},
				"test.txt": &fstest.MapFile{
					Data: []byte("ext3_txt"),
				},
			},
		},
	}
}
