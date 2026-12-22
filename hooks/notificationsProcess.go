package hooks

import (
	"embed"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/mailer"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/routine"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/template"
	"golang.org/x/sync/errgroup"
)

// NotificationsProcess registers the batched email notifications cron job.
func NotificationsProcess(app core.App) {
	app.Cron().Add("batchNotifications", "*/10 * * * *", func() {
		ProcessAndSendBatchNotifications(app, 5000)
	})
}

// ProcessAndSendBatchNotifications marks the unprocessed notifications
// as processed and attempts to send emails to the email subscribed users.
//
// Usually this is called automatically by the batchNotifications cron job.
//
// @todo tests
func ProcessAndSendBatchNotifications(app core.App, maxUsers int64) error {
	users, err := findUsersWithEmailNotifications(app, maxUsers)
	if err != nil {
		return err
	}

	if len(users) == 0 {
		return nil // no notifications
	}

	toSend := make([]*BatchNotifier, 0, len(users))

	for _, user := range users {
		batch, err := newBatchNotifier(app, user, 30)
		if err != nil {
			app.Logger().Error("Failed to init batch notifier", "user", batch.User.Id, "error", err)
			continue
		}

		// mark eagerly as processed to minimize overlap with another cron job run
		err = batch.MarkNotificationsAsProcessed()
		if err != nil {
			app.Logger().Error("Failed to process all notifications", "user", batch.User.Id, "error", err)
			continue
		}

		toSend = append(toSend, batch)
	}

	// send emails out of band as that could be very slow
	// (the limit is arbitrary chosen and it is here to prevent trigerring the mail server rate limits)
	g := new(errgroup.Group)
	g.SetLimit(50)

	for _, batch := range toSend {
		g.Go(routine.SafeWrap(func() error {
			err := batch.Send(app)
			if err != nil {
				app.Logger().Error("Failed to send batch email notifications", "user", batch.User.Id, "error", err)
			}
			return nil
		}))
	}

	return g.Wait()
}

func findUsersWithEmailNotifications(app core.App, limit int64) ([]*core.Record, error) {
	records := []*core.Record{}

	err := app.RecordQuery("users").
		Distinct(true).
		InnerJoin(
			"notificationSettings as ns",
			dbx.NewExp("ns.user = users.id AND ns.emailNotifications = true"),
		).
		LeftJoin(
			"releaseNotifications as rn",
			dbx.NewExp("rn.user = users.id AND rn.processed = false AND rn.read = false"),
		).
		LeftJoin(
			"discussionNotifications as dn",
			dbx.NewExp("dn.user = users.id AND dn.processed = false AND dn.read = false"),
		).
		LeftJoin(
			"commentNotifications as cn",
			dbx.NewExp("cn.user = users.id AND cn.processed = false AND cn.read = false"),
		).
		LeftJoin(
			"githubSyncNotifications as gsn",
			dbx.NewExp("gsn.user = users.id AND gsn.processed = false AND gsn.read = false"),
		).
		AndWhere(dbx.NewExp("users.verified=true AND users.email != '' AND (rn.id IS NOT NULL OR dn.id IS NOT NULL OR cn.id IS NOT NULL OR gsn.id IS NOT NULL)")).
		Limit(limit).
		All(&records)

	if err != nil {
		return nil, err
	}

	return records, nil
}

func fetchNotifications(app core.App, user *core.Record, notificationsCollection string, expand []string) ([]*core.Record, error) {
	records, err := app.FindRecordsByFilter(
		notificationsCollection,
		"user={:user} && read={:read} && processed={:processed}",
		"created",
		0,
		0,
		dbx.Params{
			"user":      user.Id,
			"read":      false,
			"processed": false,
		},
	)
	if err != nil {
		return nil, err
	}

	if len(expand) > 0 {
		expandErrs := app.ExpandRecords(records, expand, nil)
		if len(expandErrs) > 0 {
			return nil, fmt.Errorf("failed to expand relations for %q: %v", notificationsCollection, expandErrs)
		}
	}

	return records, nil
}

