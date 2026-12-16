package apiclient

import (
	"net/http"
	"net/url"

	"github.com/cycloidio/cycloid-cli/gen/models"
)

func (m *apiClient) CreateOrganization(name string) (*models.Organization, *http.Response, error) {
	body := &models.NewOrganization{
		Name: &name,
	}

	var result *models.Organization
	resp, err := m.GenericRequest(Request{
		Method: "POST",
		Route:  []string{"organizations"},
		Body:   body,
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// UpdateOrganizationOpts holds optional fields for organization update.
type UpdateOrganizationOpts struct {
	CanChildrenManageOidcMapping    *bool
	HideStackVersionOutOfSync       *bool
	AutoUpdateComponentStackVersion *bool
	// ImpersonationEmails nil means "not provided"; an empty non-nil slice clears the list
	ImpersonationEmails []string
	// ImpersonationDenyEmails, ImpersonationAllowTeams and ImpersonationDenyTeams follow the same nil/empty rule
	ImpersonationDenyEmails []string
	ImpersonationAllowTeams []string
	ImpersonationDenyTeams  []string
	DisableSignup           *bool
	AllowOrgCreation        *bool
	// AllowedHosts nil means "not provided"; an empty non-nil slice clears the list
	AllowedHosts []string
	// AllowedHostsScopes nil means "not provided"; an empty non-nil slice clears the list
	AllowedHostsScopes []string
}

func (m *apiClient) UpdateOrganization(can, name string, opts ...UpdateOrganizationOpts) (*models.Organization, *http.Response, error) {
	body := &models.UpdateOrganization{
		Name: &name,
	}

	if len(opts) > 0 && opts[0].CanChildrenManageOidcMapping != nil {
		body.CanChildrenManageOidcMapping = opts[0].CanChildrenManageOidcMapping
	}
	if len(opts) > 0 && opts[0].HideStackVersionOutOfSync != nil {
		body.HideStackVersionOutOfSync = opts[0].HideStackVersionOutOfSync
	}
	if len(opts) > 0 && opts[0].AutoUpdateComponentStackVersion != nil {
		body.AutoUpdateComponentStackVersion = opts[0].AutoUpdateComponentStackVersion
	}
	if len(opts) > 0 && opts[0].ImpersonationEmails != nil {
		body.ImpersonationEmails = opts[0].ImpersonationEmails
	}
	if len(opts) > 0 && opts[0].ImpersonationDenyEmails != nil {
		body.ImpersonationDenyEmails = opts[0].ImpersonationDenyEmails
	}
	if len(opts) > 0 && opts[0].ImpersonationAllowTeams != nil {
		body.ImpersonationAllowTeams = opts[0].ImpersonationAllowTeams
	}
	if len(opts) > 0 && opts[0].ImpersonationDenyTeams != nil {
		body.ImpersonationDenyTeams = opts[0].ImpersonationDenyTeams
	}
	if len(opts) > 0 && opts[0].DisableSignup != nil {
		body.DisableSignup = opts[0].DisableSignup
	}
	if len(opts) > 0 && opts[0].AllowOrgCreation != nil {
		body.AllowOrgCreation = opts[0].AllowOrgCreation
	}
	if len(opts) > 0 && opts[0].AllowedHosts != nil {
		body.AllowedHosts = opts[0].AllowedHosts
	}
	if len(opts) > 0 && opts[0].AllowedHostsScopes != nil {
		body.AllowedHostsScopes = opts[0].AllowedHostsScopes
	}

	var result *models.Organization
	resp, err := m.GenericRequest(Request{
		Method:       "PUT",
		Organization: &can,
		Route:        []string{"organizations", can},
		Body:         body,
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

func (m *apiClient) GetOrganization(org string) (*models.Organization, *http.Response, error) {
	var result *models.Organization
	resp, err := m.GenericRequest(Request{
		Method:       "GET",
		Organization: &org,
		Route:        []string{"organizations", org},
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

func (m *apiClient) ListOrganizationWorkers(org string) ([]*models.Worker, *http.Response, error) {
	var result []*models.Worker
	resp, err := m.GenericRequest(Request{
		Method:       "GET",
		Organization: &org,
		Route:        []string{"organizations", org, "workers"},
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

func (m *apiClient) ListOrganizations() ([]*models.Organization, *http.Response, error) {
	var result []*models.Organization
	resp, err := m.GenericRequest(Request{
		Method: "GET",
		Route:  []string{"organizations"},
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

func (m *apiClient) ListOrganizationChildrens(org string) ([]*models.Organization, *http.Response, error) {
	query := url.Values{"order_by": []string{"organization_canonical:asc"}}

	var result []*models.Organization
	resp, err := m.GenericRequest(Request{
		Method:       "GET",
		Organization: &org,
		Route:        []string{"organizations", org, "children"},
		Query:        query,
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

func (m *apiClient) CreateOrganizationChild(org, childOrg string, childOrgName *string) (*models.Organization, *http.Response, error) {
	if childOrgName == nil {
		childOrgName = &childOrg
	}

	body := &models.NewOrganization{
		Name:      childOrgName,
		Canonical: childOrg,
	}

	var result *models.Organization
	resp, err := m.GenericRequest(Request{
		Method:       "POST",
		Organization: &org,
		Route:        []string{"organizations", org, "children"},
		Body:         body,
	}, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

func (m *apiClient) DeleteOrganization(org string) (*http.Response, error) {
	resp, err := m.GenericRequest(Request{
		Method:       "DELETE",
		Organization: &org,
		Route:        []string{"organizations", org},
	}, nil)
	return resp, err
}
