package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		jsonData := `[
			{
				"createRule": null,
				"deleteRule": null,
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text455797646",
						"max": 0,
						"min": 0,
						"name": "collectionRef",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text127846527",
						"max": 0,
						"min": 0,
						"name": "recordRef",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1582905952",
						"max": 0,
						"min": 0,
						"name": "method",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": true,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": true,
						"type": "autodate"
					}
				],
				"id": "pbc_2279338944",
				"indexes": [
					"CREATE INDEX ` + "`" + `idx_mfas_collectionRef_recordRef` + "`" + ` ON ` + "`" + `_mfas` + "`" + ` (collectionRef,recordRef)"
				],
				"listRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId",
				"name": "_mfas",
				"system": true,
				"type": "base",
				"updateRule": null,
				"viewRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId"
			},
			{
				"createRule": null,
				"deleteRule": null,
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text455797646",
						"max": 0,
						"min": 0,
						"name": "collectionRef",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text127846527",
						"max": 0,
						"min": 0,
						"name": "recordRef",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cost": 8,
						"help": "",
						"hidden": true,
						"id": "password901924565",
						"max": 0,
						"min": 0,
						"name": "password",
						"pattern": "",
						"presentable": false,
						"required": true,
						"system": true,
						"type": "password"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": true,
						"id": "text3866985172",
						"max": 0,
						"min": 0,
						"name": "sentTo",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": true,
						"type": "text"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": true,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": true,
						"type": "autodate"
					}
				],
				"id": "pbc_1638494021",
				"indexes": [
					"CREATE INDEX ` + "`" + `idx_otps_collectionRef_recordRef` + "`" + ` ON ` + "`" + `_otps` + "`" + ` (collectionRef, recordRef)"
				],
				"listRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId",
				"name": "_otps",
				"system": true,
				"type": "base",
				"updateRule": null,
				"viewRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId"
			},
			{
				"createRule": null,
				"deleteRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text455797646",
						"max": 0,
						"min": 0,
						"name": "collectionRef",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text127846527",
						"max": 0,
						"min": 0,
						"name": "recordRef",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text2462348188",
						"max": 0,
						"min": 0,
						"name": "provider",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1044722854",
						"max": 0,
						"min": 0,
						"name": "providerId",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": true,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": true,
						"type": "autodate"
					}
				],
				"id": "pbc_2281828961",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_externalAuths_record_provider` + "`" + ` ON ` + "`" + `_externalAuths` + "`" + ` (collectionRef, recordRef, provider)",
					"CREATE UNIQUE INDEX ` + "`" + `idx_externalAuths_collection_provider` + "`" + ` ON ` + "`" + `_externalAuths` + "`" + ` (collectionRef, provider, providerId)"
				],
				"listRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId",
				"name": "_externalAuths",
				"system": true,
				"type": "base",
				"updateRule": null,
				"viewRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId"
			},
			{
				"createRule": null,
				"deleteRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text455797646",
						"max": 0,
						"min": 0,
						"name": "collectionRef",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text127846527",
						"max": 0,
						"min": 0,
						"name": "recordRef",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text4228609354",
						"max": 0,
						"min": 0,
						"name": "fingerprint",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": true,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": true,
						"type": "autodate"
					}
				],
				"id": "pbc_4275539003",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_authOrigins_unique_pairs` + "`" + ` ON ` + "`" + `_authOrigins` + "`" + ` (collectionRef, recordRef, fingerprint)"
				],
				"listRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId",
				"name": "_authOrigins",
				"system": true,
				"type": "base",
				"updateRule": null,
				"viewRule": "@request.auth.id != '' && recordRef = @request.auth.id && collectionRef = @request.auth.collectionId"
			},
			{
				"authAlert": {
					"emailTemplate": {
						"body": "<p>Hello,</p>\n<p>We noticed a login to your {APP_NAME} account from a new location:</p>\n<p><em>{ALERT_INFO}</em></p>\n<p><strong>If this wasn't you, you should immediately change your {APP_NAME} account password to revoke access from all other locations.</strong></p>\n<p>If this was you, you may disregard this email.</p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
						"subject": "Login from a new location"
					},
					"enabled": false
				},
				"authRule": "",
				"authToken": {
					"duration": 86400
				},
				"confirmEmailChangeTemplate": {
					"body": "<p>Hello,</p>\n<p>Click on the button below to confirm your new email address.</p>\n<p>\n  <a class=\"btn\" href=\"{APP_URL}/_/#/auth/confirm-email-change/{TOKEN}\" target=\"_blank\" rel=\"noopener\">Confirm new email</a>\n</p>\n<p><i>If you didn't ask to change your email address, please ignore this email.</i></p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
					"subject": "Confirm your {APP_NAME} new email address"
				},
				"createRule": null,
				"deleteRule": null,
				"emailChangeToken": {
					"duration": 1800
				},
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cost": 0,
						"help": "",
						"hidden": true,
						"id": "password901924565",
						"max": 0,
						"min": 8,
						"name": "password",
						"pattern": "",
						"presentable": false,
						"required": true,
						"system": true,
						"type": "password"
					},
					{
						"autogeneratePattern": "[a-zA-Z0-9]{50}",
						"help": "",
						"hidden": true,
						"id": "text2504183744",
						"max": 60,
						"min": 30,
						"name": "tokenKey",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"exceptDomains": [],
						"help": "",
						"hidden": false,
						"id": "email3885137012",
						"name": "email",
						"onlyDomains": [],
						"presentable": false,
						"required": true,
						"system": true,
						"type": "email"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool1547992806",
						"name": "emailVisibility",
						"presentable": false,
						"required": false,
						"system": true,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool256245529",
						"name": "verified",
						"presentable": false,
						"required": false,
						"system": true,
						"type": "bool"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": true,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": true,
						"type": "autodate"
					}
				],
				"fileToken": {
					"duration": 180
				},
				"id": "pbc_3142635823",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_tokenKey_pbc_3142635823` + "`" + ` ON ` + "`" + `_superusers` + "`" + ` (` + "`" + `tokenKey` + "`" + `)",
					"CREATE UNIQUE INDEX ` + "`" + `idx_email_pbc_3142635823` + "`" + ` ON ` + "`" + `_superusers` + "`" + ` (` + "`" + `email` + "`" + `) WHERE ` + "`" + `email` + "`" + ` != ''"
				],
				"listRule": null,
				"manageRule": null,
				"mfa": {
					"duration": 600,
					"enabled": false,
					"rule": ""
				},
				"name": "_superusers",
				"oauth2": {
					"enabled": false,
					"mappedFields": {
						"avatarURL": "",
						"id": "",
						"name": "",
						"username": ""
					}
				},
				"otp": {
					"duration": 180,
					"emailTemplate": {
						"body": "<p>Hello,</p>\n<p>Your one-time password is: <strong>{OTP}</strong></p>\n<p><i>If you didn't ask for the one-time password, you can ignore this email.</i></p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
						"subject": "OTP for {APP_NAME}"
					},
					"enabled": false,
					"length": 8
				},
				"passwordAuth": {
					"enabled": true,
					"identityFields": [
						"email"
					]
				},
				"passwordResetToken": {
					"duration": 1800
				},
				"resetPasswordTemplate": {
					"body": "<p>Hello,</p>\n<p>Click on the button below to reset your password.</p>\n<p>\n  <a class=\"btn\" href=\"{APP_URL}/_/#/auth/confirm-password-reset/{TOKEN}\" target=\"_blank\" rel=\"noopener\">Reset password</a>\n</p>\n<p><i>If you didn't ask to reset your password, please ignore this email.</i></p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
					"subject": "Reset your {APP_NAME} password"
				},
				"system": true,
				"type": "auth",
				"updateRule": null,
				"verificationTemplate": {
					"body": "<p>Hello,</p>\n<p>Thank you for joining us at {APP_NAME}.</p>\n<p>Click on the button below to verify your email address.</p>\n<p>\n  <a class=\"btn\" href=\"{APP_URL}/_/#/auth/confirm-verification/{TOKEN}\" target=\"_blank\" rel=\"noopener\">Verify</a>\n</p>\n<p><i>If you didn't recently register, please ignore this email.</i></p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
					"subject": "Verify your {APP_NAME} email"
				},
				"verificationToken": {
					"duration": 86400
				},
				"viewRule": null
			},
			{
				"authAlert": {
					"emailTemplate": {
						"body": "<p>Hello,</p>\n<p>We noticed a login to your {APP_NAME} account from a new location:</p>\n<p><em>{ALERT_INFO}</em></p>\n<p><strong>If this wasn't you, you should immediately change your {APP_NAME} account password to revoke access from all other locations.</strong></p>\n<p>If this was you, you may disregard this email.</p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
						"subject": "Login from a new location"
					},
					"enabled": false
				},
				"authRule": "verified = true",
				"authToken": {
					"duration": 432000
				},
				"confirmEmailChangeTemplate": {
					"body": "<p>Hello,</p>\n<p>Click on the button below to confirm your new email address.</p>\n<p>\n  <a class=\"btn\" href=\"{APP_URL}/_/#/auth/confirm-email-change/{TOKEN}\" target=\"_blank\" rel=\"noopener\">Confirm new email</a>\n</p>\n<p><i>If you didn't ask to change your email address, please ignore this email.</i></p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
					"subject": "Confirm your {APP_NAME} new email address"
				},
				"createRule": "",
				"deleteRule": "id = @request.auth.id",
				"emailChangeToken": {
					"duration": 1800
				},
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cost": 0,
						"help": "",
						"hidden": true,
						"id": "password901924565",
						"max": 0,
						"min": 8,
						"name": "password",
						"pattern": "",
						"presentable": false,
						"required": true,
						"system": true,
						"type": "password"
					},
					{
						"autogeneratePattern": "[a-zA-Z0-9]{50}",
						"help": "",
						"hidden": true,
						"id": "text2504183744",
						"max": 60,
						"min": 30,
						"name": "tokenKey",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"exceptDomains": [],
						"help": "",
						"hidden": false,
						"id": "email3885137012",
						"name": "email",
						"onlyDomains": [],
						"presentable": false,
						"required": true,
						"system": true,
						"type": "email"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool1547992806",
						"name": "emailVisibility",
						"presentable": false,
						"required": false,
						"system": true,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool256245529",
						"name": "verified",
						"presentable": false,
						"required": false,
						"system": true,
						"type": "bool"
					},
					{
						"autogeneratePattern": "user[0-9]{6}",
						"help": "",
						"hidden": false,
						"id": "text4166911607",
						"max": 100,
						"min": 0,
						"name": "username",
						"pattern": "^[a-zA-Z0-9\\-]+$",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "file376926767",
						"maxSelect": 1,
						"maxSize": 0,
						"mimeTypes": [
							"image/jpeg",
							"image/png",
							"image/svg+xml",
							"image/gif",
							"image/webp"
						],
						"name": "avatar",
						"presentable": true,
						"protected": false,
						"required": false,
						"system": false,
						"thumbs": [],
						"type": "file"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1579384326",
						"max": 255,
						"min": 0,
						"name": "name",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"fileToken": {
					"duration": 180
				},
				"id": "_pb_users_auth_",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_tokenKey__pb_users_auth_` + "`" + ` ON ` + "`" + `users` + "`" + ` (` + "`" + `tokenKey` + "`" + `)",
					"CREATE UNIQUE INDEX ` + "`" + `idx_email__pb_users_auth_` + "`" + ` ON ` + "`" + `users` + "`" + ` (` + "`" + `email` + "`" + `) WHERE ` + "`" + `email` + "`" + ` != ''",
					"CREATE UNIQUE INDEX ` + "`" + `idx_szvjrts0mh` + "`" + ` ON ` + "`" + `users` + "`" + ` (` + "`" + `username` + "`" + `)"
				],
				"listRule": "",
				"manageRule": null,
				"mfa": {
					"duration": 600,
					"enabled": false,
					"rule": "@request.context != \"oauth2\""
				},
				"name": "users",
				"oauth2": {
					"enabled": false,
					"mappedFields": {
						"avatarURL": "avatar",
						"id": "",
						"name": "name",
						"username": "username"
					}
				},
				"otp": {
					"duration": 180,
					"emailTemplate": {
						"body": "<p>Hello,</p>\n<p>Your one-time password is: <strong>{OTP}</strong></p>\n<p><i>If you didn't ask for the one-time password, you can ignore this email.</i></p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
						"subject": "OTP for {APP_NAME}"
					},
					"enabled": false,
					"length": 8
				},
				"passwordAuth": {
					"enabled": true,
					"identityFields": [
						"email",
						"username"
					]
				},
				"passwordResetToken": {
					"duration": 1800
				},
				"resetPasswordTemplate": {
					"body": "<p>Hello,</p>\n<p>Click on the button below to reset your password.</p>\n<p>\n  <a class=\"btn\" href=\"{APP_URL}/_/#/auth/confirm-password-reset/{TOKEN}\" target=\"_blank\" rel=\"noopener\">Reset password</a>\n</p>\n<p><i>If you didn't ask to reset your password, please ignore this email.</i></p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
					"subject": "Reset your {APP_NAME} password"
				},
				"system": false,
				"type": "auth",
				"updateRule": "id = @request.auth.id",
				"verificationTemplate": {
					"body": "<p>Hello,</p>\n<p>Thank you for joining us at {APP_NAME}.</p>\n<p>Click on the button below to verify your email address.</p>\n<p>\n  <a class=\"btn\" href=\"{APP_URL}/_/#/auth/confirm-verification/{TOKEN}\" target=\"_blank\" rel=\"noopener\">Verify</a>\n</p>\n<p><i>If you didn't recently register, please ignore this email.</i></p>\n<p>\n  Thanks,<br/>\n  {APP_NAME} team\n</p>",
					"subject": "Verify your {APP_NAME} email"
				},
				"verificationToken": {
					"duration": 86400
				},
				"viewRule": ""
			},
			{
				"createRule": "@request.auth.maintainers_via_user.id ?!= \"\" &&\n@request.body.pinnedDiscussions:isset = false\n",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "file3834550803",
						"maxSelect": 0,
						"maxSize": 0,
						"mimeTypes": [
							"image/png",
							"image/svg+xml",
							"image/jpeg",
							"image/gif",
							"image/webp"
						],
						"name": "logo",
						"presentable": true,
						"protected": false,
						"required": false,
						"system": false,
						"thumbs": [],
						"type": "file"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text724990059",
						"max": 100,
						"min": 0,
						"name": "title",
						"pattern": "",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text2560465762",
						"max": 100,
						"min": 0,
						"name": "name",
						"pattern": "^[a-z0-9\\_\\-]+$",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1843675174",
						"max": 0,
						"min": 0,
						"name": "description",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text392674374",
						"max": 0,
						"min": 0,
						"name": "accentColor",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_1125843985",
						"help": "",
						"hidden": false,
						"id": "relation4287123658",
						"maxSelect": 5,
						"minSelect": 0,
						"name": "pinnedDiscussions",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"help": "Auto incremented when a new discussion is created.",
						"hidden": true,
						"id": "number672726080",
						"max": null,
						"min": 0,
						"name": "discussionsCounter",
						"onlyInt": true,
						"presentable": false,
						"required": false,
						"system": false,
						"type": "number"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_484305853",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_6a9fcox9x4` + "`" + ` ON ` + "`" + `projects` + "`" + ` (` + "`" + `name` + "`" + `)"
				],
				"listRule": "",
				"name": "projects",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.maintainers_via_user.id ?!= \"\" &&\n(\n\t@request.body.pinnedDiscussions:length = 0 ||\n\t@request.body.pinnedDiscussions:changed = false ||\n\t@request.body.pinnedDiscussions.category.project = id\n)\n",
				"viewRule": ""
			},
			{
				"createRule": "@request.auth.id != \"\" &&\n(\n\t// is not banned\n\t@request.auth.bans_via_user.id ?= \"\" ||\n\t(\n\t\t@request.auth.bans_via_user.until ?!= \"\" &&\n\t\t@request.auth.bans_via_user.until ?<= @now\n\t)\n) &&\n@request.body.author = @request.auth.id &&\n@request.body.locked:isset = false &&\n@request.body.lastActivity:isset = false &&\n(\n\t@request.auth.maintainers_via_user.id ?!= \"\" ||\n\t(\n\t\t@request.body.category.locked = false &&\n\t\t@request.body.labels:isset = false &&\n\t\t@request.body.pinColor:isset = false &&\n\t\t@request.body.pinnedComment:isset = false\n\t)\n) &&\n(\n\t// ensure that labels are from the same project as the category\n\t@request.body.labels:isset = false ||\n\t@request.body.labels.project = @request.body.category.project\n)\n",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "",
						"help": "projectID-number identifier populated automatically",
						"hidden": false,
						"id": "text3208210256",
						"max": 30,
						"min": 16,
						"name": "id",
						"pattern": "^[a-z0-9]+\\-[0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_3292755704",
						"help": "",
						"hidden": false,
						"id": "relation105650625",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "category",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation3182418120",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "author",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text724990059",
						"max": 300,
						"min": 0,
						"name": "title",
						"pattern": "",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1843675174",
						"max": 100000,
						"min": 0,
						"name": "content",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text2216147221",
						"max": 0,
						"min": 0,
						"name": "pinColor",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool80170468",
						"name": "closed",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool3939682449",
						"name": "locked",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool3523658193",
						"name": "private",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "file104153177",
						"maxSelect": 10,
						"maxSize": 0,
						"mimeTypes": [],
						"name": "files",
						"presentable": false,
						"protected": true,
						"required": false,
						"system": false,
						"thumbs": [],
						"type": "file"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_2193784671",
						"help": "",
						"hidden": false,
						"id": "relation3050373649",
						"maxSelect": 15,
						"minSelect": 0,
						"name": "labels",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_533777971",
						"help": "",
						"hidden": false,
						"id": "relation1225210694",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "pinnedComment",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"help": "Managed by a hook on discussion/comment create (used primarily for sorting).",
						"hidden": false,
						"id": "date1204205113",
						"max": "",
						"min": "",
						"name": "lastActivity",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "date"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_1125843985",
				"indexes": [
					"CREATE INDEX ` + "`" + `idx_bh0gg9ryr3` + "`" + ` ON ` + "`" + `discussions` + "`" + ` (` + "`" + `category` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_tkl42ihg4d` + "`" + ` ON ` + "`" + `discussions` + "`" + ` (` + "`" + `author` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_oh3pccsofc` + "`" + ` ON ` + "`" + `discussions` + "`" + ` (` + "`" + `lastActivity` + "`" + `)"
				],
				"listRule": "private = false ||\nauthor = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"name": "discussions",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.id != \"\" &&\n(\n\t// is not banned\n\t@request.auth.bans_via_user.id ?= \"\" ||\n\t(\n\t\t@request.auth.bans_via_user.until ?!= \"\" &&\n\t\t@request.auth.bans_via_user.until ?<= @now\n\t)\n) &&\n@request.body.author:changed = false &&\n@request.body.lastActivity:changed = false &&\n(\n\t@request.auth.maintainers_via_user.id ?!= \"\" ||\n\t(\n\t\tauthor = @request.auth.id &&\n\t\tlocked = false &&\n\t\t@request.body.pinColor:changed = false &&\n\t\t@request.body.private:changed = false &&\n\t\t@request.body.locked:changed = false &&\n\t\t@request.body.category:changed = false &&\n\t\t@request.body.labels:changed = false\n\t)\n) &&\n(\n\t// ensure that the pinnedComment is from the same discussion\n\t@request.body.pinnedComment = \"\" ||\n\t@request.body.pinnedComment.discussion = id\n)",
				"viewRule": "private = false ||\nauthor = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\""
			},
			{
				"createRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_484305853",
						"help": "",
						"hidden": false,
						"id": "relation800313582",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "project",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1704208859",
						"max": 100,
						"min": 0,
						"name": "icon",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text724990059",
						"max": 100,
						"min": 0,
						"name": "name",
						"pattern": "",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1843675174",
						"max": 500,
						"min": 0,
						"name": "description",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1030744068",
						"max": 500,
						"min": 0,
						"name": "createNote",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "number4113142680",
						"max": null,
						"min": 0,
						"name": "order",
						"onlyInt": true,
						"presentable": false,
						"required": false,
						"system": false,
						"type": "number"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool3939682449",
						"name": "locked",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text2539659139",
						"max": 0,
						"min": 0,
						"name": "template",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_3292755704",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_pq9g96nhui` + "`" + ` ON ` + "`" + `categories` + "`" + ` (\n  ` + "`" + `project` + "`" + `,\n  ` + "`" + `name` + "`" + `\n)"
				],
				"listRule": "",
				"name": "categories",
				"system": false,
				"type": "base",
				"updateRule": "@request.body.project:changed = false &&\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"viewRule": ""
			},
			{
				"createRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_484305853",
						"help": "",
						"hidden": false,
						"id": "relation800313582",
						"maxSelect": 1,
						"minSelect": 0,
						"name": "project",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1716930793",
						"max": 0,
						"min": 0,
						"name": "color",
						"pattern": "",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text724990059",
						"max": 100,
						"min": 0,
						"name": "name",
						"pattern": "",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "number4113142680",
						"max": null,
						"min": null,
						"name": "order",
						"onlyInt": false,
						"presentable": false,
						"required": false,
						"system": false,
						"type": "number"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_2193784671",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_dv8zonkld3` + "`" + ` ON ` + "`" + `labels` + "`" + ` (\n  ` + "`" + `project` + "`" + `,\n  ` + "`" + `name` + "`" + `\n)"
				],
				"listRule": "",
				"name": "labels",
				"system": false,
				"type": "base",
				"updateRule": "@request.body.project:changed = false &&\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"viewRule": ""
			},
			{
				"createRule": "@request.auth.id != \"\" &&\n(\n\t// is not banned\n\t@request.auth.bans_via_user.id ?= \"\" ||\n\t(\n\t\t@request.auth.bans_via_user.until ?!= \"\" &&\n\t\t@request.auth.bans_via_user.until ?<= @now\n\t)\n) &&\n@request.body.author = @request.auth.id &&\n(\n\t@request.body.replyTo:isset = false ||\n\t(\n\t\t@request.body.replyTo.discussion = @request.body.discussion &&\n\t\t// disallow subreplies for now\n\t\t@request.body.replyTo.replyTo = \"\"\n\t)\n) &&\n(\n\t@request.auth.maintainers_via_user.id ?!= \"\" ||\n\t(\n\t\t@request.body.minimized:isset = false &&\n\t\t@request.body.discussion.locked = false &&\n\t\t(\n\t\t\t// public discussion\n\t\t\t@request.body.discussion.private = false ||\n\t\t\t// OR the discussion author is the same\n\t\t\t@request.body.discussion.author = @request.body.author\n\t\t)\n\t)\n)\n",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"\n",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_1125843985",
						"help": "",
						"hidden": false,
						"id": "relation1519021197",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "discussion",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation3182418120",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "author",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_533777971",
						"help": "",
						"hidden": false,
						"id": "relation1853530023",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "replyTo",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text3065852031",
						"max": 100000,
						"min": 0,
						"name": "content",
						"pattern": "",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "file1204091606",
						"maxSelect": 10,
						"maxSize": 0,
						"mimeTypes": [],
						"name": "files",
						"presentable": false,
						"protected": true,
						"required": false,
						"system": false,
						"thumbs": [],
						"type": "file"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool1548516535",
						"name": "minimized",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_533777971",
				"indexes": [
					"CREATE INDEX ` + "`" + `idx_iqsziny6nl` + "`" + ` ON ` + "`" + `comments` + "`" + ` (` + "`" + `discussion` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_7x1f0r6972` + "`" + ` ON ` + "`" + `comments` + "`" + ` (` + "`" + `author` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_bx74pqtkm1` + "`" + ` ON ` + "`" + `comments` + "`" + ` (` + "`" + `replyTo` + "`" + `)"
				],
				"listRule": "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"name": "comments",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.id != \"\" &&\n(\n\t// is not banned\n\t@request.auth.bans_via_user.id ?= \"\" ||\n\t(\n\t\t@request.auth.bans_via_user.until ?!= \"\" &&\n\t\t@request.auth.bans_via_user.until ?<= @now\n\t)\n) &&\n@request.body.author:changed = false &&\n@request.body.discussion:changed = false &&\n@request.body.replyTo:changed = false &&\n(\n\t@request.auth.maintainers_via_user.id ?!= \"\" ||\n\t(\n\t\tauthor = @request.auth.id &&\n\t\t@request.body.minimized:changed = false &&\n\t\tdiscussion.locked = false &&\n\t\t(\n\t\t\t// public discussion\n\t\t\tdiscussion.private = false ||\n\t\t\t// OR the discussion author is the same\n\t\t\tdiscussion.author = author\n\t\t)\n\t)\n)\n",
				"viewRule": "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\""
			},
			{
				"createRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation2375276105",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "user",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text3485334036",
						"max": 500,
						"min": 0,
						"name": "note",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "date1133767476",
						"max": "",
						"min": "",
						"name": "until",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "date"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_3959505052",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_ro07r4em0w` + "`" + ` ON ` + "`" + `bans` + "`" + ` (` + "`" + `user` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_megom2zfz7` + "`" + ` ON ` + "`" + `bans` + "`" + ` (` + "`" + `created` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_5duzt4e3lc` + "`" + ` ON ` + "`" + `bans` + "`" + ` (` + "`" + `until` + "`" + `)"
				],
				"listRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"name": "bans",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"viewRule": "@request.auth.maintainers_via_user.id ?!= \"\""
			},
			{
				"createRule": "@request.auth.id != \"\" &&\n@request.body.user = @request.auth.id &&\n(\n\t@request.body.discussion.private = false ||\n\t@request.auth.maintainers_via_user.id ?!= \"\" ||\n\t@request.body.discussion.author = @request.auth.id\n)\n",
				"deleteRule": "user = @request.auth.id",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_1125843985",
						"help": "",
						"hidden": false,
						"id": "relation1519021197",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "discussion",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation358143215",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "user",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool1260321794",
						"name": "active",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_596827952",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_9gxfq8nqhx` + "`" + ` ON ` + "`" + `discussionWatchers` + "`" + ` (\n  ` + "`" + `discussion` + "`" + `,\n  ` + "`" + `user` + "`" + `\n)"
				],
				"listRule": "user = @request.auth.id",
				"name": "discussionWatchers",
				"system": false,
				"type": "base",
				"updateRule": "user = @request.auth.id &&\n@request.body.user:changed = false &&\n@request.body.discussion:changed = false\n",
				"viewRule": "user = @request.auth.id"
			},
			{
				"createRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_484305853",
						"help": "",
						"hidden": false,
						"id": "relation800313582",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "project",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1579384326",
						"max": 100,
						"min": 0,
						"name": "name",
						"pattern": "^[a-z0-9\\-\\_]+$",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool1001664029",
						"name": "private",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "number4113142680",
						"max": null,
						"min": 0,
						"name": "order",
						"onlyInt": true,
						"presentable": false,
						"required": false,
						"system": false,
						"type": "number"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_1354398535",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_xezjmn7er1` + "`" + ` ON ` + "`" + `repositories` + "`" + ` (\n  ` + "`" + `project` + "`" + `,\n  ` + "`" + `name` + "`" + `\n)"
				],
				"listRule": "private = false ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"name": "repositories",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"viewRule": "private = false ||\n@request.auth.maintainers_via_user.id ?!= \"\""
			},
			{
				"createRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_866841005",
						"help": "",
						"hidden": false,
						"id": "relation2734263879",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "channel",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text59357059",
						"max": 100,
						"min": 0,
						"name": "tag",
						"pattern": "",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1843675174",
						"max": 0,
						"min": 0,
						"name": "content",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "file104153177",
						"maxSelect": 50,
						"maxSize": 500000000,
						"mimeTypes": [],
						"name": "files",
						"presentable": false,
						"protected": true,
						"required": false,
						"system": false,
						"thumbs": [],
						"type": "file"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool1182570132",
						"name": "draft",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"autogeneratePattern": "",
						"help": "Auto filled with normalized version of the tag used primarily for sorting.",
						"hidden": false,
						"id": "text1377276479",
						"max": 500,
						"min": 0,
						"name": "semver",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"help": "Optional meta field that could be used to store internal release data such as build pipeline state, notes, etc.",
						"hidden": true,
						"id": "json3622966325",
						"maxSize": 0,
						"name": "meta",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "json"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_953728200",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_gwtfy4vkqk` + "`" + ` ON ` + "`" + `releases` + "`" + ` (\n  ` + "`" + `channel` + "`" + `,\n  ` + "`" + `tag` + "`" + `\n)",
					"CREATE INDEX ` + "`" + `idx_y9az0oleds` + "`" + ` ON ` + "`" + `releases` + "`" + ` (` + "`" + `channel` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_1lz3g9yjcb` + "`" + ` ON ` + "`" + `releases` + "`" + ` (` + "`" + `created` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_ak0n5ok0et` + "`" + ` ON ` + "`" + `releases` + "`" + ` (` + "`" + `semver` + "`" + `)"
				],
				"listRule": "@request.auth.maintainers_via_user.id ?!= \"\" ||\n(\n\tdraft = false &&\n\tchannel.repository.private = false\n)",
				"name": "releases",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"viewRule": "@request.auth.maintainers_via_user.id ?!= \"\" ||\n(\n\tdraft = false &&\n\tchannel.repository.private = false\n)"
			},
			{
				"createRule": null,
				"deleteRule": null,
				"fields": [
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 0,
						"min": 0,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_1125843985",
						"help": "",
						"hidden": false,
						"id": "relation3233413391",
						"maxSelect": 1,
						"minSelect": 0,
						"name": "discussion",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": false,
						"id": "number649901171",
						"max": null,
						"min": null,
						"name": "totalComments",
						"onlyInt": true,
						"presentable": false,
						"required": false,
						"system": false,
						"type": "number"
					}
				],
				"id": "pbc_2195101994",
				"indexes": [],
				"listRule": "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"name": "discussionStats",
				"system": false,
				"type": "view",
				"updateRule": null,
				"viewQuery": "SELECT\n\tdiscussions.id,\n\tdiscussions.id as discussion,\n\tcount(comments.id) as totalComments\nFROM discussions\nLEFT JOIN comments on comments.discussion = discussions.id\nGROUP BY discussions.id",
				"viewRule": "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\""
			},
			{
				"createRule": "user = @request.auth.id &&\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"deleteRule": "user = @request.auth.id",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation2375276105",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "user",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1579384326",
						"max": 0,
						"min": 0,
						"name": "name",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1630053352",
						"max": 0,
						"min": 0,
						"name": "publicKey",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "Autogenerated SHA256 fingerprint of publicKey (allow key lookups without depending on the formatting, comments, etc.)",
						"hidden": true,
						"id": "text4228609354",
						"max": 0,
						"min": 0,
						"name": "fingerprint",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_3232963855",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_hcl9s561vh` + "`" + ` ON ` + "`" + `sshKeys` + "`" + ` (\n  ` + "`" + `user` + "`" + `,\n  ` + "`" + `name` + "`" + `\n)",
					"CREATE INDEX ` + "`" + `idx_48c7cqtumj` + "`" + ` ON ` + "`" + `sshKeys` + "`" + ` (` + "`" + `fingerprint` + "`" + `)"
				],
				"listRule": "user = @request.auth.id",
				"name": "sshKeys",
				"system": false,
				"type": "base",
				"updateRule": "user = @request.auth.id &&\n@request.body.user:changed = false",
				"viewRule": "user = @request.auth.id"
			},
			{
				"createRule": null,
				"deleteRule": null,
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 1,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text724990059",
						"max": 300,
						"min": 0,
						"name": "title",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text3685223346",
						"max": 2500,
						"min": 0,
						"name": "content",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": false,
						"system": false,
						"type": "text"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_484305853",
						"help": "",
						"hidden": false,
						"id": "relation3826754452",
						"maxSelect": 1000,
						"minSelect": 0,
						"name": "orderedProjects",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_2339016183",
				"indexes": [],
				"listRule": "",
				"name": "home",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"viewRule": ""
			},
			{
				"createRule": null,
				"deleteRule": null,
				"fields": [
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 0,
						"min": 0,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_484305853",
						"help": "",
						"hidden": false,
						"id": "relation800313582",
						"maxSelect": 1,
						"minSelect": 0,
						"name": "project",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": false,
						"id": "number75850335",
						"max": null,
						"min": null,
						"name": "totalRepositories",
						"onlyInt": true,
						"presentable": false,
						"required": false,
						"system": false,
						"type": "number"
					}
				],
				"id": "pbc_710434723",
				"indexes": [],
				"listRule": "",
				"name": "projectStats",
				"system": false,
				"type": "view",
				"updateRule": null,
				"viewQuery": "SELECT\n\tprojects.id,\n\tprojects.id as project,\n\tcount(repositories.id) as totalRepositories\nFROM projects\nLEFT JOIN repositories on\n\t-- count only public repositories for now\n\trepositories.project = projects.id AND repositories.private = false\nGROUP BY projects.id",
				"viewRule": ""
			},
			{
				"createRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_1354398535",
						"help": "",
						"hidden": false,
						"id": "relation1560172493",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "repository",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1579384326",
						"max": 100,
						"min": 0,
						"name": "name",
						"pattern": "^[a-z0-9\\-\\_\\.]+$",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_866841005",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_7ibu7l8dkp` + "`" + ` ON ` + "`" + `channels` + "`" + ` (\n  ` + "`" + `repository` + "`" + `,\n  ` + "`" + `name` + "`" + `\n)"
				],
				"listRule": "repository.private = false ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"name": "channels",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"viewRule": "repository.private = false ||\n@request.auth.maintainers_via_user.id ?!= \"\""
			},
			{
				"createRule": "user = @request.auth.id",
				"deleteRule": "user = @request.auth.id",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation2375276105",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "user",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool1597436196",
						"name": "emailNotifications",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool1925646758",
						"name": "implicitWatch",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_484305853",
						"help": "Subscribe to all events in the project (takes precedence over all other events)",
						"hidden": false,
						"id": "relation1553183652",
						"maxSelect": 9999,
						"minSelect": 0,
						"name": "projects",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_3292755704",
						"help": "",
						"hidden": false,
						"id": "relation989021800",
						"maxSelect": 9999,
						"minSelect": 0,
						"name": "categories",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_2193784671",
						"help": "",
						"hidden": false,
						"id": "relation3050373649",
						"maxSelect": 9999,
						"minSelect": 0,
						"name": "labels",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": false,
						"collectionId": "pbc_866841005",
						"help": "",
						"hidden": false,
						"id": "relation4078232246",
						"maxSelect": 9999,
						"minSelect": 0,
						"name": "channels",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_461277053",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_35t4si3nhn` + "`" + ` ON ` + "`" + `notificationSettings` + "`" + ` (` + "`" + `user` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_na6uqj6w0c` + "`" + ` ON ` + "`" + `notificationSettings` + "`" + ` (` + "`" + `implicitWatch` + "`" + `)"
				],
				"listRule": "user = @request.auth.id",
				"name": "notificationSettings",
				"system": false,
				"type": "base",
				"updateRule": "user = @request.auth.id &&\n@request.body.user:changed = false\n",
				"viewRule": "user = @request.auth.id"
			},
			{
				"createRule": null,
				"deleteRule": "user = @request.auth.id",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation2375276105",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "user",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_533777971",
						"help": "",
						"hidden": false,
						"id": "relation2490651244",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "comment",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool2555855207",
						"name": "read",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool670768011",
						"name": "processed",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_628576382",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_vz420uq5ei` + "`" + ` ON ` + "`" + `commentNotifications` + "`" + ` (\n  ` + "`" + `user` + "`" + `,\n  ` + "`" + `comment` + "`" + `\n)",
					"CREATE INDEX ` + "`" + `idx_ijnqfsa4zk` + "`" + ` ON ` + "`" + `commentNotifications` + "`" + ` (` + "`" + `created` + "`" + `)"
				],
				"listRule": "user = @request.auth.id",
				"name": "commentNotifications",
				"system": false,
				"type": "base",
				"updateRule": "user = @request.auth.id &&\n@request.body.user:changed = false &&\n@request.body.comment:changed = false &&\n@request.body.processed:changed = false\n",
				"viewRule": "user = @request.auth.id"
			},
			{
				"createRule": null,
				"deleteRule": "user = @request.auth.id",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation2375276105",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "user",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_1125843985",
						"help": "",
						"hidden": false,
						"id": "relation3233413391",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "discussion",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool2555855207",
						"name": "read",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool670768011",
						"name": "processed",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_278429364",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_vz420uq5eikh6` + "`" + ` ON ` + "`" + `discussionNotifications` + "`" + ` (\n  ` + "`" + `user` + "`" + `,\n  ` + "`" + `discussion` + "`" + `\n)",
					"CREATE INDEX ` + "`" + `idx_ijnqfsa4zkrv9` + "`" + ` ON ` + "`" + `discussionNotifications` + "`" + ` (` + "`" + `created` + "`" + `)"
				],
				"listRule": "user = @request.auth.id",
				"name": "discussionNotifications",
				"system": false,
				"type": "base",
				"updateRule": "user = @request.auth.id &&\n@request.body.user:changed = false &&\n@request.body.discussion:changed = false &&\n@request.body.processed:changed = false",
				"viewRule": "user = @request.auth.id"
			},
			{
				"createRule": null,
				"deleteRule": "user = @request.auth.id",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation2375276105",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "user",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_953728200",
						"help": "",
						"hidden": false,
						"id": "relation427796000",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "release",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool2555855207",
						"name": "read",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool670768011",
						"name": "processed",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_1987733218",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_vz420uq5eikh60c3` + "`" + ` ON ` + "`" + `releaseNotifications` + "`" + ` (\n  ` + "`" + `user` + "`" + `,\n  ` + "`" + `release` + "`" + `\n)",
					"CREATE INDEX ` + "`" + `idx_ijnqfsa4zkrv9gca` + "`" + ` ON ` + "`" + `releaseNotifications` + "`" + ` (` + "`" + `created` + "`" + `)"
				],
				"listRule": "user = @request.auth.id",
				"name": "releaseNotifications",
				"system": false,
				"type": "base",
				"updateRule": "user = @request.auth.id &&\n@request.body.user:changed = false &&\n@request.body.release:changed = false &&\n@request.body.processed:changed = false",
				"viewRule": "user = @request.auth.id"
			},
			{
				"createRule": null,
				"deleteRule": null,
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_1125843985",
						"help": "",
						"hidden": false,
						"id": "relation3233413391",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "discussion",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": false,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation3438408122",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "editor",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": true,
						"id": "json1063113957",
						"maxSize": 5000000,
						"name": "changes",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "json"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_3666144669",
				"indexes": [
					"CREATE INDEX ` + "`" + `idx_355o24iaj4` + "`" + ` ON ` + "`" + `discussionHistory` + "`" + ` (` + "`" + `discussion` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_x12a83kgu5` + "`" + ` ON ` + "`" + `discussionHistory` + "`" + ` (` + "`" + `editor` + "`" + `)"
				],
				"listRule": "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"name": "discussionHistory",
				"system": false,
				"type": "base",
				"updateRule": null,
				"viewRule": "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\""
			},
			{
				"createRule": null,
				"deleteRule": null,
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_533777971",
						"help": "",
						"hidden": false,
						"id": "relation2490651244",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "comment",
						"presentable": false,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"cascadeDelete": false,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation3438408122",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "editor",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "relation"
					},
					{
						"help": "",
						"hidden": true,
						"id": "json539015229",
						"maxSize": 5000000,
						"name": "changes",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "json"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_4241261521",
				"indexes": [
					"CREATE INDEX ` + "`" + `idx_355o24iaj4ak7` + "`" + ` ON ` + "`" + `commentHistory` + "`" + ` (` + "`" + `comment` + "`" + `)",
					"CREATE INDEX ` + "`" + `idx_x12a83kgu51gn` + "`" + ` ON ` + "`" + `commentHistory` + "`" + ` (` + "`" + `editor` + "`" + `)"
				],
				"listRule": "comment.discussion.private = false ||\ncomment.discussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
				"name": "commentHistory",
				"system": false,
				"type": "base",
				"updateRule": null,
				"viewRule": "comment.discussion.private = false ||\ncomment.discussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\""
			},
			{
				"createRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"deleteRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "pbc_484305853",
						"help": "",
						"hidden": false,
						"id": "relation800313582",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "project",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text245846248",
						"max": 100,
						"min": 0,
						"name": "title",
						"pattern": "",
						"presentable": true,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"exceptDomains": [],
						"help": "",
						"hidden": false,
						"id": "url888727361",
						"name": "href",
						"onlyDomains": [],
						"presentable": false,
						"required": true,
						"system": false,
						"type": "url"
					},
					{
						"autogeneratePattern": "",
						"help": "",
						"hidden": false,
						"id": "text1704208859",
						"max": 100,
						"min": 0,
						"name": "icon",
						"pattern": "",
						"presentable": false,
						"primaryKey": false,
						"required": true,
						"system": false,
						"type": "text"
					},
					{
						"help": "",
						"hidden": false,
						"id": "number4113142680",
						"max": null,
						"min": null,
						"name": "order",
						"onlyInt": false,
						"presentable": false,
						"required": false,
						"system": false,
						"type": "number"
					},
					{
						"help": "",
						"hidden": false,
						"id": "bool458454037",
						"name": "compact",
						"presentable": false,
						"required": false,
						"system": false,
						"type": "bool"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_449060851",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_lzpmqs1zlp` + "`" + ` ON ` + "`" + `links` + "`" + ` (\n  ` + "`" + `project` + "`" + `,\n  ` + "`" + `title` + "`" + `\n)"
				],
				"listRule": "",
				"name": "links",
				"system": false,
				"type": "base",
				"updateRule": "@request.auth.maintainers_via_user.id ?!= \"\"",
				"viewRule": ""
			},
			{
				"createRule": null,
				"deleteRule": null,
				"fields": [
					{
						"autogeneratePattern": "[a-z0-9]{15}",
						"help": "",
						"hidden": false,
						"id": "text3208210256",
						"max": 15,
						"min": 15,
						"name": "id",
						"pattern": "^[a-z0-9]+$",
						"presentable": false,
						"primaryKey": true,
						"required": true,
						"system": true,
						"type": "text"
					},
					{
						"cascadeDelete": true,
						"collectionId": "_pb_users_auth_",
						"help": "",
						"hidden": false,
						"id": "relation2375276105",
						"maxSelect": 0,
						"minSelect": 0,
						"name": "user",
						"presentable": true,
						"required": true,
						"system": false,
						"type": "relation"
					},
					{
						"hidden": false,
						"id": "autodate2990389176",
						"name": "created",
						"onCreate": true,
						"onUpdate": false,
						"presentable": false,
						"system": false,
						"type": "autodate"
					},
					{
						"hidden": false,
						"id": "autodate3332085495",
						"name": "updated",
						"onCreate": true,
						"onUpdate": true,
						"presentable": false,
						"system": false,
						"type": "autodate"
					}
				],
				"id": "pbc_100609133",
				"indexes": [
					"CREATE UNIQUE INDEX ` + "`" + `idx_0jahxd4ags` + "`" + ` ON ` + "`" + `maintainers` + "`" + ` (` + "`" + `user` + "`" + `)"
				],
				"listRule": "",
				"name": "maintainers",
				"system": false,
				"type": "base",
				"updateRule": null,
				"viewRule": ""
			}
		]`

		return app.ImportCollectionsByMarshaledJSON([]byte(jsonData), true)
	}, func(app core.App) error {
		return nil
	})
}
