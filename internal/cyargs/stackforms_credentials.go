package cyargs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/cycloidio/cycloid-cli/cmd/apiclient"
	"github.com/cycloidio/cycloid-cli/cmd/common"
)

// StackformsCredentialsEnvVarName holds the secrets of pinned cy_cred fields as JSON
var StackformsCredentialsEnvVarName = "CY_STACKFORMS_CREDENTIALS"

const (
	credentialsFileFlag            = "credentials-file"
	confirmCredentialOverwriteFlag = "confirm-credential-overwrite"
)

// AddStackFormsCredentialsFlags adds the flags that send the secrets of pinned cy_cred fields
// with the save. A secret is never accepted as a flag value, where it would land in the shell
// history and the process list: only from a file, stdin or an env var
func AddStackFormsCredentialsFlags(cmd *cobra.Command) {
	cmd.Flags().String(
		credentialsFileFlag, "",
		`path to a JSON file holding the secrets of pinned cy_cred fields, keyed by widget key: `+
			`{"<widget key>": {"<credential field>": "<secret>"}}. The field's value in the vars must `+
			`be the credential reference. Can be '-' to read from stdin. Can also be set using the `+
			StackformsCredentialsEnvVarName+` env var, which the file overrides key by key; it is sent by `+
			`every create and update, so set it for one command only. Secrets, `+
			`even from the env var alone, reconfigure the component, so a locked one refuses them. Needs a `+
			`Cycloid server at `+apiclient.MinInlineCredentialsServerVersion+` or later: an older `+
			`release is refused (development builds are not checked)`,
	)
	cmd.MarkFlagFilename(credentialsFileFlag, "json")
	cmd.Flags().StringArray(
		confirmCredentialOverwriteFlag, nil,
		"canonical of an existing credential a pinned cy_cred field may replace the secret of, "+
			"when this component's configuration did not reference it yet. Can be set multiple times",
	)
}

// GetStackformsSecrets reads the secrets of pinned cy_cred fields and the overwrite
// confirmations from the flags added by AddStackFormsCredentialsFlags
func GetStackformsSecrets(cmd *cobra.Command) (apiclient.ComponentSecrets, error) {
	var secrets apiclient.ComponentSecrets

	confirmed, err := cmd.Flags().GetStringArray(confirmCredentialOverwriteFlag)
	if err != nil {
		return secrets, err
	}
	secrets.ConfirmCredentialOverwrite = confirmed

	credentials := map[string]map[string]string{}
	if fromEnv, ok := os.LookupEnv(StackformsCredentialsEnvVarName); ok && fromEnv != "" {
		// Decoded apart, since JSON null would set the map itself to nil
		var decoded map[string]map[string]string
		if err := json.Unmarshal([]byte(fromEnv), &decoded); err != nil {
			return secrets, fmt.Errorf("invalid JSON credentials in %q env var: %w", StackformsCredentialsEnvVarName, credentialsDecodeError(err))
		}
		if err := checkCredentialsEntries(decoded); err != nil {
			return secrets, fmt.Errorf("invalid credentials in %q env var: %w", StackformsCredentialsEnvVarName, err)
		}
		maps.Copy(credentials, decoded)
	}

	filename, err := cmd.Flags().GetString(credentialsFileFlag)
	if err != nil {
		return secrets, err
	}
	if filename != "" {
		fromFile, err := readCredentialsFile(cmd, filename)
		if err != nil {
			return secrets, err
		}
		maps.Copy(credentials, fromFile)
	}

	if len(credentials) > 0 {
		secrets.Credentials = credentials
	}
	return secrets, nil
}

func readCredentialsFile(cmd *cobra.Command, filename string) (map[string]map[string]string, error) {
	var r io.Reader
	if filename == "-" {
		// Stdin can be read once: it cannot carry both the vars and the secrets
		if cmd.Flags().Lookup("json-file") != nil {
			varFiles, err := cmd.Flags().GetStringArray("json-file")
			if err != nil {
				return nil, err
			}
			if slices.Contains(varFiles, "-") {
				return nil, fmt.Errorf("--json-file and --%s cannot both read from stdin", credentialsFileFlag)
			}
		}
		if !common.DetectStdinInput() {
			return nil, fmt.Errorf("stdin looks empty, please fill stdin when using --%s -", credentialsFileFlag)
		}
		r = cmd.InOrStdin()
	} else {
		f, err := os.Open(filename)
		if err != nil {
			return nil, fmt.Errorf("failed to open credentials file at path %q: %w", filename, err)
		}
		defer f.Close()
		r = f
	}

	var credentials map[string]map[string]string
	dec := json.NewDecoder(r)
	if err := dec.Decode(&credentials); err != nil {
		return nil, fmt.Errorf("failed to read the credentials from %q: %w", filename, credentialsDecodeError(err))
	}
	// One JSON object and nothing after it, as the env var is read
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("failed to read the credentials from %q: unexpected data after the JSON object", filename)
	}
	if err := checkCredentialsEntries(credentials); err != nil {
		return nil, fmt.Errorf("failed to read the credentials from %q: %w", filename, err)
	}
	return credentials, nil
}

// checkCredentialsEntries refuses a widget key whose secret is null, which the server would
// report as a secret holding none of the fields it expects
func checkCredentialsEntries(credentials map[string]map[string]string) error {
	for k, v := range credentials {
		if v == nil {
			return fmt.Errorf("the secret of %q is null, it must be an object of the credential's fields", k)
		}
	}
	return nil
}

// credentialsDecodeError keeps the input out of a JSON decode error: a syntax error quotes the
// character it stopped at, which can be part of a secret, so only its offset is reported
func credentialsDecodeError(err error) error {
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return fmt.Errorf("invalid JSON at byte offset %d", syntaxErr.Offset)
	}
	return err
}
