package hooks

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/list"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/routine"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

const NoNotificationsKey = "@noNotifications"

const maxMentions = 10

// NotificationsCreate registers the hooks that creates the app notifications
// for new releases, discussions and comments.
//
// Optionally, you can set record.Set(hooks.NoNotificationsKey, true)
// if you don't want to create notifications when programmatically
// creating records.
func NotificationsCreate(app core.App) {
	app.OnRecordAfterCreateSuccess("discussions").BindFunc(func(e *core.RecordEvent) error {
		discussionId := e.Record.Id
		authorId := e.Record.GetString("author")

		// set auto watch for the discussion author
		err := createWatchPreference(e.App, authorId, discussionId)
		if err != nil {
			e.App.Logger().Warn(
				"Failed to create auto watch preference for the discussion author",
				slog.String("error", err.Error()),
				slog.String("user", authorId),
				slog.String("discussion", discussionId),
			)
		}

		// send discussion notifications
		routine.FireAndForget(func() {
			err := createDiscussionNotifications(app, e.Record)
			if err != nil {
				e.App.Logger().Warn(
					"Failed to create discussion notification for all subscribed users",
					slog.String("error", err.Error()),
					slog.String("discussion", e.Record.Id),
				)
			}
		})

		return e.Next()
	})
	app.OnRecordAfterUpdateSuccess("discussions").BindFunc(func(e *core.RecordEvent) error {
		old := e.Record.Original()
		created := e.Record.GetDateTime("created")
		updated := e.Record.GetDateTime("updated")

		isPrivateToPublic := !e.Record.GetBool("private") && e.Record.GetBool("private") != old.GetBool("private")

		// extend the threshold in case of special fields change
		threshold := 30 * time.Minute
		if e.Record.GetString("category") != old.GetString("category") ||
			len(list.SubtractSlice(e.Record.GetStringSlice("labels"), old.GetStringSlice("labels"))) > 0 {
			threshold = 21 * 24 * time.Hour // 3 weeks
		}

		// send discussion notifications
		if isPrivateToPublic || updated.Sub(created) <= threshold {
			routine.FireAndForget(func() {
				err := createDiscussionNotifications(app, e.Record)
				if err != nil {
					e.App.Logger().Warn(
						"Failed to create discussion notification for all subscribed users",
						slog.String("error", err.Error()),
						slog.String("discussion", e.Record.Id),
					)
				}
			})
		}

		return e.Next()
	})

	app.OnRecordAfterCreateSuccess("comments").BindFunc(func(e *core.RecordEvent) error {
		discussionId := e.Record.GetString("discussion")
		authorId := e.Record.GetString("author")

		// set auto watch for the comment author
		err := createWatchPreference(e.App, authorId, discussionId)
		if err != nil {
			e.App.Logger().Warn(
				"Failed to create auto watch preference for the comment author",
				slog.String("error", err.Error()),
				slog.String("user", authorId),
				slog.String("discussion", discussionId),
				slog.String("comment", e.Record.Id),
			)
		}

		// send comment notifications
		routine.FireAndForget(func() {
			err := createCommentNotifications(app, e.Record)
			if err != nil {
				e.App.Logger().Warn(
					"Failed to create comment notification for all subscribed users",
					slog.String("error", err.Error()),
					slog.String("comment", e.Record.Id),
				)
			}
		})

		return e.Next()
	})
	app.OnRecordAfterUpdateSuccess("comments").BindFunc(func(e *core.RecordEvent) error {
		// send comment notifications when @mentions has changed or a new participants has show up
		// (in case the edit happened less than 30min to avoid unnecessary spamming users)
		created := e.Record.GetDateTime("created")
		updated := e.Record.GetDateTime("updated")
		if updated.Sub(created) <= 30*time.Minute {
			routine.FireAndForget(func() {
				err := createCommentNotifications(app, e.Record)
				if err != nil {
					e.App.Logger().Warn(
						"Failed to create comment notification for all subscribed users",
						slog.String("error", err.Error()),
						slog.String("comment", e.Record.Id),
					)
				}
			})
		}

		return e.Next()
	})

	app.OnRecordAfterCreateSuccess("releases").BindFunc(func(e *core.RecordEvent) error {
		// send release notifications
		routine.FireAndForget(func() {
			err := createReleaseNotifications(app, e.Record)
			if err != nil {
				e.App.Logger().Warn(
					"Failed to create release notification for all subscribed users",
					slog.String("error", err.Error()),
					slog.String("release", e.Record.Id),
				)
			}
		})

		return e.Next()
	})
	app.OnRecordAfterUpdateSuccess("releases").BindFunc(func(e *core.RecordEvent) error {
		// send release notifications, if not already
		//
		// note: we are comparing the create and update times to prevent sending notifications
		// for changes happened 30min after the published release in order to avoid spamming
		// users since often such changes are result of mass updates like channel reassignments
		created := e.Record.GetDateTime("created")
		updated := e.Record.GetDateTime("updated")
		isDraftToPublish := !e.Record.GetBool("draft") && e.Record.Original().GetBool("draft")

		if isDraftToPublish || updated.Sub(created) <= 30*time.Minute {
			routine.FireAndForget(func() {
				err := createReleaseNotifications(app, e.Record)
				if err != nil {
					e.App.Logger().Warn(
						"Failed to create release notification for all subscribed users",
						slog.String("error", err.Error()),
						slog.String("release", e.Record.Id),
					)
				}
			})
		}

		return e.Next()
	})

	app.Cron().Add("notificationsCleanup", "3 0 * * *", func() {
		beforeDate := time.Now().AddDate(0, -1, 0) // ~1 month  ago

		err := deleteOldNotifications(app, "discussionNotifications", beforeDate)
		if err != nil {
			app.Logger().Warn("Failed to cleanup old discussion notifications", "error", err)
		}

		err = deleteOldNotifications(app, "commentNotifications", beforeDate)
		if err != nil {
			app.Logger().Warn("Failed to cleanup old comment notifications", "error", err)
		}

		err = deleteOldNotifications(app, "releaseNotifications", beforeDate)
		if err != nil {
			app.Logger().Warn("Failed to cleanup old release notifications", "error", err)
		}
	})
}

