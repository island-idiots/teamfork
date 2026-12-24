package hooks

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha1"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/routine"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/store"
	"github.com/fatih/color"
	"github.com/ganigeorgiev/go-git/v6/backend"
	"github.com/ganigeorgiev/go-git/v6/plumbing/hash"
	"github.com/ganigeorgiev/go-git/v6/plumbing/transport"
	"github.com/ganigeorgiev/go-git/v6/storage"
	"github.com/go-git/go-billy/v6/osfs"
	"github.com/spf13/cast"
	"golang.org/x/crypto/ssh"
)

const (
	ExtraSSHAddrKey         = "sshAddr"
	StoreSSHListenerAddrKey = "@sshListenerAddr"

	privateKeyFilename = ".ssh_private_key"
	extraKeyIdAttr     = "__sshKeyId__"
)

func init() {
	// use the default Go sha1 as it is more performant
	// (git repos are trusted source since push requires writeRepositories permission, so collisions are unlikely)
	hash.RegisterHash(crypto.SHA1, sha1.New)
}

// GitOverSSH starts a Git SSH server for read/write, gated per-repository by
// the readRepositories/writeRepositories project permissions.
func GitOverSSH(app core.App) {
	// exclude private key from the backups
	app.OnBackupCreate().BindFunc(func(e *core.BackupEvent) error {
		e.Exclude = append(e.Exclude, privateKeyFilename)
		return e.Next()
	})

	// ssh server starter
	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Priority: 999,
		Func: func(e *core.ServeEvent) error {
			// not a real http server has been configured (e.g. simple ApiScenario tests)
			if e.Server == nil {
				e.App.Logger().Warn("ServeEvent.Server must be configured in order to start the Git SSH server")
				return e.Next()
			}

			sshAddr := cast.ToString(e.Extra[ExtraSSHAddrKey])
			if sshAddr == "" {
				// load default based on the http server addr
				// (e.g. "127.0.0.1:8022" or "0.0.0.0:8022")
				sshAddr, _, _ = strings.CutLast(e.Server.Addr, ":")
				sshAddr += ":8022"
			}

			sshListenerAddr, err := startSSHServer(e.App, sshAddr)
			if err != nil {
				return fmt.Errorf("failed to start SSH server: %w", err)
			}

			// this is mostly for the tests since the SSH port is random
			e.App.Store().Set(StoreSSHListenerAddrKey, sshListenerAddr)

			oldStartBannerFunc := e.StartBannerFunc
			e.StartBannerFunc = func(baseURL string) {
				if oldStartBannerFunc == nil {
					return // the start banner was explicitly disabled
				}

				oldStartBannerFunc(baseURL)

				// when possible, reuse the baseURL domain for consistency with the http server prints
				sshURL := "ssh://" + replaceDomainInSSHAddr(baseURL, sshListenerAddr)

				color.New().Printf("> Git SSH:   %s\n", color.CyanString(sshURL))
			}

			return e.Next()
		},
	})
}

// note: in case of an error returns sshListenerAddr unmodified
func replaceDomainInSSHAddr(baseURL string, sshListenerAddr string) string {
	baseParsed, err := url.Parse(baseURL)
	if err != nil {
		return sshListenerAddr
	}

	sshHost, sshPort, err := net.SplitHostPort(sshListenerAddr)
	if err != nil {
		return sshListenerAddr
	}

	sshIP := net.ParseIP(sshHost)
	if !sshIP.IsLoopback() && !sshIP.IsUnspecified() {
		return sshListenerAddr
	}

	baseHost, _, _ := strings.CutLast(baseParsed.Host, ":")
	if net.ParseIP(baseHost) != nil {
		// valid ip, not a domain
		return sshListenerAddr
	}

	return baseHost + ":" + sshPort
}

func getOrCreateHostKey(app core.App) (ssh.Signer, error) {
	app.OnRecordEnrich().BindFunc(func(e *core.RecordEnrichEvent) error {
		if e.RequestInfo.HasSuperuserAuth() {
			return e.Next() // skip for superuser requests to avoid dashboard UI conflicts
		}

		return e.Next()
	})

	keyPath := filepath.Join(app.DataDir(), privateKeyFilename)

	content, err := os.ReadFile(keyPath)

	// missing -> create a new Ed25519 host key
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("failed to read ssh host key file: %w", err)
		}

		_, privateKey, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("failed to generate Ed25519 key pair: %w", err)
		}

		// serialize as PEM block
		pemBlock, err := ssh.MarshalPrivateKey(privateKey, "")
		if err != nil {
			return nil, fmt.Errorf("failed to serialize newly created private key: %w", err)
		}

		content = pem.EncodeToMemory(pemBlock)

		err = os.WriteFile(keyPath, content, 0600)
		if err != nil {
			return nil, fmt.Errorf("failed to create ssh host key file: %w", err)
		}
	}

	return ssh.ParsePrivateKey(content)
}

