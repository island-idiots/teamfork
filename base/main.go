package main

import (
	"log"
	"os"
	"path/filepath"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/jsvm"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/migratecmd"
	// "ganigeorgiev.com/pocketbase/pocketbase/plugins/update" - see the
	// disabled self-update registration below
	"ganigeorgiev.com/pocketbase/pocketbase/tools/osutils"

	"github.com/TrenholmeC/teamfork"
	"github.com/TrenholmeC/teamfork/hooks"
)

func main() {
	app := teamfork.New()

	// ---------------------------------------------------------------
	// Optional flags:
	// ---------------------------------------------------------------

	var hooksDir string
	app.RootCmd.PersistentFlags().StringVar(
		&hooksDir,
		"hooksDir",
		"",
		"the directory with the JS app hooks",
	)

	var hooksWatch bool
	app.RootCmd.PersistentFlags().BoolVar(
		&hooksWatch,
		"hooksWatch",
		true,
		"auto restart the app on pb_hooks file change",
	)

	var hooksPool int
	app.RootCmd.PersistentFlags().IntVar(
		&hooksPool,
		"hooksPool",
		5,
		"the total prewarm goja.Runtime instances for the JS app hooks execution",
	)

	var migrationsDir string
	if osutils.IsProbablyGoRun() {
		migrationsDir = filepath.Join(app.DataDir(), "../../migrations")
	}
	app.RootCmd.PersistentFlags().StringVar(
		&migrationsDir,
		"migrationsDir",
		migrationsDir,
		"the directory with the user defined migrations (default to pb_data/../pb_migrations)",
	)

	var sshAddr string
	app.RootCmd.PersistentFlags().StringVar(
		&sshAddr,
		"ssh",
		"",
		"TCP address to listen for the Git SSH server\n(default to the same as http/https address but with port 8022)",
	)

	err := app.RootCmd.ParseFlags(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	// ---------------------------------------------------------------
	// Plugins and hooks:
	// ---------------------------------------------------------------

	// load jsvm (hooks and migrations)
	jsvm.MustRegister(app, jsvm.Config{
		MigrationsDir: migrationsDir,
		HooksDir:      hooksDir,
		HooksWatch:    hooksWatch,
		HooksPoolSize: hooksPool,
	})

	// migrate command
	// (use Go templates with "go run", otherwise JS)
	migrateConfig := migratecmd.Config{Dir: migrationsDir}
	if !osutils.IsProbablyGoRun() {
		migrateConfig.TemplateLang = migratecmd.TemplateLangJS
	}
	migratecmd.MustRegister(app, app.RootCmd, migrateConfig)

	// self-update command disabled as part of the BugStage -> TeamFork
	// rebrand: it pointed at ganigeorgiev.com's own BugStage-hosted
	// releases for the upstream "bugstage" project specifically (the
	// update plugin expects a BugStage/PocketBase-shaped releases API, not
	// GitHub's release format, so this can't just be repointed at
	// github.com/TrenholmeC/teamfork without a release host of our own).
	// Re-enable once TeamFork has an equivalent release host to point at.
	//
	// update.MustRegister(app, app.RootCmd, update.Config{
	// 	BaseURL:    "https://ganigeorgiev.com",
	// 	Project:    "bugstage",
	// 	Repository: "bugstage",
	// 	Channel:    "default",
	// })

	// bind the custom ssh addr
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		if e.Extra == nil {
			e.Extra = map[string]any{}
		}
		e.Extra[hooks.ExtraSSHAddrKey] = sshAddr

		return e.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
