package hooks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const githubAPIBaseURL = "https://api.github.com"

// githubUploadsBaseURL is GitHub's separate host for uploading release
// assets - every other API call in this file goes through
// githubAPIBaseURL, but asset uploads specifically are only served from
// here (see uploadGithubReleaseAsset).
const githubUploadsBaseURL = "https://uploads.github.com"

// maxGithubReleaseAssetSize mirrors the existing 500MB/file cap already
// enforced on the releases.files field (see
// migrations/1792683482_collections_snapshot.go) - an oversized GitHub
// asset simply fails to download rather than being read into memory
// without bound.
const maxGithubReleaseAssetSize = 500_000_000

// githubAppID, githubAppPrivateKey and githubInstallationID read the
// instance-wide GitHub App + org installation config from the environment.
// Nothing about this connection is persisted to the database - see
// docs/features/github-org-repo-mirroring.md §6.1.
func githubAppID() string {
	return os.Getenv("TEAMFORK_GITHUB_APP_ID")
}

func githubAppPrivateKey() string {
	return os.Getenv("TEAMFORK_GITHUB_APP_PRIVATE_KEY")
}

func githubInstallationID() string {
	return os.Getenv("TEAMFORK_GITHUB_INSTALLATION_ID")
}

// githubAppConfigured reports whether the instance has GitHub App
// credentials set up at all.
func githubAppConfigured() bool {
	return githubAppID() != "" && githubAppPrivateKey() != ""
}

// githubMirroringConfigured reports whether the instance is fully set up to
// mirror from an org - App credentials plus the installation id. Callers
// (mainly the cron jobs and the API routes) should no-op/error quietly when
// this is false.
func githubMirroringConfigured() bool {
	return githubAppConfigured() && githubInstallationID() != ""
}

var githubHTTPClient = &http.Client{Timeout: 30 * time.Second}

// githubAssetHTTPClient is used only for release-asset upload/download,
// which can be far slower than every other call in this file (up to
// maxGithubReleaseAssetSize) - a much longer timeout than
// githubHTTPClient's, relying on the caller's context for the real
// deadline (see hooks/githubReleaseSync.go).
var githubAssetHTTPClient = &http.Client{Timeout: 10 * time.Minute}

// newGithubAppJWT signs a short-lived JWT identifying the GitHub App, used
// to authenticate the handful of /app* endpoints and to mint installation
// access tokens. Per GitHub's docs the JWT must be valid for at most 10
// minutes; we use 9 to leave room for clock drift.
func newGithubAppJWT() (string, error) {
	appID := githubAppID()
	if appID == "" {
		return "", fmt.Errorf("TEAMFORK_GITHUB_APP_ID is not configured")
	}

	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(githubAppPrivateKey()))
	if err != nil {
		return "", fmt.Errorf("failed to parse TEAMFORK_GITHUB_APP_PRIVATE_KEY: %w", err)
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": appID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	return token.SignedString(key)
}

// githubRequest performs an authenticated request against the GitHub REST
// API and decodes a JSON response into out (when non-nil).
func githubRequest(ctx context.Context, method, path, bearerToken string, out any) error {
	return githubRequestWithBody(ctx, method, path, bearerToken, nil, out)
}

// githubRequestWithBody is githubRequest plus a JSON-encoded request body,
// for the handful of calls (currently only repo creation - see
// createGithubRepository) that need to send one.
func githubRequestWithBody(ctx context.Context, method, path, bearerToken string, body, out any) error {
	var bodyReader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, githubAPIBaseURL+path, bodyReader)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+bearerToken)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := githubHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("github api %s %s returned %d: %s", method, path, resp.StatusCode, string(respBody))
	}

	if out == nil || len(respBody) == 0 {
		return nil
	}

	return json.Unmarshal(respBody, out)
}

