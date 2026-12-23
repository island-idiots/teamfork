TeamFork [![GoDoc](https://godoc.org/github.com/TrenholmeC/teamfork?status.svg)](https://pkg.go.dev/github.com/TrenholmeC/teamfork)
================================================================================

<!-- TODO: replace with TeamFork's own marketing/docs site, if any -->
TeamFork is a simple Git web server and discussions board that allows teams to manage and share their projects with project-scoped roles.

TeamFork is built with [PocketBase](https://ganigeorgiev.com/pocketbase) and [Shablon](https://ganigeorgiev.com/shablon) and it is distributed as a [single prebuilt executable](https://github.com/TrenholmeC/teamfork/releases).

Alternatively you can also extend it with the PocketBase Go/JS hooks in order to attach custom behavior such as comments filtering, post processing, builds automation, etc.

**NB! Note that TeamFork is still very experimental and many things may change or break! Please proceed with caution and understanding.**

- [Local setup](#local-setup)
- [Common configuration options](#common-configuration-options)
- [Going to production](#going-to-production)
- [Updating](#updating)
- [Extending](#extending)
- [Contributing](#contributing)
- [Security](#security)


## Local setup

1. Go to the [Releases page](https://github.com/TrenholmeC/teamfork/releases) and download the latest version for your platform.

2. Unzip the archive and start the executable from the terminal:
    ```sh
    # run `teamfork --help` for all available options
    ./teamfork serve
    ```

3. A browser window should open with the PocketBase installer page to create your first superuser.
  Once completed it will also automatically create a matching regular user account with the same superuser email and password, granted the global **Admin** role (see [docs/features/project-roles-rbac.md](docs/features/project-roles-rbac.md)) so it can create projects and assign roles (you can change the password later if you want).

That's it! You can go to `http://127.0.0.1:8090` and log in from the button in the top-right corner to create your first TeamFork project. From there the interface should be intuitive enough to guide you further.

You can configure system settings such as auto backups, uploaded files storage, SMTP mailer, OAuth2 auth, etc. from the PocketBase Dashboard. Below is short highlight for some common setup options, but you can always refer to the [PocketBase docs](https://pocketbase.io/docs/) for more details.


## Common configuration options

<details>
<summary>SMTP</summary>

In order to send emails you'll have to use either a local SMTP server or an external service like [Mailjet](https://www.mailjet.com/), [MailerSend](https://www.mailersend.com/), [Brevo](https://www.brevo.com/), [SendGrid](https://sendgrid.com/en-us), [AWS SES](https://aws.amazon.com/ses/), [Zoho CPaaS](https://www.zoho.com/cpaas/). etc.

Once you've decided on a mail service, you could enable the SMTP settings from your _PocketBase Dashboard > Settings > Mail settings_ page (http://127.0.0.1:8090/_/#/settings/mail).

> Make sure to also update the "Application URL" and "Application name" fields located in _PocketBase Dashboard > Settings > Application_!

</details>

<details>
<summary>OTP, OAuth2 and MFA authentication methods</summary>

By default TeamFork users can login with email/username + password, but you can also enable all other PocketBase authentication methods.
To do that you need to:
1. Temporary enable the Collections create/edit controls from _PocketBase Dashboard > Settings > Application > "Hide/lock collection and record controls"_ toggle.
2. Navigate to _PocketBase Dashboard > Collections > users > "Edit collection" cogwheel_ and click on the "Options" tab to adjust the allowed authentication methods.
3. Once saved, enable back the _"Hide/lock collection and record controls"_ toggle from 1) to prevent accidental schema changes.

Note that for the OAuth2 app redirect url/callback vendor config you must use `https://yourdomain.com/api/oauth2-redirect`.

</details>

<details>
<summary>Managing project and global roles</summary>

When a TeamFork app is first initialized a single user is automatically created with the credentials of the superuser and granted the global **Admin** role. From there:

- Per-project access (Member/Maintainer/Project Manager) is managed from the "Manage members" button in a project's header.
- Instance-wide roles (e.g. appointing further Admins) are managed from the "Global roles" link in the app footer, visible to existing Admins.

See [docs/features/project-roles-rbac.md](docs/features/project-roles-rbac.md) for the full permission model.

</details>

<details>
<summary>Git Push to TeamFork over SSH</summary>

To push your local Git repository to your TeamFork instance you must:

0. If not already, register a public SSH key in your "TeamFork user settings > SSH keys" modal.
1. Create a repository in the targeted project from the TeamFork interface.
2. Follow the placeholder instructions from the newly created repository in order to add the "remote" to your local Git repo.

</details>


## Going to production

Deploying your configured TeamFork app to a production environment is the same as stock PocketBase and it more-or-less boils down to uploading the binary to your VPS.

For more details and examples please follow the instructions in [deploying a PocketBase application](https://pocketbase.io/docs/going-to-production/).

Make sure to also check the [PocketBase recommendations section](https://pocketbase.io/docs/going-to-production/#recommendations).

One specific recommendation for TeamFork is to restrict your server (`22`) and TeamFork (default to `8022`) SSH ports only for your IP/subnet via firewall to prevent malicious access attempts.

Because some Git operations can be very memory intensive, I'd also suggest to enable swap partition (if not already).

If you are building Go modules, note that they are supported out of the box via the vanity import `yourdomain.com/projectName/repoName[/vN]`. In case the project and repository share the same name you can also use the shorter alias `yourdomain.com/projectName[/vN]` as part of your go module definition.


## Updating

The self-update command (`./teamfork update`) is currently disabled for this fork - it pointed at the upstream BugStage project's own release host, which doesn't serve TeamFork releases (see `base/main.go`). Until TeamFork has an equivalent release host, update by downloading the latest release manually from the [Releases page](https://github.com/TrenholmeC/teamfork/releases).


## Extending

> This section is still WIP. More details and example will be available in the near future.
> The UI can be technically also extended but, similar to PocketBase, it remains undocumented for now until the APIs stabilize.
> In the meantime, if you have a specific extensibility need, please open a [GitHub discussion](https://github.com/TrenholmeC/teamfork/discussions).

Because TeamFork is built with PocketBase, it can be extended in a similar manner using Go or JS hooks.

#### Extend with JS `pb_hooks`

To extend with JS it is enough to create `pb_hooks/*.pb.js` file(s) next to your executable and restart the application.

For example, here is a `pb_hooks/main.pb.js` hook that will print in the console the comment content before its creation:

```js
// pb_hooks/main.pb.js
/// <reference path="../pb_data/types.d.ts" />

onRecordCreateRequest((e) => {
    console.log(e.record.get("content"))

    e.next()
}, "comments");
```

For more details about the available hooks and methods, please refer to [PocketBase - Extend with JS](https://pocketbase.io/docs/js-overview/).

#### Extend with Go

TeamFork is also distributed as regular Go package allowing you to extend it with custom functionality using the exposed Go APIs.

0. [Install Go 1.27+](https://go.dev/doc/install)

1. Create a new project directory with `myapp/main.go` file inside it. Here is one minimal `main.go` file with a hook that will print in the console the comment content before its creation:

    ```go
    package main

    import (
        "log"

        "ganigeorgiev.com/pocketbase/pocketbase/core"
        "github.com/TrenholmeC/teamfork"
    )

    func main() {
        app := teamfork.New()

        app.OnRecordCreateRequest("comments").BindFunc(func(e *core.RecordRequestEvent) error {
            log.Println(e.Record.GetString("content"))
            return e.Next()
        })

        // ... optionally explore and copy the hooks of the prebuilt executable from https://github.com/TrenholmeC/teamfork/blob/main/base/main.go ...

        if err := app.Start(); err != nil {
            log.Fatal(err)
        }
    }
    ```

2. To init the dependencies, run `go mod init myapp && go mod tidy`.

3. To start the application, run `go run . serve`.

4. To build a statically linked executable, you can run `CGO_ENABLED=0 go build` and then start the created executable with `./myapp serve`.

You can also use the prebuilt executable `main.go` file as a reference located in [`base/main.go`](https://github.com/TrenholmeC/teamfork/blob/main/base/main.go).

For more details about the available hooks and methods, please refer to [PocketBase - Extend with Go](https://pocketbase.io/docs/go-overview/).


## Contributing

TeamFork is free and open source project published under the [MIT License](LICENSE.md).

<!-- TODO: update this section for TeamFork's own contribution policy/scope - carried over from upstream BugStage as-is -->
Please keep in mind that this is hobby and I work on it in my spare time. There are no plans to expand too much the project scope (at least not until PocketBase v1.0.0 is published), so feature requests may get rejected or left aside.

Direct code contributions ala "PR" are discouraged and instead users can open a discussion and attach their proposed changes as inline code or git diff file (`git diff > changes.diff`).


## Security

TeamFork is still very experimental and there are probably many issues that have been missed, including security related ones.

<!-- TODO: replace with TeamFork's own private reporting channel (e.g. a GitHub Security Advisory or a real contact email) - carried over from upstream BugStage's contact info, which doesn't apply here -->
If you discover a security vulnerability, please consider opening a private GitHub Security Advisory on this repository OR send an email to **(add a contact email here)**.

Once the issue is confirmed and resolved, you'll be credited in the fix release notes.

Please note that CVEs and security-preannouncements will be issued only for HIGH and CRITICAL vulnerabilities.
LOW and MEDIUM level vulnerabilities are managed the same way as regular bug fixes.
