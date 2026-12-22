package hooks

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/routine"
	"github.com/ganigeorgiev/go-git/v6/backend"
	"github.com/ganigeorgiev/go-git/v6/plumbing/transport"
	"github.com/spf13/cast"
	"golang.org/x/sync/semaphore"
)

// Note: largely copied and based on the default go-git HTTP implementation
// in https://github.com/go-git/go-git/blob/main/backend/http.go

// GitOverHTTP starts a Git HTTP server for read-only operations (e.g. git clone, git fetch, etc.).
func GitOverHTTP(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		// note: this timeout applies in addition to the se.Server configuration
		maxExecTimeSec := cast.ToInt64(os.Getenv("BUGSTAGE_SMART_HTTP_MAX_EXEC_TIME"))
		if maxExecTimeSec <= 0 {
			maxExecTimeSec = 150
		}

		maxWorkers := cast.ToInt64(os.Getenv("BUGSTAGE_SMART_HTTP_MAX_WORKERS"))
		if maxWorkers <= 0 {
			maxWorkers = max(1, int64(runtime.GOMAXPROCS(0)-1))
		}

		gsh := &gitSmartHTTP{
			maxExecTime: time.Duration(maxExecTimeSec) * time.Second,
			sem:         semaphore.NewWeighted(maxWorkers),
		}

		g := se.Router.Group("/git/{projectName}/{repoName}").
			Bind(requireMaintainerAuthForPrivateRepoMiddleware(false))

		g.GET("/info/refs", gsh.gitInfoRefs)
		g.POST("/git-upload-pack", gsh.gitServiceRPC(transport.UploadPackService))
		g.GET("/objects/", func(e *core.RequestEvent) error {
			return e.ForbiddenError("Dumb HTTP protocol is not supported", nil)
		})

		return se.Next()
	})
}

type gitSmartHTTP struct {
	sem         *semaphore.Weighted
	maxExecTime time.Duration
}

func (gsh *gitSmartHTTP) gitInfoRefs(e *core.RequestEvent) error {
	service := e.Request.URL.Query().Get("service")
	if service != transport.UploadPackService {
		// 403 per https://git-scm.com/docs/http-protocol#_smart_server_response
		return e.ForbiddenError("Missing or unsupported service param", nil)
	}

	requestCtx := e.Request.Context()

	if err := gsh.sem.Acquire(requestCtx, 1); err != nil {
		return e.InternalServerError("", fmt.Errorf("failed to acquire semaphore: %w", err))
	}
	defer gsh.sem.Release(1)

	// disable cache
	header := e.Response.Header()
	header.Set("Expires", "Fri, 01 Jan 1980 00:00:00 GMT")
	header.Set("Pragma", "no-cache")
	header.Set("Cache-Control", "no-cache, max-age=0, must-revalidate")

	gitBackend := backend.New(&repoLoader{e.App})

	e.Response.Header().Set("Content-Type", fmt.Sprintf("application/x-%s-advertisement", service))

	gitProtocol := e.Request.Header.Get("Git-Protocol")

	loadURL := &url.URL{
		Scheme: "file",
		Path:   e.Request.PathValue("projectName") + "/" + e.Request.PathValue("repoName"),
	}

	return runWithTimeout(
		gsh.maxExecTime,
		requestCtx,
		func(timeoutCtx context.Context) error {
			return gitBackend.Serve(timeoutCtx, nil, &writeCloser{e.Response}, &backend.Request{
				URL:           loadURL,
				Service:       service,
				GitProtocol:   gitProtocol,
				AdvertiseRefs: true,
				StatelessRPC:  true,
			})
		},
	)
}

func (gsh *gitSmartHTTP) gitServiceRPC(service string) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		gitProtocol := e.Request.Header.Get("Git-Protocol")
		contentType := strings.ToLower(strings.TrimSpace(e.Request.Header.Get("Content-Type")))

		expectedContentType := strings.ToLower(fmt.Sprintf("application/x-%s-request", service))
		if contentType != expectedContentType {
			return e.BadRequestError("Missing or unsupported service.", nil)
		}

		header := e.Response.Header()
		header.Set("Content-Type", fmt.Sprintf("application/x-%s-result", service))
		header.Set("Connection", "Keep-Alive")
		header.Set("Transfer-Encoding", "chunked")
		header.Set("X-Content-Type-Options", "nosniff")

		var reader io.ReadCloser

		switch e.Request.Header.Get("Content-Encoding") {
		case "gzip":
			var err error
			reader, err = gzip.NewReader(e.Request.Body)
			if err != nil {
				return e.InternalServerError("Failed creating gzip reader", err)
			}
			defer reader.Close()
		default:
			reader = e.Request.Body
		}

		requestCtx := e.Request.Context()

		if err := gsh.sem.Acquire(requestCtx, 1); err != nil {
			return e.InternalServerError("", fmt.Errorf("failed to acquire semaphore: %w", err))
		}
		defer gsh.sem.Release(1)

		gitBackend := backend.New(&repoLoader{e.App})

		loadURL := &url.URL{
			Scheme: "file",
			Path:   e.Request.PathValue("projectName") + "/" + e.Request.PathValue("repoName"),
		}

		return runWithTimeout(
			gsh.maxExecTime,
			requestCtx,
			func(timeoutCtx context.Context) error {
				return gitBackend.Serve(timeoutCtx, reader, &writeCloser{e.Response}, &backend.Request{
					URL:          loadURL,
					Service:      service,
					GitProtocol:  gitProtocol,
					StatelessRPC: true,
				})
			},
		)
	}
}

// -------------------------------------------------------------------

func runWithTimeout(
	timeout time.Duration,
	baseCtx context.Context,
	runFunc func(timeoutCtx context.Context) error,
) error {
	ctx, cancel := context.WithTimeout(baseCtx, timeout)
	defer cancel()

	done := make(chan error, 1)

	routine.FireAndForget(func() {
		done <- runFunc(ctx)
	})

	var finalErr error
	select {
	case <-ctx.Done():
		finalErr = ctx.Err()
	case err := <-done:
		finalErr = err
	}

	return finalErr
}

type writeCloser struct {
	http.ResponseWriter
}

func (rwc *writeCloser) Close() error {
	rw := rwc.ResponseWriter
	for {
		switch v := rw.(type) {
		case io.Closer:
			return v.Close()
		case router.RWUnwrapper:
			rw = v.Unwrap()
		default:
			return nil
		}
	}
}
