package components

import (
	"github.com/pkg/errors"
	"github.com/spf13/cobra"

	"github.com/cycloidio/cycloid-cli/cmd/apiclient"
	"github.com/cycloidio/cycloid-cli/cmd/common"
	"github.com/cycloidio/cycloid-cli/internal/cyargs"
	"github.com/cycloidio/cycloid-cli/internal/cyout"
	"github.com/cycloidio/cycloid-cli/printer"
	"github.com/cycloidio/cycloid-cli/gen/models"
	"github.com/cycloidio/cycloid-cli/utils/ptr"
)

func NewUpdateComponentCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Args:  cobra.NoArgs,
		Short: "update an existing component",
		Example: `cy component update -p project -e env -c component -V section.group.var="value-str" -u new-use-case

# Rotate the secret of a pinned cy_cred field: the file wins over CY_STACKFORMS_CREDENTIALS key by key
cy component update -p project -e env -c component -u default \
  -V 'section.group.admin_password="((db-admin.password))"' --credentials-file secrets.json`,
		RunE: updateComponent,
	}

	cyargs.AddCyContext(cmd)
	cyargs.AddNameFlag(cmd)
	cyargs.AddComponentDescriptionFlag(cmd)
	cyargs.AddUseCaseFlag(cmd)
	cyargs.AddStackVersionFlags(cmd)
	cyargs.AddStackFormsInputFlags(cmd)
	cyargs.AddStackFormsCredentialsFlags(cmd)
	cyargs.AddStackRefFlag(cmd)
	cyargs.AddCloudProviderFlag(cmd)

	return cmd
}

func updateComponent(cmd *cobra.Command, args []string) error {
	org, project, env, component, err := cyargs.GetCyContext(cmd)
	if err != nil {
		return err
	}

	name, err := cyargs.GetName(cmd)
	if err != nil {
		return err
	}

	if name == "" {
		// if name is empty, use the canonical
		name = component
	}

	description, err := cyargs.GetComponentDescription(cmd)
	if err != nil {
		return err
	}

	stackRef, err := cyargs.GetStackRef(cmd)
	if err != nil {
		return err
	}

	cloudProvider, err := cyargs.GetCloudProvider(cmd)
	if err != nil {
		return err
	}

	useCase, err := cyargs.GetUseCase(cmd)
	if err != nil {
		return err
	}

	// Read before any API call, so a bad file or env var fails before anything is fetched
	secrets, err := cyargs.GetStackformsSecrets(cmd)
	if err != nil {
		return err
	}

	api := common.NewAPI()
	m := apiclient.NewAPIClient(api)

	currentComponent, _, err := m.GetComponent(org, project, env, component)
	if err != nil {
		return cyout.PrintWithOptions(cmd, nil, err, "failed to update component '"+component+"', cannot get current component", printer.Options{})
	}

	// PROD-907: a locked component refuses the upsert below, which reconfigures it, but it can
	// still be renamed or re-described. With no configuration flag, only those are sent. Secrets
	// (which CY_STACKFORMS_CREDENTIALS alone can carry) are a configuration change: they go
	// through the upsert, which refuses them on a locked component rather than dropping them
	if currentComponent.Lock != nil && !configurationFlagChanged(cmd) && len(secrets.Credentials) == 0 {
		if !cmd.Flags().Changed("name") {
			name = ptr.Value(currentComponent.Name)
		}
		if !cmd.Flags().Changed("description") {
			description = &currentComponent.Description
		}
		updatedComponent, _, err := m.UpdateComponent(org, project, env, component, name, *description)
		return cyout.PrintWithOptions(cmd, updatedComponent, err, "failed to update component '"+component+"'", printer.Options{})
	}

	if stackRef == "" {
		stackRef = *currentComponent.ServiceCatalog.Ref
	}

	if useCase == "" && currentComponent.UseCase == "" {
		return errors.New("cannot determine the use case, please fill it with -(-u)se-case flag")
	} else if useCase == "" {
		useCase = currentComponent.UseCase
	}

	// Resolve stack version: --stack-version (new) or legacy flags; empty = preserve current.
	tag, branch, hash, err := cyargs.ResolveStackVersionArg(cmd, m, org, stackRef)
	if err != nil {
		return errors.Wrap(err, "failed to read stack version flags")
	}

	// Read at the flagged version (target form pre-merged with the current values)
	// or, with no flag, at the component's own version (CLI-152)
	currentConfig := make(models.FormVariables)
	if currentComponent.UseCase != "" {
		currentConfig, _, err = m.GetComponentConfig(org, project, env, component, tag, branch, hash, 0)
		if err != nil {
			return cyout.PrintWithOptions(cmd, nil, err, "failed to update component '"+component+"', cannot get current config.", printer.Options{})
		}
	}

	tag, branch, hash = versionSelector(currentComponent, tag, branch, hash)

	inputs, err := cyargs.GetStackformsVars(cmd, currentConfig)
	if err != nil {
		return err
	}

	// CreateComponent will reconfigure the component if it already exists
	updatedComponent, _, err := m.CreateOrUpdateComponent(org, project, env, component, *description, name, stackRef, tag, branch, hash, useCase, *cloudProvider, inputs, secrets)
	return cyout.PrintWithOptions(cmd, updatedComponent, err, "failed to configure component '"+component+"'", printer.Options{})
}

// configurationFlags are the update flags that change the configuration of the component, as
// opposed to its name and description. --confirm-credential-overwrite is not one: it only matters
// to secrets being sent, which count as a configuration change on their own. Neither is
// --credentials-file: what it holds is, so a file with no secret keeps the rename-only path
var configurationFlags = []string{
	"use-case", "stack-ref", "cloud-provider",
	"stack-version", "stack-tag", "stack-branch", "stack-commit-hash",
	"json-file", "json-vars", "var",
}

func configurationFlagChanged(cmd *cobra.Command) bool {
	for _, name := range configurationFlags {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}

// versionSelector returns the version flags as given or, when none is set, the
// component's pinned version, so an update without a version flag stays on it
// instead of moving to the catalog default (CLI-151)
func versionSelector(c *models.Component, tag, branch, hash string) (string, string, string) {
	if tag != "" || branch != "" || hash != "" || c.Version == nil {
		return tag, branch, hash
	}
	switch ptr.Value(c.Version.Type) {
	case "tag":
		return ptr.Value(c.Version.Name), "", ""
	case "branch":
		return "", ptr.Value(c.Version.Name), ""
	default:
		return "", "", ptr.Value(c.Version.CommitHash)
	}
}
