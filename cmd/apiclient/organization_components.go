package apiclient

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/cycloidio/cycloid-cli/gen/models"
	"github.com/cycloidio/cycloid-cli/utils/ptr"
)

func (m *apiClient) GetComponentConfig(org, project, env, component, versionTag, versionBranch, versionCommitHash string, versionID uint32) (models.FormVariables, *http.Response, error) {
	var result models.FormVariables

	query, err := m.componentVersionQuery(org, project, env, component, versionTag, versionBranch, versionCommitHash, versionID)
	if err != nil {
		return nil, nil, err
	}

	resp, err := m.GenericRequest(Request{
		Method:       "GET",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components", component, "config"},
		Query:        query,
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// componentVersionQuery resolves a tag, branch or commit selector against the
// component's stack. Without any selector the query stays empty: the API then
// reads the component's own version, which is the version a component command
// means by default (CLI-152)
func (m *apiClient) componentVersionQuery(org, project, env, component, versionTag, versionBranch, versionCommitHash string, versionID uint32) (url.Values, error) {
	query := url.Values{}
	if versionID == 0 && (versionTag != "" || versionBranch != "" || versionCommitHash != "") {
		comp, _, err := m.GetComponent(org, project, env, component)
		if err != nil {
			return nil, fmt.Errorf("failed to get component to resolve stack version: %w", err)
		}
		versionID, _, err = m.resolveStackVersion(org, *comp.ServiceCatalog.Ref, versionTag, versionBranch, versionCommitHash)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve stack version: %w", err)
		}
	}
	if versionID != 0 {
		query.Set("service_catalog_source_version_id", strconv.FormatUint(uint64(versionID), 10))
	}
	return query, nil
}

func (m *apiClient) GetComponent(org, project, env, component string) (*models.Component, *http.Response, error) {
	var result *models.Component
	resp, err := m.GenericRequest(Request{
		Method:       "GET",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components", component},
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// ListComponents lists components for a project environment.
//
// Supported LHS filter attributes: component_canonical, service_catalog_ref,
// service_catalog_source_canonical, environment_canonical, project_canonical,
// component_version_type, component_version_status, component_version_name.
func (m *apiClient) ListComponents(org, project, env string, filters ...LHSFilter) ([]*models.Component, *http.Response, error) {
	var result []*models.Component
	resp, err := m.GenericRequest(Request{
		Method:       "GET",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components"},
		LHSFilters:   filters,
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// newComponentBody is a local body struct used for component upsert.
// It includes service_catalog_source_version_id which the backend still requires
// but which was removed from the generated models.NewComponent.
type newComponentBody struct {
	Canonical                             string                       `json:"canonical,omitempty"`
	CloudProviderCanonical                string                       `json:"cloud_provider_canonical,omitempty"`
	Description                           string                       `json:"description,omitempty"`
	Name                                  *string                      `json:"name"`
	ServiceCatalogRef                     *string                      `json:"service_catalog_ref"`
	ServiceCatalogSourceVersionID         *uint32                      `json:"service_catalog_source_version_id,omitempty"`
	ServiceCatalogSourceVersionCommitHash *string                      `json:"service_catalog_source_version_commit_hash,omitempty"`
	UseCase                               *string                      `json:"use_case,omitempty"`
	Vars                                  models.FormVariables         `json:"vars,omitempty"`
	ConfirmCredentialOverwrite            []string                     `json:"confirm_credential_overwrite,omitempty"`
	Credentials                           map[string]map[string]string `json:"credentials,omitempty"`
}

// ComponentSecrets is what a component save sends beside its StackForms vars for its pinned
// cy_cred fields (widget_config cred_name or cred_name_prefix)
type ComponentSecrets struct {
	// Credentials are the secrets of the pinned fields, keyed by widget key, each mapping the
	// credential's raw field names to their values. The field's value in the vars must still be
	// the credential reference. They are written to that credential during the save
	Credentials map[string]map[string]string

	// ConfirmCredentialOverwrite lists the credential canonicals the save may replace the secret
	// of, for a pinned field whose credential already exists and that this component's saved
	// configuration did not reference
	ConfirmCredentialOverwrite []string
}

// CreateOrUpdateComponent creates or updates a component with the provided configuration,
// including syncing the Concourse pipeline. Uses PUT on the collection endpoint.
func (m *apiClient) CreateOrUpdateComponent(org, project, env, component, description, name, stackRef, versionTag, versionBranch, versionCommitHash, useCase, cloudProvider string, vars models.FormVariables, secrets ComponentSecrets) (*models.Component, *http.Response, error) {
	// A server that predates the field ignores it: the save would succeed and the secrets
	// would silently not be written
	if len(secrets.Credentials) > 0 {
		if err := RequireInlineCredentialsSupport(m); err != nil {
			return nil, nil, err
		}
	}

	versionID, commitHash, err := m.resolveStackVersion(org, stackRef, versionTag, versionBranch, versionCommitHash)
	if err != nil {
		return nil, nil, err
	}
	var useCasePtr *string
	if useCase != "" {
		useCasePtr = ptr.Ptr(useCase)
	}
	body := &newComponentBody{
		Canonical:                             component,
		CloudProviderCanonical:                cloudProvider,
		Description:                           description,
		Name:                                  ptr.Ptr(name),
		ServiceCatalogRef:                     ptr.Ptr(stackRef),
		ServiceCatalogSourceVersionID:         ptr.Ptr(versionID),
		ServiceCatalogSourceVersionCommitHash: ptr.Ptr(commitHash),
		UseCase:                               useCasePtr,
		Vars:                                  vars,
		ConfirmCredentialOverwrite:            secrets.ConfirmCredentialOverwrite,
		Credentials:                           secrets.Credentials,
	}

	var result *models.Component
	resp, err := m.GenericRequest(Request{
		Method:       "PUT",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components"},
		Body:         body,
	}, &result)
	if err != nil {
		return nil, resp, fmt.Errorf("failed to create or update component: %w", err)
	}
	return result, resp, nil
}

func (m *apiClient) MigrateComponent(org, project, env, component, targetProject, targetEnv, newCanonical, newName string) (*models.Component, *http.Response, error) {
	body := models.MigrateComponent{
		DestinationProjectCanonical:     targetProject,
		DestinationEnvironmentCanonical: targetEnv,
		DestinationComponentCanonical:   newCanonical,
		DestinationComponentName:        newName,
	}

	var result *models.Component
	resp, err := m.GenericRequest(Request{
		Method:       "PUT",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components", component, "migrate"},
		Body:         &body,
	}, &result)
	if err != nil {
		return nil, resp, fmt.Errorf("failed to migrate component: %w", err)
	}
	return result, resp, nil
}

func (m *apiClient) DeleteComponent(org, project, env, component string, opts DeleteOptions) (*http.Response, error) {
	req := Request{
		Method:       "DELETE",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components", component},
	}
	if q := opts.Resolve(); q.SkipHooks || q.IgnoreConfigFilesErr {
		req.Query = q
	}
	return m.GenericRequest(req, nil)
}

func (m *apiClient) GetComponentStackConfig(org, project, env, component, useCase, versionTag, versionBranch, versionCommitHash string) (models.ServiceCatalogConfigs, *http.Response, error) {
	query, err := m.componentVersionQuery(org, project, env, component, versionTag, versionBranch, versionCommitHash, 0)
	if err != nil {
		return nil, nil, err
	}
	if useCase != "" {
		query.Set("use_case", useCase)
	}

	var result models.ServiceCatalogConfigs
	resp, err := m.GenericRequest(Request{
		Method:       "GET",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components", component, "stack_config"},
		Query:        query,
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// UpdateComponent updates the name and description of the component, leaving its configuration
// alone, so it works on a component whose configuration is locked
func (m *apiClient) UpdateComponent(org, project, env, component, name, description string) (*models.Component, *http.Response, error) {
	var result *models.Component
	resp, err := m.GenericRequest(Request{
		Method:       "PUT",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components", component},
		Body:         &models.UpdateComponent{Name: &name, Description: description},
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// LockComponent locks the StackForms configuration of the component, with an optional reason
func (m *apiClient) LockComponent(org, project, env, component, reason string) (*models.Component, *http.Response, error) {
	var result *models.Component
	resp, err := m.GenericRequest(Request{
		Method:       "PUT",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components", component, "lock"},
		Body:         &models.LockComponent{Reason: reason},
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// UnlockComponent unlocks the StackForms configuration of the component
func (m *apiClient) UnlockComponent(org, project, env, component string) (*models.Component, *http.Response, error) {
	var result *models.Component
	resp, err := m.GenericRequest(Request{
		Method:       "PUT",
		Organization: &org,
		Route:        []string{"organizations", org, "projects", project, "environments", env, "components", component, "unlock"},
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}
