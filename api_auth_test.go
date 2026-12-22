package bugstage

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func setupTestApp(t testing.TB) *tests.TestApp {
	testApp, err := tests.NewTestApp("./test_pb_data")
	if err != nil {
		t.Fatal(err)
	}

	// iterate over all test repos and restore their .git_test to .git
	// (it was renamed because .git doesn't seem possible to be committed as plain dir in the main repo)
	reposToRename, err := filepath.Glob(filepath.Join(hooks.RepositoriesDir(testApp), "*", ".git_test"))
	if err != nil {
		t.Fatal(err)
	}
	for _, oldPath := range reposToRename {
		newPath := filepath.Join(filepath.Dir(oldPath), ".git")
		if err := os.Rename(oldPath, newPath); err != nil {
			t.Fatalf("failed to restore test .git folder %q: %v", oldPath, err)
		}
	}

	bindAppHooks(testApp)

	return testApp
}

func getAuthToken(t testing.TB, collection, email string) string {
	app := setupTestApp(t)
	defer app.Cleanup()

	record, err := app.FindAuthRecordByEmail(collection, email)
	if err != nil {
		t.Fatalf("Failed to find auth record with email %q: %v", email, err)
	}

	token, err := record.NewAuthToken()
	if err != nil {
		t.Fatalf("Failed to generate auth token for auth record with email %q: %v", email, err)
	}

	return token
}

func getFileToken(t testing.TB, collection, email string) string {
	app := setupTestApp(t)
	defer app.Cleanup()

	record, err := app.FindAuthRecordByEmail(collection, email)
	if err != nil {
		t.Fatalf("Failed to find auth record with email %q: %v", email, err)
	}

	token, err := record.NewFileToken()
	if err != nil {
		t.Fatalf("Failed to generate file token for auth record with email %q: %v", email, err)
	}

	return token
}

// -------------------------------------------------------------------

func TestUserAuth(t *testing.T) {
	t.Parallel()

	scenarios := []tests.ApiScenario{
		{
			Name:            "unverified user",
			Method:          http.MethodPost,
			URL:             "/api/collections/users/auth-with-password",
			Body:            strings.NewReader(`{"identity":"regular3@example.com", "password":"1234567890"}`),
			TestAppFactory:  setupTestApp,
			ExpectedStatus:  403,
			ExpectedContent: []string{`"data":{}`},
			ExpectedEvents: map[string]int{
				"*":                               0,
				"OnRecordAuthWithPasswordRequest": 1,
			},
		},
		{
			Name:           "verified user",
			Method:         http.MethodPost,
			URL:            "/api/collections/users/auth-with-password",
			Body:           strings.NewReader(`{"identity":"regular2@example.com", "password":"1234567890"}`),
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"token":"`,
				`"username":"regular2"`,
			},
			ExpectedEvents: map[string]int{
				"*":                               0,
				"OnRecordAuthWithPasswordRequest": 1,
				"OnRecordAuthRequest":             1,
				"OnRecordEnrich":                  1,
			},
		},
		{
			Name:           "banned user are allowed to authenticate",
			Method:         http.MethodPost,
			URL:            "/api/collections/users/auth-with-password",
			Body:           strings.NewReader(`{"identity":"regular4@example.com", "password":"1234567890"}`),
			TestAppFactory: setupTestApp,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"token":"`,
				`"username":"regular4"`,
			},
			ExpectedEvents: map[string]int{
				"*":                               0,
				"OnRecordAuthWithPasswordRequest": 1,
				"OnRecordAuthRequest":             1,
				"OnRecordEnrich":                  1,
			},
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
