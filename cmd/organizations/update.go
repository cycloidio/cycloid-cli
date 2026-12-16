package organizations

import (
	"fmt"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"

	"github.com/cycloidio/cycloid-cli/cmd/apiclient"
	"github.com/cycloidio/cycloid-cli/cmd/common"
	"github.com/cycloidio/cycloid-cli/internal/cyargs"
	"github.com/cycloidio/cycloid-cli/internal/cyout"
	"github.com/cycloidio/cycloid-cli/printer"
)

// This command have been Hidden because it is not compatible with API key login.
// Advanced user still can use it passing a user token in CY_API_KEY env var during a login.
func NewUpdateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Args:  cobra.NoArgs,
		Short: "update an organization",
		Example: `
	# update an organization foo
	cy organization update --org org --name foo

	# allow child organizations to manage OIDC mappings
	cy organization update --org org --name foo --can-children-manage-oidc-mapping=true

	# hide the "out of sync" stack version indicator from the component and project lists
	cy organization update --org org --name foo --hide-stack-version-out-of-sync=true

	# open components pinned to an older tag on the latest released tag of their stack
	cy organization update --org org --name foo --auto-update-component-stack-version=true

	# allow two users to impersonate other users (root organization only)
	cy organization update --org org --name foo --impersonation-emails alice@example.com,bob@example.com

	# clear the impersonation allowlist
	cy organization update --org org --name foo --impersonation-emails ""

	# protect two users from being impersonated; they need not be members of the root
	# organization (root organization only)
	cy organization update --org org --name foo --impersonation-deny-emails carol@example.com,dave@example.com

	# let the members of the root organization team "support" impersonate, except the
	# members of team "admins", who can neither impersonate nor be impersonated
	cy organization update --org org --name foo --impersonation-allow-teams support --impersonation-deny-teams admins

	# reject signup everywhere on the platform unless the email is already invited (root organization only)
	cy organization update --org org --name foo --disable-signup=true

	# let any user create an organization (root organization only)
	cy organization update --org org --name foo --allow-org-creation=true

	# only let git repositories and plugins reach github.com and the corporate GitLab (root organization only)
	cy organization update --org org --name foo --allowed-hosts 'github\.com,gitlab\.corp\.example' --allowed-hosts-scopes git_repositories,plugins

	# allow every host again
	cy organization update --org org --name foo --allowed-hosts ""
`,
		RunE: update,
	}

	cmd.MarkFlagRequired(cyargs.AddOrgNameFlag(cmd))
	cmd.Flags().Bool("can-children-manage-oidc-mapping", true, "Whether child organizations are allowed to manage their own OIDC group mappings")
	cmd.Flags().Bool("hide-stack-version-out-of-sync", false, "Whether the component and project lists hide the indicator shown when a version's commit no longer matches its reference commit")
	cmd.Flags().Bool("auto-update-component-stack-version", false, "Whether opening the configuration of a component pinned to an older tag loads the form of the latest released tag of its stack; the component moves to that version when the form is submitted")
	cmd.Flags().StringSlice("impersonation-emails", nil, "Comma-separated emails of the users allowed to impersonate other users (root organization only). Pass an empty string to clear the list")
	cmd.Flags().StringSlice("impersonation-deny-emails", nil, "Comma-separated emails of the users who cannot be impersonated; every email of a user is matched. It does not stop them from impersonating (root organization only). Pass an empty string to clear the list")
	cmd.Flags().StringSlice("impersonation-allow-teams", nil, "Comma-separated canonicals of root organization teams whose members may impersonate other users (root organization only). Pass an empty string to clear the list")
	cmd.Flags().StringSlice("impersonation-deny-teams", nil, "Comma-separated canonicals of root organization teams whose members can neither impersonate nor be impersonated, even when allowed (root organization only). Pass an empty string to clear the list")
	cmd.Flags().Bool("disable-signup", false, "Reject signup everywhere on the platform (plain email/password, AWS Marketplace, and SSO sign-up) unless the email is already invited to the organization the account is created in; OIDC auto-create is not affected (root organization only)")
	cmd.Flags().Bool("allow-org-creation", false, "Let any user create an organization; when false only users allowed to create children on the root organization can (root organization only)")
	// Not a StringSlice: its CSV split would cut a "{1,3}" quantifier in two
	cmd.Flags().StringArray("allowed-hosts", nil, "Regular expressions of the hosts the platform may reach on behalf of a user, each matched against the whole host (root organization only). Repeat the flag or separate them with new lines or commas; a comma inside {}, [] or () belongs to its expression. Pass an empty string to clear the list, which allows every host")
	cmd.Flags().StringSlice("allowed-hosts-scopes", nil, "Comma-separated features the allowed hosts apply to, among "+strings.Join(allowedHostsScopes, ", ")+" (root organization only). Pass an empty string to clear the list")

	return cmd
}

