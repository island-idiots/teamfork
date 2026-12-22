package hooks

import (
	"fmt"
	"regexp"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// ReleaseTagSemver populates the fixed length release semver field from its tag.
func ReleaseTagSemver(app core.App) {
	onSave := func(e *core.RecordEvent) error {
		e.Record.Set("semver", paddedSemver(e.Record.GetString("tag")))
		return e.Next()
	}
	app.OnRecordCreate("releases").BindFunc(onSave)
	app.OnRecordUpdate("releases").BindFunc(onSave)
}

var numberRegex = regexp.MustCompile(`\d+`)

const maxPrereleaseLength = 21

// paddedSemver pads the provided semver string so that it has a fixed
// length (40 chars) and could be used for alphanumeric sorting.
//
// Note that build tags/metadata are stripped.
//
// Example outputs:
// - "1.2.3"         -> "00001.00002.000003-~~~~~~~~~~~~~~~~~~~~~"
// - "1.2.3+hash"    -> "00001.00002.000003-~~~~~~~~~~~~~~~~~~~~~"
// - "1.2.3-beta.4"  -> "00001.00002.000003-~~~~~~~~~~~~~beta.004"
func paddedSemver(version string) string {
	version = strings.TrimPrefix(version, "v")

	// strip metadata
	metadataStart := strings.Index(version, "+")
	if metadataStart >= 0 {
		version = version[:metadataStart]
	}

	var prerelease string
	prereleaseParts := strings.SplitN(version, "-", 2)
	if len(prereleaseParts) == 2 {
		prerelease = prereleaseParts[1]
		version = version[:len(version)-len(prerelease)-1]

		// pad all numbers in the prerelease for just in case it is not a single digit
		prerelease = numberRegex.ReplaceAllStringFunc(prerelease, func(m string) string {
			return fmt.Sprintf("%03s", m)
		})

		// limit prerelease up to 21 chars to avoid panicking
		if len(prerelease) > maxPrereleaseLength {
			prerelease = prerelease[:maxPrereleaseLength]
		}
	}

	baseParts := strings.SplitN(version, ".", 3)
	totalBaseParts := len(baseParts)

	var major string
	if totalBaseParts > 0 {
		major = baseParts[0]
	}

	var minor string
	if totalBaseParts > 1 {
		minor = baseParts[1]
	}

	var patch string
	if totalBaseParts > 2 {
		patch = baseParts[2]
	}

	return fmt.Sprintf(
		"%05s.%05s.%06s-%s%s",
		major,
		minor,
		patch,
		// note: padded with "~" char (the last printable) so that
		// stable releases can be ordered after release candidates
		strings.Repeat("~", maxPrereleaseLength-len(prerelease)),
		prerelease,
	)
}