// note: returns only the successfully processed records + a combined error of the failures
func processNotifications(app core.App, notificationRecords []*core.Record) ([]*core.Record, error) {
	processed := make([]*core.Record, 0, len(notificationRecords))
	var processErrs []error

	for _, r := range notificationRecords {
		r.IgnoreUnchangedFields(true)
		r.Set("processed", true)
		err := app.Save(r)
		r.IgnoreUnchangedFields(false)
		if err != nil {
			processErrs = append(processErrs, fmt.Errorf("failed to mark %q as processed: %w", r.Id, err))
		} else {
			processed = append(processed, r)
		}
	}

	return processed, errors.Join(processErrs...)
}

// Batch notifier
// -------------------------------------------------------------------

//go:embed all:templates
var templatesEmbed embed.FS
var templatesFS = apis.MustSubFS(templatesEmbed, "templates")

var templates = template.NewRegistry()

func init() {
	templates.AddFuncs(map[string]any{
		"sub": func(a, b int) int {
			return a - b
		},
		"add": func(a, b int) int {
			return a + b
		},
		"trimLeft":  strings.TrimLeft,
		"trimRight": strings.TrimRight,
		"partialId": func(fullId string) string {
			parts := strings.Split(fullId, "-")
			return parts[len(parts)-1]
		},
	})
}

var notificationCollections = map[string][]string{
	// collection name -> expands
	"releaseNotifications":    {"release.channel.repository.project"},
	"discussionNotifications": {"discussion.author", "discussion.category.project"},
	"commentNotifications":    {"comment.author", "comment.discussion.category.project"},
	"githubSyncNotifications": {"repository.project"},
}

func newBatchNotifier(app core.App, user *core.Record, maxShow int) (*BatchNotifier, error) {
	m := &BatchNotifier{
		App:     app,
		User:    user,
		MaxShow: maxShow,
	}

	err := m.loadNotifications()
	if err != nil {
		return nil, err
	}

	return m, err
}

type BatchNotifier struct {
	App           core.App
	User          *core.Record
	MaxShow       int
	Notifications map[string][]*core.Record
}

func (bn *BatchNotifier) loadNotifications() error {
	var mu sync.Mutex
	bn.Notifications = make(map[string][]*core.Record, len(notificationCollections))

	g := new(errgroup.Group)

	for collection, expand := range notificationCollections {
		g.Go(routine.SafeWrap(func() error {
			notifications, err := fetchNotifications(bn.App, bn.User, collection, expand)
			if err != nil {
				return err
			}

			mu.Lock()
			bn.Notifications[collection] = notifications
			mu.Unlock()

			return nil
		}))
	}

	return g.Wait()
}

// Total returns the total number of notifications in all groups.
func (bn *BatchNotifier) Total() int {
	total := 0

	for _, records := range bn.Notifications {
		total += len(records)
	}

	return total
}

// MarkNotificationsAsProcessed marks all loaded batch notifications as processed in the db.
//
// Note that this method doesn't send an email. For that use [BatchNotifier.Send].
func (bn *BatchNotifier) MarkNotificationsAsProcessed() error {
	var errs []error

	for collection, records := range bn.Notifications {
		var err error
		bn.Notifications[collection], err = processNotifications(bn.App, records)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// Send sends a batch notification email to the notifier user.
func (bn *BatchNotifier) Send(app core.App) error {
	total := bn.Total()
	if total == 0 {
		return nil // nothing to send
	}

	html, err := templates.LoadFS(
		templatesFS,
		"layout.html",
		"notifications.html",
	).Render(bn)
	if err != nil {
		return fmt.Errorf("failed to render notifications template: %w", err)
	}

	// note: prepend the day to allow mail clients to group and organize
	// multiple notifications from the same day in 1 thread
	subject := fmt.Sprintf("[%s] %s notifications", time.Now().UTC().Format("2006-01-02"), app.Settings().Meta.AppName)

	message := &mailer.Message{
		From: mail.Address{
			Address: app.Settings().Meta.SenderAddress,
			Name:    app.Settings().Meta.SenderName,
		},
		To:      []mail.Address{{Address: bn.User.Email(), Name: bn.User.GetString("name")}},
		Subject: subject,
		HTML:    html,
	}

	return app.NewMailClient().Send(message)
}