func startSSHServer(app core.App, addr string) (string, error) {
	hostKey, err := getOrCreateHostKey(app)
	if err != nil {
		return "", err
	}

	if addr == "" {
		addr = "127.0.0.1:0"
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}

	// stop the loop on app termination
	app.OnTerminate().Bind(&hook.Handler[*core.TerminateEvent]{
		Id:       "__sshServerTerminate__",
		Priority: 999,
		Func: func(e *core.TerminateEvent) error {
			if listener != nil {
				listener.Close()
			}

			return e.Next()
		},
	})

	routine.FireAndForget(func() {
		defer func() {
			if listener != nil {
				listener.Close()
			}
		}()

		ctx, cancelFunc := context.WithCancel(context.Background())
		defer cancelFunc()

		connConfig := &ssh.ServerConfig{
			// filter valid public key(s)
			PublicKeyCallback: func(conn ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
				recordKey, err := app.FindFirstRecordByData("sshKeys", "fingerprint", ssh.FingerprintSHA256(key))
				if err != nil {
					return nil, fmt.Errorf("invalid or unknown fingerprint of public key %q", string(ssh.MarshalAuthorizedKey(key)))
				}

				// NB! additional verification is done in initSSHConnection after the handshake
				return &ssh.Permissions{
					// note: ExtraData also seems to work but using Extensions because
					// that is what the PublicKeyCallback docs and examples suggests
					Extensions: map[string]string{
						extraKeyIdAttr: recordKey.Id,
					},
				}, nil
			},
		}
		connConfig.AddHostKey(hostKey)

		for {
			conn, err := listener.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}

				app.Logger().Error("SSH listener.Accept failure", "error", err)
				continue
			}

			// prevent stalling for too long in case the preauth steps fail
			conn.SetDeadline(time.Now().Add(15 * time.Second))

			routine.FireAndForget(func() {
				err := initSSHConnection(ctx, app, conn, connConfig)
				if err != nil && !errors.Is(err, net.ErrClosed) {
					app.Logger().Error("SSH connection failure", "error", err, "remoteAddr", conn.RemoteAddr())
				}
			})
		}
	})

	return listener.Addr().String(), nil
}

func initSSHConnection(ctx context.Context, app core.App, conn net.Conn, config *ssh.ServerConfig) error {
	app.Logger().Debug("Initializing SSH handshake...", "remoteAddr", conn.RemoteAddr())

	// ssh handshake
	sshConn, chans, reqs, err := ssh.NewServerConn(conn, config)
	if err != nil {
		// conn is auto closed on failure
		return fmt.Errorf("ssh handshake failed: %w", err)
	}
	defer sshConn.Close()

	// reset deadline (auth succeeded)
	conn.SetDeadline(time.Time{})

	// after the handshake the used public key is expected to be cryptographically
	// verified so we check again if the passed id exists in the database
	key, err := app.FindRecordById("sshKeys", sshConn.Permissions.Extensions[extraKeyIdAttr])
	if err != nil {
		return fmt.Errorf("invalid or unknown public key: %w", err)
	}

	// extra check to ensure the key is still assigned to an existing user
	// (per-repo read/write permission is checked per git command in
	// serveGitCommand, since the target repository isn't known yet here)
	user, err := app.FindRecordById("users", key.GetString("user"))
	if err != nil {
		return fmt.Errorf("the used key is not assigned to an existing user: %w", err)
	}

	// discarded all global incoming requests to avoid hanging
	routine.FireAndForget(func() {
		ssh.DiscardRequests(reqs)
	})

	// process incoming session channels
	for {
		select {
		case <-ctx.Done():
			return nil
		case newChannel, ok := <-chans:
			if !ok {
				return nil
			}

			if newChannel.ChannelType() != "session" {
				_ = newChannel.Reject(ssh.UnknownChannelType, "unknown channel type")
				continue
			}

			channel, requests, err := newChannel.Accept()
			if err != nil {
				app.Logger().Warn("Couldn't accept SSH session channel", "error", err)
				continue
			}

			routine.FireAndForget(func() {
				defer channel.Close()

				for req := range requests {
					switch req.Type {
					case "exec":
						var payload struct {
							Command string
						}
						if err := ssh.Unmarshal(req.Payload, &payload); err != nil {
							app.Logger().Error("Failed to unmarshal SSH payload", "error", err)
							req.Reply(false, nil)
							return
						}

						req.Reply(true, nil)

						var exitPayload struct {
							Status uint32
						}

						err := serveGitCommand(ctx, app, channel, payload.Command, user.Id)
						if err != nil && !errors.Is(err, io.EOF) {
							app.Logger().Warn("git operation failed", "error", err, "command", payload.Command)
							exitPayload.Status = 1
						} else {
							exitPayload.Status = 0
						}

						channel.SendRequest("exit-status", false, ssh.Marshal(exitPayload))
						return
					default:
						req.Reply(false, nil)
					}
				}
			})
		}
	}
}

