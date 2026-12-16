package apiclient

import (
	"fmt"
	"regexp"

	"golang.org/x/mod/semver"
)

// MinInlineCredentialsServerVersion is the first server release that writes the "credentials"
// of a component save (ENG-554). An older server ignores the field, so the save would succeed
// without writing a single secret. The same version is written out, each marked TODO(ENG-554),
// in these files of the youdeploy-http-api monorepo (change them together):
//   - backend/swagger/commons/definitions.yml, the description of "credentials"
//   - docs/reference/060-stackforms/05-reference/01-widgets/09-cy_cred.mdx
//   - backend/tf_provider/templates/resources/component.md.tmpl, then regenerate the docs
//
// TODO(ENG-554): placeholder, set to the release tag carrying the backend change before merging
const MinInlineCredentialsServerVersion = "v6.41.0"

// minInlineCredentialsRCVersion is the first release candidate that writes the "credentials" of
// a component save. Release candidates are numbered on the line before the release they are
// promoted to (v6.40.3-rc becomes v6.41.0-saas), so they are compared against their own first
// release candidate
//
// TODO(ENG-554): placeholder, set to the first release candidate carrying the backend change
const minInlineCredentialsRCVersion = "v6.40.3"

// RequireInlineCredentialsSupport fails when the server c talks to is known to predate
// MinInlineCredentialsServerVersion. CreateOrUpdateComponent checks it before sending
// credentials; a caller making other writes first checks it before those
func RequireInlineCredentialsSupport(c APIClient) error {
	v, _, err := c.GetAppVersion()
	if err != nil {
		return fmt.Errorf("failed to read the server version, needed to send credentials: %w", err)
	}
	if v == nil || v.Version == nil {
		return fmt.Errorf("the server did not report its version, needed to send credentials")
	}
	if !InlineCredentialsSupported(*v.Version) {
		return fmt.Errorf(
			"the server runs %s, which ignores credentials sent with a component save: %s or later is required",
			*v.Version, MinInlineCredentialsServerVersion,
		)
	}
	return nil
}

// releaseVersion matches the version of a release build: vX.Y.Z, optionally -rc or -saas. A
// development build reports `git describe` output (commits past a tag, or a bare hash)
var releaseVersion = regexp.MustCompile(`^v?(\d+\.\d+\.\d+)(-rc|-saas)?$`)

// InlineCredentialsSupported reports whether a server of the given version writes the
// "credentials" of a component save. Only a release version can be compared; any other (a
// development build) is assumed to support it
func InlineCredentialsSupported(version string) bool {
	m := releaseVersion.FindStringSubmatch(version)
	if m == nil {
		return true
	}
	minVersion := MinInlineCredentialsServerVersion
	if m[2] == "-rc" {
		minVersion = minInlineCredentialsRCVersion
	}
	return semver.Compare("v"+m[1], minVersion) >= 0
}