// deleteOldNotifications delete all notifications that are created before createdBefore date.
func deleteOldNotifications(app core.App, collectionIdOrName string, createdBefore time.Time) error {
	formattedDate := createdBefore.UTC().Format(types.DefaultDateLayout)

	var errs []error

	page := 0
	queryLimit := 2000
	for {
		notifications, err := app.FindRecordsByFilter(
			collectionIdOrName,
			"created <= {:created}",
			"",
			queryLimit,
			page,
			dbx.Params{"created": formattedDate},
		)
		if err != nil {
			return err
		}

		for _, notification := range notifications {
			err := app.Delete(notification)
			if err != nil {
				errs = append(errs, fmt.Errorf("failed to delete %s (%s): %w", notification.Id, notification.Collection().Name, err))
			}
		}

		// no more notifications
		if len(notifications) < queryLimit {
			break
		}

		notifications = nil
		page++
	}

	return errors.Join(errs...)
}

// (unless they have previously unwatched on their own)
func createWatchPreference(app core.App, userId string, discussionId string) error {
	discussionWatchers, err := app.FindCachedCollectionByNameOrId("discussionWatchers")
	if err != nil {
		return err
	}

	watchPreference, err := app.FindFirstRecordByFilter(
		discussionWatchers,
		"user={:user} && discussion={:discussion}",
		dbx.Params{
			"user":       userId,
			"discussion": discussionId,
		},
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if watchPreference == nil {
		// auto watch
		watchPreference = core.NewRecord(discussionWatchers)
		watchPreference.Set("user", userId)
		watchPreference.Set("discussion", discussionId)
		watchPreference.Set("active", true)
		err = app.Save(watchPreference)
		if err != nil {
			return err
		}
	}

	return nil
}

func createReleaseNotifications(app core.App, release *core.Record) error {
	if release.GetBool(NoNotificationsKey) || release.GetBool("draft") {
		return nil
	}

	channel, err := app.FindRecordById("channels", release.GetString("channel"))
	if err != nil {
		return fmt.Errorf("failed to retrieve release channel: %w", err)
	}

	repository, err := app.FindRecordById("repositories", channel.GetString("repository"))
	if err != nil {
		return fmt.Errorf("failed to retrieve release repository: %w", err)
	}

	isPrivate := repository.GetBool("private")

	onlyInclude := make(map[string]struct{})

	// load maintainers since only they can receive notifications for private repositories
	if isPrivate {
		maintainers, err := app.FindAllRecords("users", dbx.HashExp{"maintainer": true})
		if err != nil {
			return fmt.Errorf("failed to retrieve all maintainers: %w", err)
		}

		for _, m := range maintainers {
			onlyInclude[m.Id] = struct{}{}
		}
	}

	mentionedUsers, err := findMentionedUsers(app, release.GetString("content"), maxMentions)
	if err != nil {
		return fmt.Errorf("failed to retrieve mentioned users: %w", err)
	}

	exclude := make(map[string]struct{}, len(mentionedUsers))

	var errs []error

	for _, user := range mentionedUsers {
		if _, ok := exclude[user.Id]; ok {
			continue
		}

		if len(onlyInclude) > 0 {
			if _, ok := onlyInclude[user.Id]; !ok {
				continue
			}
		}

		settings, err := app.FindFirstRecordByData("notificationSettings", "user", user.Id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			errs = append(errs, fmt.Errorf("failed to fetch notification settings for mentioned user %s - %w", user.Id, err))
			continue
		}
		processedFlag := settings == nil || !settings.GetBool("emailNotifications")

		err = createReleaseNotification(app, user.Id, release.Id, processedFlag)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to create release notification for %s via mention - %w", user.Id, err))
		} else {
			exclude[user.Id] = struct{}{}
		}
	}

	params := dbx.Params{
		"project": repository.GetString("project"),
		"channel": channel.Id,
	}

	filter := "projects:each ?= {:project} || channels:each ?= {:channel}"

	page := 0
	queryLimit := 2000
	for {
		notificationSettings, err := app.FindRecordsByFilter(
			"notificationSettings",
			filter,
			"",
			queryLimit,
			page,
			params,
		)
		if err != nil {
			return fmt.Errorf("failed to retrieve release notificationSettings: %w", err)
		}

		for _, settings := range notificationSettings {
			userId := settings.GetString("user")

			if _, ok := exclude[userId]; ok {
				continue
			}

			if len(onlyInclude) > 0 {
				if _, ok := onlyInclude[userId]; !ok {
					continue
				}
			}

			err := createReleaseNotification(app, userId, release.Id, !settings.GetBool("emailNotifications"))
			if err != nil {
				errs = append(errs, fmt.Errorf("failed to create release notification for %s via notificationSettings - %w", userId, err))
			} else {
				exclude[userId] = struct{}{}
			}
		}

		// no more users
		if len(notificationSettings) < queryLimit {
			break
		}

		notificationSettings = nil
		page++
	}

	return errors.Join(errs...)
}