func serveGitCommand(ctx context.Context, app core.App, ch ssh.Channel, cmdString string, userId string) error {
	parts := strings.Fields(cmdString)
	if len(parts) < 2 {
		return errors.New("invalid git command")
	}

	gitCmd := parts[0]

	// clean quotes from the repository path
	repoPath := strings.Trim(parts[1], "'\"")

	repo, err := findRepositoryByPath(app, repoPath)
	if err != nil {
		return fmt.Errorf("unable to find repository %q: %w", repoPath, err)
	}

	if gitCmd == transport.ReceivePackService {
		// imported GitHub mirrors are permanent, read-only copies - a local push
		// would silently get overwritten by the next content-sync fetch, so
		// reject it outright instead of accepting and losing it later
		if repo.GetBool("readOnlyMirror") {
			return fmt.Errorf("repository %q is a read-only GitHub mirror and cannot accept pushes", repoPath)
		}

		hasWrite, err := userHasProjectPermission(app, userId, repo.GetString("project"), PermWriteRepositories)
		if err != nil {
			return fmt.Errorf("failed to check write permission for repository %q: %w", repoPath, err)
		}
		if !hasWrite {
			return fmt.Errorf("missing writeRepositories permission for repository %q", repoPath)
		}
	} else {
		hasRead, err := userHasProjectPermission(app, userId, repo.GetString("project"), PermReadRepositories)
		if err != nil {
			return fmt.Errorf("failed to check read permission for repository %q: %w", repoPath, err)
		}
		if !hasRead {
			return fmt.Errorf("missing readRepositories permission for repository %q", repoPath)
		}
	}

	u := &url.URL{
		Scheme: "file",
		Path:   path.Clean(repoPath),
	}

	gitbackend := backend.New(&repoLoader{app})

	serveErr := gitbackend.Serve(
		ctx,
		&readWriteNopCloser{ch},
		&readWriteNopCloser{ch},
		&backend.Request{
			GitProtocol: "version=2",
			Service:     gitCmd, // e.g. transport.UploadPackService,
			URL:         u,
		},
	)

	// a successful push to a two-way repo is mirrored on to GitHub - run
	// out-of-band so a slow/large outbound push doesn't hold the SSH
	// client's push response open (see
	// docs/features/github-two-way-mirroring.md §7.2)
	if serveErr == nil && gitCmd == transport.ReceivePackService && repo.GetString("mirrorDirection") == "twoWay" {
		repoId := repo.Id

		routine.FireAndForget(func() {
			fresh, err := app.FindRecordById("repositories", repoId)
			if err != nil {
				app.Logger().Error("Failed to reload repository for outbound GitHub push", "repository", repoId, "error", err)
				return
			}

			if err := pushAllBranchesToGithub(app, fresh); err != nil {
				app.Logger().Warn("Outbound GitHub push reported errors", "repository", repoId, "error", err)
			}
		})
	}

	return serveErr
}

func RepositoriesDir(app core.App) string {
	return filepath.Join(app.DataDir(), "repositories")
}

var fsLoaders = store.New[string, *transport.FilesystemLoader](nil)

type repoLoader struct {
	app core.App
}

func (l *repoLoader) Load(u *url.URL) (storage.Storer, error) {
	repo, err := findRepositoryByPath(l.app, u.Path)
	if err != nil {
		return nil, fmt.Errorf("unable to find repository %q: %w", u.Path, err)
	}

	baseDir := RepositoriesDir(l.app)

	fsLoader := fsLoaders.GetOrSet(baseDir, func() *transport.FilesystemLoader {
		// reuse the go-git default fs loader because it comes with lru objects cache
		return transport.NewFilesystemLoader(osfs.New(baseDir), false)
	})

	return fsLoader.Load(&url.URL{Scheme: "file", Path: repo.Id})
}

// findRepositoryByPath resolves a "{projectName}/{repoName}[.git]" path (as
// used by both the git transports and the git command line) to its
// repositories record.
func findRepositoryByPath(app core.App, rawPath string) (*core.Record, error) {
	parts := strings.Split(strings.Trim(rawPath, "/"), "/")
	if len(parts) < 2 {
		return nil, errors.New("invalid repo path format")
	}

	projectName := parts[0]
	repoName := strings.TrimSuffix(parts[1], ".git")

	return app.FindFirstRecordByFilter("repositories", "project.name={:project} && name={:name}", dbx.Params{
		"project": projectName,
		"name":    repoName,
	})
}

type readWriteNopCloser struct {
	source io.ReadWriteCloser
}

func (s *readWriteNopCloser) Read(p []byte) (n int, err error) {
	return s.source.Read(p)
}

func (s *readWriteNopCloser) Write(p []byte) (n int, err error) {
	return s.source.Write(p)
}

func (s *readWriteNopCloser) Close() error {
	return nil
}