func update(cmd *cobra.Command, args []string) error {
	api := common.NewAPI()
	m := apiclient.NewAPIClient(api)

	name, err := cyargs.GetOrgName(cmd)
	if err != nil {
		return err
	}

	org, err := cyargs.GetOrg(cmd)
	if err != nil {
		return errors.Wrap(err, "unable get org flag")
	}

	var opts apiclient.UpdateOrganizationOpts
	if cmd.Flags().Changed("can-children-manage-oidc-mapping") {
		v, _ := cmd.Flags().GetBool("can-children-manage-oidc-mapping")
		opts.CanChildrenManageOidcMapping = &v
	}
	if cmd.Flags().Changed("hide-stack-version-out-of-sync") {
		v, _ := cmd.Flags().GetBool("hide-stack-version-out-of-sync")
		opts.HideStackVersionOutOfSync = &v
	}
	if cmd.Flags().Changed("auto-update-component-stack-version") {
		v, _ := cmd.Flags().GetBool("auto-update-component-stack-version")
		opts.AutoUpdateComponentStackVersion = &v
	}
	if cmd.Flags().Changed("impersonation-emails") {
		opts.ImpersonationEmails = stringSliceFlag(cmd, "impersonation-emails")
	}
	if cmd.Flags().Changed("impersonation-deny-emails") {
		opts.ImpersonationDenyEmails = stringSliceFlag(cmd, "impersonation-deny-emails")
	}
	if cmd.Flags().Changed("impersonation-allow-teams") {
		opts.ImpersonationAllowTeams = stringSliceFlag(cmd, "impersonation-allow-teams")
	}
	if cmd.Flags().Changed("impersonation-deny-teams") {
		opts.ImpersonationDenyTeams = stringSliceFlag(cmd, "impersonation-deny-teams")
	}
	if cmd.Flags().Changed("disable-signup") {
		v, _ := cmd.Flags().GetBool("disable-signup")
		opts.DisableSignup = &v
	}
	if cmd.Flags().Changed("allow-org-creation") {
		v, _ := cmd.Flags().GetBool("allow-org-creation")
		opts.AllowOrgCreation = &v
	}
	if cmd.Flags().Changed("allowed-hosts") {
		v, _ := cmd.Flags().GetStringArray("allowed-hosts")
		var hosts []string
		for _, h := range v {
			hosts = append(hosts, splitHosts(h)...)
		}
		opts.AllowedHosts = trimmedNonEmpty(hosts)
	}
	if cmd.Flags().Changed("allowed-hosts-scopes") {
		scopes := stringSliceFlag(cmd, "allowed-hosts-scopes")
		for _, sc := range scopes {
			if !slices.Contains(allowedHostsScopes, sc) {
				return fmt.Errorf("invalid --allowed-hosts-scopes value %q, expected one of: %s", sc, strings.Join(allowedHostsScopes, ", "))
			}
		}
		opts.AllowedHostsScopes = scopes
	}

	o, _, err := m.UpdateOrganization(org, name, opts)
	return cyout.PrintWithOptions(cmd, o, err, "unable to update organization", printer.Options{})
}

// allowedHostsScopes are the values the API accepts for allowed_hosts_scopes (the
// enum of UpdateOrganization in the swagger definitions)
var allowedHostsScopes = []string{
	"git_repositories", "forms_values_ref", "external_backends", "appearance", "plugins", "authentication",
}

// stringSliceFlag reads a list flag, non-nil even when empty: an empty slice clears
// the list. pflag keeps the space after a comma ("a@b.io, c@d.io"), which the API
// pattern rejects
func stringSliceFlag(cmd *cobra.Command, name string) []string {
	v, _ := cmd.Flags().GetStringSlice(name)
	return trimmedNonEmpty(v)
}

// trimmedNonEmpty trims the values and drops the empty ones, never returning nil:
// an empty list clears the setting
func trimmedNonEmpty(v []string) []string {
	out := make([]string, 0, len(v))
	for _, e := range v {
		if e = strings.TrimSpace(e); e != "" {
			out = append(out, e)
		}
	}
	return out
}

// splitHostssplitHosts splits the regular expressions on the new lines, and on the commas that
// are not part of one: a comma inside {}, [] or () (a "{1,3}" quantifier, a "[a,b]"
// class) belongs to its expression. Same rule as the console
func splitHosts(s string) []string {
	var (
		hosts []string
		cur   strings.Builder
		depth int
	)
	for _, r := range s {
		switch r {
		case '{', '[', '(':
			depth++
		case '}', ']', ')':
			depth = max(0, depth-1)
		}
		if r == '\n' || (r == ',' && depth == 0) {
			hosts = append(hosts, cur.String())
			cur.Reset()
			if r == '\n' {
				depth = 0
			}
			continue
		}
		cur.WriteRune(r)
	}
	return append(hosts, cur.String())
}