func createReleaseNotification(app core.App, userId string, releaseId string, processed bool) error {
	releaseNotifications, err := app.FindCachedCollectionByNameOrId("releaseNotifications")
	if err != nil {
		return err
	}

	notification := core.NewRecord(releaseNotifications)
	notification.Set("user", userId)
	notification.Set("release", releaseId)
	notification.Set("processed", processed)

	err = app.Save(notification)
	if err != nil {
		// check if the error was because of already existing record
		_, findErr := app.FindFirstRecordByFilter(releaseNotifications, "user={:user} && release={:release}", dbx.Params{
			"user":    userId,
			"release": releaseId,
		})
		if findErr == nil {
			return nil // already exist
		}

		return err
	}

	return nil
}

// mentions
// -------------------------------------------------------------------

var mentionRegex = regexp.MustCompile(`(?:\W|^)\@([\w\-]+)`)

func findMentionedUsers(app core.App, content string, limit int) ([]*core.Record, error) {
	matches := mentionRegex.FindAllStringSubmatch(content, -1)

	if limit == -1 {
		limit = len(matches)
	}

	var usernames = make([]any, 0, min(limit, len(matches)))
	for i, match := range matches {
		if i >= limit {
			break
		}
		usernames = append(usernames, match[1])
	}

	if len(usernames) == 0 {
		return nil, nil
	}

	return app.FindAllRecords("users", dbx.HashExp{"username": usernames})
}

