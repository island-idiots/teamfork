package bugstage

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ganigeorgiev.com/bugstage/bugstage/hooks"
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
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

// grantRole assigns a seeded role (see hooks/projectRoles.go's Role*
// constants, e.g. hooks.RoleMember/RoleMaintainer/RoleProjectManager) to
// userEmail on projectId. Pass projectId = "" for a global/instance-wide
// grant (only meaningful for the Admin role).
func grantRole(t testing.TB, app *tests.TestApp, userEmail, projectId, roleName string) {
	t.Helper()

	user, err := app.FindAuthRecordByEmail("users", userEmail)
	if err != nil {
		t.Fatalf("Failed to find user %q: %v", userEmail, err)
	}

	role, err := app.FindFirstRecordByFilter("roles", "name={:name}", dbx.Params{"name": roleName})
	if err != nil {
		t.Fatalf("Failed to find role %q: %v", roleName, err)
	}

	collection, err := app.FindCachedCollectionByNameOrId("projectRoles")
	if err != nil {
		t.Fatalf("Failed to find projectRoles collection: %v", err)
	}

	pr := core.NewRecord(collection)
	pr.Set("project", projectId)
	pr.Set("user", user.Id)
	pr.Set("role", role.Id)

	if err := app.Save(pr); err != nil {
		t.Fatalf("Failed to grant role %q to %q on project %q: %v", roleName, userEmail, projectId, err)
	}
}

// setupTestAppWithRole returns a TestAppFactory that boots the usual test
// app and additionally grants userEmail roleName on projectId before
// returning it - a shorthand for restoring plain project membership (or any
// other seeded role) for scenarios that need it, without a per-scenario
// BeforeTestFunc.
func setupTestAppWithRole(userEmail, projectId, roleName string) func(t testing.TB) *tests.TestApp {
	return func(t testing.TB) *tests.TestApp {
		app := setupTestApp(t)
		grantRole(t, app, userEmail, projectId, roleName)
		return app
	}
}

// grantCustomRole creates a one-off role granting exactly perms (names from
// hooks.Perm* constants) and assigns it to userEmail on projectId, for tests
// that need a permission combination none of the seeded roles isolate (e.g.
// readRepositories without writeRepositories).
func grantCustomRole(t testing.TB, app *tests.TestApp, userEmail, projectId string, perms ...string) {
	t.Helper()

	user, err := app.FindAuthRecordByEmail("users", userEmail)
	if err != nil {
		t.Fatalf("Failed to find user %q: %v", userEmail, err)
	}

	rolesCollection, err := app.FindCachedCollectionByNameOrId("roles")
	if err != nil {
		t.Fatalf("Failed to find roles collection: %v", err)
	}

	role := core.NewRecord(rolesCollection)
	role.Set("name", "custom-"+user.Id+"-"+projectId+"-"+strings.Join(perms, "-"))
	for _, p := range perms {
		role.Set(p, true)
	}
	if err := app.Save(role); err != nil {
		t.Fatalf("Failed to create custom role for %q: %v", userEmail, err)
	}

	projectRolesCollection, err := app.FindCachedCollectionByNameOrId("projectRoles")
	if err != nil {
		t.Fatalf("Failed to find projectRoles collection: %v", err)
	}

	pr := core.NewRecord(projectRolesCollection)
	pr.Set("project", projectId)
	pr.Set("user", user.Id)
	pr.Set("role", role.Id)

	if err := app.Save(pr); err != nil {
		t.Fatalf("Failed to grant custom role to %q on project %q: %v", userEmail, projectId, err)
	}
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
