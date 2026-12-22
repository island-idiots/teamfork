package hooks

import (
	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"golang.org/x/crypto/ssh"
)

// GeneratePublicKeyFingerprint generates a fingerprint for each
// registered SSH public key to allow easier and consistent querying.
func GeneratePublicKeyFingerprint(app core.App) {
	onSave := func(e *core.RecordEvent) error {
		var fingerprint string
		if rawPublicKey := e.Record.GetString("publicKey"); rawPublicKey != "" {
			publicKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(rawPublicKey))
			if err != nil {
				e.App.Logger().Debug("failed to parse public key", "publicKey", rawPublicKey, "error", err)
				return validation.Errors{
					"publicKey": validation.NewError("invalid_public_key", "Invalid or unknown public key format."),
				}
			}
			fingerprint = ssh.FingerprintSHA256(publicKey)
		}
		e.Record.Set("fingerprint", fingerprint)

		// ensure that the associated user is currently a maintainer
		user, err := e.App.FindRecordById("users", e.Record.GetString("user"))
		if err != nil || !user.GetBool("maintainer") {
			return validation.Errors{
				"user": validation.NewError("not_a_maintainer", "Only maintainers can have SSH keys."),
			}
		}

		return e.Next()
	}
	app.OnRecordCreate("sshKeys").BindFunc(onSave)
	app.OnRecordUpdate("sshKeys").BindFunc(onSave)
}