func createCommentNotifications(app core.App, comment *core.Record) error {
	if comment.GetBool(NoNotificationsKey) {
		return nil
	}

	discussion, err := app.FindRecordById("discussions", comment.GetString("discussion"))
	if err != nil {
		return fmt.Errorf("failed to retrieve comment %q discussion: %w", comment.Id, err)
	}

	category, err := app.FindRecordById("categories", discussion.GetString("category"))
	if err != nil {
		return fmt.Errorf("failed to retrieve comment %q discussion's category: %w", comment.Id, err)
	}

	isPrivate := discussion.GetBool("private")

	onlyInclude := make(map[string]struct{}, 2)

	// load maintainers since only they and the author of the discussion can receive notifications for private discussions
	if isPrivate {
		maintainers, err := app.FindAllRecords("users", dbx.HashExp{"maintainer": true})
		if err != nil {
			return fmt.Errorf("failed to retrieve all maintainers: %w", err)
		}

		for _, m := range maintainers {
			onlyInclude[m.Id] = struct{}{}
		}

		onlyInclude[discussion.GetString("author")] = struct{}{}
	}

	mentionedUsers, err := findMentionedUsers(app, comment.GetString("content"), maxMentions)
	if err != nil {
		return fmt.Errorf("failed to retrieve mentioned users: %w", err)
	}

	var errs []error

	exclude := make(map[string]struct{}, len(mentionedUsers)+1)
	exclude[comment.GetString("author")] = struct{}{}

	// mentions
	// ---
	for _, user := range mentionedUsers {
		if _, ok := exclude[user.Id]; ok {
			continue
		}

		if len(onlyInclude) > 0 {
			if _, ok := onlyInclude[user.Id]; !ok {
				continue
			}
		}

		settings, err := app.FindFirstRecordByData("notificationSettings", "user", user.Id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			errs = append(errs, fmt.Errorf("failed to fetch notification settings for mentioned user %s - %w", user.Id, err))
			continue
		}
		processedFlag := settings == nil || !settings.GetBool("emailNotifications")

		err = createCommentNotification(app, user.Id, comment.Id, processedFlag)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to create comment notification for %s via mention - %w", user.Id, err))
		} else {
			exclude[user.Id] = struct{}{}
		}
	}

	// don't send further notifications if the comment or its parent are minimized
	// ---
	var parent *core.Record
	if replyTo := comment.GetString("replyTo"); replyTo != "" {
		parent, _ = app.FindRecordById("comments", replyTo)
	}

	if comment.GetBool("minimized") || (parent != nil && parent.GetBool("minimized")) {
		return errors.Join(errs...)
	}

	// explicit watch preferences
	// ---
	watchers, err := app.FindAllRecords("discussionWatchers", dbx.HashExp{
		"discussion": comment.GetString("discussion"),
	})
	if err != nil {
		return fmt.Errorf("failed to retrieve all discussionWatchers: %w", err)
	}

	for _, watcher := range watchers {
		userId := watcher.GetString("user")

		if _, ok := exclude[userId]; ok {
			continue
		}

		if !watcher.GetBool("active") {
			exclude[userId] = struct{}{}
			continue
		}

		if len(onlyInclude) > 0 {
			if _, ok := onlyInclude[userId]; !ok {
				continue
			}
		}

		settings, err := app.FindFirstRecordByData("notificationSettings", "user", userId)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			errs = append(errs, fmt.Errorf("failed to fetch notification settings for mentioned user %s - %w", userId, err))
			continue
		}

		processedFlag := settings == nil || !settings.GetBool("emailNotifications")

		err = createCommentNotification(app, userId, comment.Id, processedFlag)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to create comment notification for %s via discussionWatchers - %w", userId, err))
			continue
		}

		exclude[userId] = struct{}{}
	}

	// implicit watch preferences
	// ---
	labels := discussion.GetStringSlice("labels")

	implicitFilters := make([]string, 0, len(labels)+1)
	implicitFilters = append(implicitFilters, "projects:each?={:project} || categories:each?={:category}")

	implicitFilterParams := make(dbx.Params, len(labels)+2)
	implicitFilterParams["project"] = category.GetString("project")
	implicitFilterParams["category"] = category.Id

	for i, id := range labels {
		paramName := "label" + strconv.Itoa(i)
		implicitFilterParams[paramName] = id
		implicitFilters = append(implicitFilters, "labels:each?={:"+paramName+"}")
	}

	implicitFiltersStr := strings.Join(implicitFilters, " || ")

	page := 0
	queryLimit := 2000
	for {
		implicitWatchSettings, err := app.FindRecordsByFilter(
			"notificationSettings",
			"implicitWatch=true && ("+implicitFiltersStr+")",
			"",
			queryLimit,
			page,
			implicitFilterParams,
		)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to retrieve implicit watchers - %w", err))
			continue
		}

		for _, settings := range implicitWatchSettings {
			userId := settings.GetString("user")

			if _, ok := exclude[userId]; ok {
				continue
			}

			if len(onlyInclude) > 0 {
				if _, ok := onlyInclude[userId]; !ok {
					continue
				}
			}

			processedFlag := settings == nil || !settings.GetBool("emailNotifications")

			err = createCommentNotification(app, userId, comment.Id, processedFlag)
			if err != nil {
				errs = append(errs, fmt.Errorf("failed to create comment notification for %s via implicit watch (notificationSettings) - %w", userId, err))
				continue
			}

			exclude[userId] = struct{}{}
		}

		// no more users
		if len(implicitWatchSettings) < queryLimit {
			break
		}

		implicitWatchSettings = nil
		page++
	}

	return errors.Join(errs...)
}