// githubAppInfo mirrors the subset of GET /app we care about - used only
// to validate that the configured App ID/private key pair is usable.
type githubAppInfo struct {
	Id   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func getGithubApp(ctx context.Context) (*githubAppInfo, error) {
	appJWT, err := newGithubAppJWT()
	if err != nil {
		return nil, err
	}

	info := &githubAppInfo{}
	if err := githubRequest(ctx, http.MethodGet, "/app", appJWT, info); err != nil {
		return nil, err
	}

	return info, nil
}

// githubInstallationInfo mirrors the subset of GET /app/installations/{id}
// we care about.
type githubInstallationInfo struct {
	Id      int64 `json:"id"`
	Account struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"account"`
	Suspended bool `json:"suspended_at,omitempty"`
}

func getGithubInstallation(ctx context.Context, installationId string) (*githubInstallationInfo, error) {
	appJWT, err := newGithubAppJWT()
	if err != nil {
		return nil, err
	}

	info := &githubInstallationInfo{}
	if err := githubRequest(ctx, http.MethodGet, "/app/installations/"+installationId, appJWT, info); err != nil {
		return nil, err
	}

	return info, nil
}

// mintGithubInstallationToken exchanges the App's JWT for a short-lived
// (~1hr) installation access token. Never persisted - see
// docs/features/github-org-repo-mirroring.md §6.2.
func mintGithubInstallationToken(ctx context.Context, installationId string) (string, time.Time, error) {
	appJWT, err := newGithubAppJWT()
	if err != nil {
		return "", time.Time{}, err
	}

	var resp struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}

	path := "/app/installations/" + installationId + "/access_tokens"
	if err := githubRequest(ctx, http.MethodPost, path, appJWT, &resp); err != nil {
		return "", time.Time{}, err
	}

	return resp.Token, resp.ExpiresAt, nil
}

// githubRepoInfo mirrors the subset of a repository object returned by
// GET /installation/repositories that the repo picker/import flow needs.
type githubRepoInfo struct {
	Id            int64  `json:"id"`
	FullName      string `json:"full_name"`
	DefaultBranch string `json:"default_branch"`
	Private       bool   `json:"private"`
	CloneURL      string `json:"clone_url"`
}

// listGithubInstallationRepositories lists every repo the installation has
// been granted access to, paginating through GitHub's 100-per-page default.
func listGithubInstallationRepositories(ctx context.Context, installationToken string) ([]githubRepoInfo, error) {
	var all []githubRepoInfo

	for page := 1; ; page++ {
		var resp struct {
			Repositories []githubRepoInfo `json:"repositories"`
		}

		path := "/installation/repositories?per_page=100&page=" + strconv.Itoa(page)
		if err := githubRequest(ctx, http.MethodGet, path, installationToken, &resp); err != nil {
			return nil, err
		}

		all = append(all, resp.Repositories...)

		if len(resp.Repositories) < 100 {
			break
		}
	}

	return all, nil
}

// githubCloneURL builds an authenticated HTTPS clone URL for a repo using
// an installation token, following GitHub's recommended
// "x-access-token:{token}@github.com/..." form.
func githubCloneURL(installationToken, fullName string) string {
	return fmt.Sprintf("https://x-access-token:%s@github.com/%s.git", installationToken, fullName)
}

// createGithubRepository creates a brand-new, empty repository under org,
// for the "export a TeamFork-native repo to GitHub" flow (see
// docs/features/github-two-way-mirroring.md §7.6). Unlike every other call
// in this file, this requires the App to hold the organization-level
// Administration: Read & write permission - the repo-scoped Contents
// permission used for import/sync doesn't cover repo creation, since there
// is no existing repo to scope it to until after this call succeeds (see
// the spec's §6.3).
func createGithubRepository(ctx context.Context, installationToken, org, name string, private bool) (*githubRepoInfo, error) {
	body := struct {
		Name    string `json:"name"`
		Private bool   `json:"private"`
	}{Name: name, Private: private}

	info := &githubRepoInfo{}
	if err := githubRequestWithBody(ctx, http.MethodPost, "/orgs/"+org+"/repos", installationToken, body, info); err != nil {
		return nil, err
	}

	return info, nil
}

// Releases
// -------------------------------------------------------------------
// See docs/features/github-release-sync.md. All covered by the same
// repo-scoped Contents: Read & write permission already required for
// two-way sync and export - GitHub has no separate "releases" App
// permission (spec §10).

// githubReleaseAssetInfo mirrors the subset of a release asset object we
// care about. Url is the api.github.com asset endpoint used for an
// authenticated download (not the public browser_download_url, which
// only works unauthenticated for public repos).
type githubReleaseAssetInfo struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
	Url  string `json:"url"`
	Size int64  `json:"size"`
}

// githubReleaseInfo mirrors the subset of a release object returned by
// GitHub's Releases API that this codebase needs.
type githubReleaseInfo struct {
	Id         int64                    `json:"id"`
	TagName    string                   `json:"tag_name"`
	Name       string                   `json:"name"`
	Body       string                   `json:"body"`
	Draft      bool                     `json:"draft"`
	Prerelease bool                     `json:"prerelease"`
	Assets     []githubReleaseAssetInfo `json:"assets"`
}

// listGithubReleases lists every release of fullName ("{owner}/{repo}"),
// paginating through GitHub's 100-per-page default. Includes drafts -
// callers are responsible for filtering those out (spec §7.3 step 2).
func listGithubReleases(ctx context.Context, token, fullName string) ([]githubReleaseInfo, error) {
	var all []githubReleaseInfo

	for page := 1; ; page++ {
		var batch []githubReleaseInfo

		path := "/repos/" + fullName + "/releases?per_page=100&page=" + strconv.Itoa(page)
		if err := githubRequest(ctx, http.MethodGet, path, token, &batch); err != nil {
			return nil, err
		}

		all = append(all, batch...)

		if len(batch) < 100 {
			break
		}
	}

	return all, nil
}

// getGithubRelease fetches a single release by id - used to re-check
// GitHub's current state right before an outbound update, to detect a
// conflict (spec §7.4 step 3).
func getGithubRelease(ctx context.Context, token, fullName string, releaseId int64) (*githubReleaseInfo, error) {
	info := &githubReleaseInfo{}
	path := "/repos/" + fullName + "/releases/" + strconv.FormatInt(releaseId, 10)
	if err := githubRequest(ctx, http.MethodGet, path, token, info); err != nil {
		return nil, err
	}

	return info, nil
}

// createGithubRelease creates a new GitHub release for an existing tag
// (the tag must already exist on GitHub - see the tag-sync prerequisite,
// spec §7.2).
func createGithubRelease(ctx context.Context, token, fullName, tagName, name, body string, prerelease bool) (*githubReleaseInfo, error) {
	reqBody := struct {
		TagName    string `json:"tag_name"`
		Name       string `json:"name"`
		Body       string `json:"body"`
		Prerelease bool   `json:"prerelease"`
	}{TagName: tagName, Name: name, Body: body, Prerelease: prerelease}

	info := &githubReleaseInfo{}
	path := "/repos/" + fullName + "/releases"
	if err := githubRequestWithBody(ctx, http.MethodPost, path, token, reqBody, info); err != nil {
		return nil, err
	}

	return info, nil
}

// updateGithubRelease updates an existing GitHub release's metadata.
// Deliberately doesn't touch tag_name - a release's tag never changes
// after creation in this feature (spec has no "re-tag" flow).
func updateGithubRelease(ctx context.Context, token, fullName string, releaseId int64, name, body string, prerelease bool) (*githubReleaseInfo, error) {
	reqBody := struct {
		Name       string `json:"name"`
		Body       string `json:"body"`
		Prerelease bool   `json:"prerelease"`
	}{Name: name, Body: body, Prerelease: prerelease}

	info := &githubReleaseInfo{}
	path := "/repos/" + fullName + "/releases/" + strconv.FormatInt(releaseId, 10)
	if err := githubRequestWithBody(ctx, http.MethodPatch, path, token, reqBody, info); err != nil {
		return nil, err
	}

	return info, nil
}

// uploadGithubReleaseAsset uploads a single release asset. Unlike every
// other call in this file, this goes to githubUploadsBaseURL, not
// githubAPIBaseURL - GitHub serves asset uploads from a dedicated host.
func uploadGithubReleaseAsset(ctx context.Context, token, fullName string, releaseId int64, filename, contentType string, data []byte) error {
	uploadURL := githubUploadsBaseURL + "/repos/" + fullName + "/releases/" +
		strconv.FormatInt(releaseId, 10) + "/assets?name=" + url.QueryEscape(filename)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, bytes.NewReader(data))
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Content-Type", contentType)

	resp, err := githubAssetHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return fmt.Errorf("github asset upload for %q returned %d: %s", filename, resp.StatusCode, string(respBody))
	}

	return nil
}

// downloadGithubReleaseAsset downloads a single release asset's bytes via
// its authenticated api.github.com asset endpoint (githubReleaseAssetInfo.Url)
// rather than the public browser_download_url, which doesn't work
// unauthenticated for a private repo.
func downloadGithubReleaseAsset(ctx context.Context, token, assetURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/octet-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := githubAssetHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return nil, fmt.Errorf("github asset download returned %d: %s", resp.StatusCode, string(respBody))
	}

	return io.ReadAll(io.LimitReader(resp.Body, maxGithubReleaseAssetSize))
}