func createCommentNotification(app core.App, userId string, commentId string, processed bool) error {
	commentNotifications, err := app.FindCachedCollectionByNameOrId("commentNotifications")
	if err != nil {
		return err
	}

	notification := core.NewRecord(commentNotifications)
	notification.Set("user", userId)
	notification.Set("comment", commentId)
	notification.Set("processed", processed)

	err = app.Save(notification)
	if err != nil {
		// check if the error was because of already existing record
		_, findErr := app.FindFirstRecordByFilter(commentNotifications, "user={:user} && comment={:comment}", dbx.Params{
			"user":    userId,
			"comment": commentId,
		})
		if findErr == nil {
			return nil // already exist
		}

		return err
	}

	return nil
}

// -------------------------------------------------------------------

func createDiscussionNotifications(app core.App, discussion *core.Record) error {
	if discussion.GetBool(NoNotificationsKey) {
		return nil
	}

	isPrivate := discussion.GetBool("private")

	onlyInclude := make(map[string]struct{})

	// load maintainers since only they can receive notifications for private discussions
	if isPrivate {
		maintainers, err := app.FindAllRecords("users", dbx.HashExp{"maintainer": true})
		if err != nil {
			return fmt.Errorf("failed to retrieve all maintainers: %w", err)
		}

		for _, m := range maintainers {
			onlyInclude[m.Id] = struct{}{}
		}
	}

	mentionedUsers, err := findMentionedUsers(app, discussion.GetString("content"), maxMentions)
	if err != nil {
		return fmt.Errorf("failed to retrieve mentioned users: %w", err)
	}

	var errs []error

	exclude := make(map[string]struct{}, len(mentionedUsers)+1)
	exclude[discussion.GetString("author")] = struct{}{}

	for _, user := range mentionedUsers {
		if _, ok := exclude[user.Id]; ok {
			continue
		}

		if len(onlyInclude) > 0 {
			if _, ok := onlyInclude[user.Id]; !ok {
				continue
			}
		}

		settings, err := app.FindFirstRecordByData("notificationSettings", "user", user.Id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			errs = append(errs, fmt.Errorf("failed to fetch notification settings for mentioned user %s - %w", user.Id, err))
			continue
		}
		processedFlag := settings == nil || !settings.GetBool("emailNotifications")

		err = createDiscussionNotification(app, user.Id, discussion.Id, processedFlag)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to create discussion notification for %s via mention - %w", user.Id, err))
		} else {
			exclude[user.Id] = struct{}{}
		}
	}

	category, err := app.FindRecordById("categories", discussion.GetString("category"))
	if err != nil {
		return fmt.Errorf("failed to retrieve discussion category: %w", err)
	}

	labelIds := discussion.GetStringSlice("labels")

	params := dbx.Params{
		"project":  category.GetString("project"),
		"category": category.Id,
	}

	filters := make([]string, 0, len(labelIds)+1)
	filters = append(filters, "projects:each ?= {:project} || categories:each ?= {:category}")

	if len(labelIds) > 0 {
		for i, id := range labelIds {
			placeholder := "label" + strconv.Itoa(i)
			filters = append(filters, "labels:each ?= {:"+placeholder+"}")
			params[placeholder] = id
		}
	}

	page := 0
	queryLimit := 2000
	for {
		notificationSettings, err := app.FindRecordsByFilter(
			"notificationSettings",
			strings.Join(filters, " || "),
			"",
			queryLimit,
			page,
			params,
		)
		if err != nil {
			return fmt.Errorf("failed to retrieve discussion notificationSettings: %w", err)
		}

		for _, settings := range notificationSettings {
			userId := settings.GetString("user")

			if _, ok := exclude[userId]; ok {
				continue
			}

			if len(onlyInclude) > 0 {
				if _, ok := onlyInclude[userId]; !ok {
					continue
				}
			}

			err := createDiscussionNotification(app, userId, discussion.Id, !settings.GetBool("emailNotifications"))
			if err != nil {
				errs = append(errs, fmt.Errorf("failed to create discussion notification for %s via notificationSettings - %w", userId, err))
			} else {
				exclude[userId] = struct{}{}
			}
		}

		// no more users
		if len(notificationSettings) < queryLimit {
			break
		}

		notificationSettings = nil
		page++
	}

	return errors.Join(errs...)
}

func createDiscussionNotification(app core.App, userId string, discussionId string, processed bool) error {
	discussionNotifications, err := app.FindCachedCollectionByNameOrId("discussionNotifications")
	if err != nil {
		return err
	}

	notification := core.NewRecord(discussionNotifications)
	notification.Set("user", userId)
	notification.Set("discussion", discussionId)
	notification.Set("processed", processed)

	err = app.Save(notification)
	if err != nil {
		// check if the error was because of already existing record
		_, findErr := app.FindFirstRecordByFilter(discussionNotifications, "user={:user} && discussion={:discussion}", dbx.Params{
			"user":       userId,
			"discussion": discussionId,
		})
		if findErr == nil {
			return nil // already exist
		}

		return err
	}

	return nil
}
