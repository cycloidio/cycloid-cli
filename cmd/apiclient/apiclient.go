package apiclient

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"time"

	"github.com/cycloidio/cycloid-cli/cmd/common"
	"github.com/cycloidio/cycloid-cli/gen/models"
)

//go:generate go tool mockgen -destination=mock/apiclient.go -package mock github.com/cycloidio/cycloid-cli/cmd/apiclient APIClient

type APIClient interface {
	UserLogin(org, email *string, password string) (*models.UserSession, *http.Response, error)
	UserLoginToOrg(org, email, password string) (*models.UserSession, *http.Response, error)
	UserSignup(username, email, password, fullName string) (*http.Response, error)
	RefreshToken(org, childOrg *string, token string) (*models.UserSession, *http.Response, error)

	GetLicence(org string) (*models.Licence, *http.Response, error)
	ActivateLicence(org, licence string) (*http.Response, error)

	// cycloid
	GetAppVersion() (*models.AppVersion, *http.Response, error)
	GetStatus() (*models.GeneralStatus, *http.Response, error)

	// catalog_repositories
	CreateCatalogRepository(org, name, url, branch, cred, visibility, teamCanonical string) (*models.ServiceCatalogSource, *http.Response, error)
	ListCatalogRepositories(org string, filters ...LHSFilter) ([]*models.ServiceCatalogSource, *http.Response, error)
	GetCatalogRepository(org, catalogRepo string) (*models.ServiceCatalogSource, *http.Response, error)
	DeleteCatalogRepository(org, catalogRepo string) (*http.Response, error)
	UpdateCatalogRepository(org, catalogRepo, name, url, branch, cred string, visibility *string) (*models.ServiceCatalogSource, *http.Response, error)
	RefreshCatalogRepository(org, catalogRepo string) (*models.ServiceCatalogChanges, *http.Response, error)
	RefreshCatalogRepositoryVersions(org, catalogRepo string) ([]*StackVersion, *http.Response, error)

	CreateConfigRepository(org, name, canonical, url, branch, cred string, setDefault bool) (*models.ConfigRepository, *http.Response, error)
	DeleteConfigRepository(org, configRepo string) (*http.Response, error)
	GetConfigRepository(org, configRepo string) (*models.ConfigRepository, *http.Response, error)
	ListConfigRepositories(org string, filters ...LHSFilter) ([]*models.ConfigRepository, *http.Response, error)
	UpdateConfigRepository(org, configRepo, cred, name, url, branch string, setDefault bool) (*models.ConfigRepository, *http.Response, error)

	// stacks (service_catalogs)
	GetStack(org, ref string) (*models.ServiceCatalog, *http.Response, error)
	UpdateStack(org, ref, teamCanonical string, visibility *string) (*models.ServiceCatalog, *http.Response, error)
	ListStacks(org string, filters ...LHSFilter) ([]*models.ServiceCatalog, *http.Response, error)
	ListStackUseCases(org, ref, versionTag, versionBranch, versionCommitHash string, filters ...LHSFilter) ([]*StackUseCase, *http.Response, error)
	ListStackVersions(org, ref string, filters ...LHSFilter) ([]*StackVersion, *http.Response, error)
	ResolveStackVersion(org, ref, stackVersion string) (uint32, string, error)
	ListBlueprints(org string, filters ...LHSFilter) ([]*models.ServiceCatalog, *http.Response, error)
	CreateStackFromBlueprint(org, blueprintRef, name, stack, catalogRepository, useCase string) (*models.ServiceCatalog, *http.Response, error)

	// organization_credentials
	CreateCredential(org, name, credentialType string, rawCred *models.CredentialRaw, path, canonical, description string) (*models.Credential, *http.Response, error)
	UpdateCredential(org, name, credentialType string, rawCred *models.CredentialRaw, path, canonical, description string) (*models.Credential, *http.Response, error)
	DeleteCredential(org, credential string) (*http.Response, error)
	GetCredential(org, credential string) (*models.Credential, *http.Response, error)
	ListCredentials(org, credentialType string, filters ...LHSFilter) ([]*models.CredentialSimple, *http.Response, error)

	// admin
	AdminDeleteUser(org, email string) (*http.Response, error)
	AdminListUsers(org string, filters ...LHSFilter) ([]*models.AdminUser, *http.Response, error)

	// events
	SendEvent(org, eventType, title, message, severity string, tags map[string]string, color string) (*http.Response, error)
	ListEvents(org string, eventType, eventSeverity []string, begin, end uint64) ([]*models.Event, *http.Response, error)

	// external_backends
	DeleteExternalBackend(org string, externalBackend uint32, opts DeleteExternalBackendOptions) (*http.Response, error)
	CreateExternalBackends(org, project, env, purpose, credential string, isDefault bool, externalBackendConfig models.ExternalBackendConfiguration) (*models.ExternalBackend, *http.Response, error)
	ListExternalBackends(org string) ([]*models.ExternalBackend, *http.Response, error)
	GetExternalBackend(org string, externalBackend uint32) (*models.ExternalBackend, *http.Response, error)
	GetRemoteTFExternalBackend(org string) (*models.ExternalBackend, error)
	UpdateExternalBackend(org string, externalBackendID uint32, purpose, credential string, isDefault bool, externalBackendConfig models.ExternalBackendConfiguration) (*models.ExternalBackend, *http.Response, error)

	// organization_member
	DeleteMember(org string, id uint32) (*http.Response, error)
	GetMember(org string, id uint32) (*models.MemberOrg, *http.Response, error)
	InviteMember(org, email, role string) (*models.MemberOrg, *http.Response, error)
	ListMembers(org string, filters ...LHSFilter) ([]*models.MemberOrg, *http.Response, error)
	ListInvites(org string) ([]*models.MemberOrg, *http.Response, error)
	UpdateMember(org string, id uint32, role string) (*models.MemberOrg, *http.Response, error)

	// organization_teams
	ListTeams(org string, teamNameFilter *string, createdAtFilter *uint64, memberIDFilter *uint32, orderBy *TeamOrderByParam, filters ...LHSFilter) ([]*models.Team, *http.Response, error)
	GetTeam(org, team string) (*models.Team, *http.Response, error)
	CreateTeam(org string, name, team, owner *string, roles []string) (*models.Team, *http.Response, error)
	UpdateTeam(org string, name, team, owner *string, roles []string) (*models.Team, *http.Response, error)
	DeleteTeam(org, team string) (*http.Response, error)

	// organization_team_members
	ListTeamMembers(org, team string, filters ...LHSFilter) ([]*models.MemberTeam, *http.Response, error)
	GetTeamMember(org, team string, memberID uint32) (*models.MemberTeam, *http.Response, error)
	AssignMemberToTeam(org, team string, username, email *string) (*models.MemberTeam, *http.Response, error)
	UnAssignMemberFromTeam(org, team string, memberID uint32) (*http.Response, error)

	// organization_oidc — OIDC group->team mappings + per-org reconciliation settings
	ListOIDCGroupMappings(org string, filters ...LHSFilter) ([]*OIDCGroupMapping, *http.Response, error)
	CreateOIDCGroupMapping(org, groupName, teamCanonical string) (*OIDCGroupMapping, *http.Response, error)
	DeleteOIDCGroupMapping(org string, id uint32) (*http.Response, error)
	GetOIDCOrganizationSettings(org string) (*OIDCOrganizationSettings, *http.Response, error)
	UpdateOIDCOrganizationSettings(org string, settings UpdateOIDCOrganizationSettings) (*OIDCOrganizationSettings, *http.Response, error)
	GetOIDCIntegration(org string) (*OIDCIntegration, *http.Response, error)
	UpdateOIDCIntegration(org string, config map[string]interface{}) (*OIDCIntegration, *http.Response, error)

	// organization_nav — per-org sidebar nav ordering
	GetOrgNav(org string) (*NavConfig, *http.Response, error)
	UpdateOrgNav(org string, items []*NavItem) (*NavConfig, *http.Response, error)

	// organizations
	CreateOrganization(name string) (*models.Organization, *http.Response, error)
	UpdateOrganization(org, name string, opts ...UpdateOrganizationOpts) (*models.Organization, *http.Response, error)
	DeleteOrganization(org string) (*http.Response, error)
	GetOrganization(org string) (*models.Organization, *http.Response, error)
	ListOrganizations() ([]*models.Organization, *http.Response, error)
	ListOrganizationWorkers(org string) ([]*models.Worker, *http.Response, error)
	ListOrganizationChildrens(org string) ([]*models.Organization, *http.Response, error)
	CreateOrganizationChild(org, childOrg string, childOrgName *string) (*models.Organization, *http.Response, error)
	CreateOrUpdateSubscription(org string, plan SubscriptionPlan, expiresAt time.Time, membersCount uint64, overwrite bool) (*models.Subscription, *http.Response, error)

	// Organization Forms
	InterpolateFormsConfig(org, env, project, component, serviceCatalogRef, useCase string, inputs models.FormVariables) (*models.ServiceCatalogConfig, *http.Response, error)
	ValidateForm(org string, rawForms []byte) (*models.FormsValidationResult, *http.Response, error)

	// Organization pipelines
	GetOrgPipelines(org string, concoursePipeline, project, env *string, statuses []string) ([]*models.Pipeline, *http.Response, error)

	// Project Pipelines
	GetProjectPipelines(org, project string) ([]*models.Pipeline, *http.Response, error)

	// Environments pipelines
	GetEnvPipelines(org, project, env string) ([]*models.Pipeline, *http.Response, error)

	// Component pipelines
	PausePipeline(org, project, env, component, pipelineName string) (*http.Response, error)
	UnpausePipeline(org, project, env, component, pipelineName string) (*http.Response, error)
	DiffPipeline(org, project, env, component, pipelineName, yamlPipeline, yamlVariables string, checkCredentials bool) (*models.PipelineDiffs, *http.Response, error)
	CreatePipeline(org, project, env, pipeline, component, yamlPipeline, yamlVariables string, checkCredentials bool) (*models.Pipeline, *http.Response, error)
	RenamePipeline(org, project, env, component, pipeline, newName string) (*http.Response, error)
	SyncedPipeline(org, project, env, component, pipeline string) (*models.PipelineStatus, *http.Response, error)
	GetPipeline(org, project, env, component, pipeline string) (*models.Pipeline, *http.Response, error)
	UpdatePipeline(org, project, env, component, pipelineName, yamlPipeline, yamlVariables string, checkCredentials bool) (*models.Pipeline, *http.Response, error)
	DeletePipeline(org, project, env, component, pipeline string) (*http.Response, error)

	// Component pipelines jobs
	GetJobs(org, project, env, component, pipeline string) ([]*models.Job, *http.Response, error)
	GetJob(org, project, env, component, pipeline, job string) (*models.Job, *http.Response, error)
	PauseJob(org, project, env, component, pipeline, job string) (*http.Response, error)
	UnPauseJob(org, project, env, component, pipeline, job string) (*http.Response, error)
	ClearTaskCache(org, project, env, component, pipeline, job, step string) (*models.ClearTaskCache, *http.Response, error)

	// Component pipelines jobs build
	GetBuilds(org, project, env, component, pipeline, job string) ([]*models.Build, *http.Response, error)
	CreateBuild(org, project, env, component, pipeline, job string) (*models.Build, *http.Response, error)
	GetBuild(org, project, env, component, pipeline, job, buildID string) (*models.Build, *http.Response, error)
	RerunBuild(org, project, env, component, pipeline, job, buildID string) (*models.Build, *http.Response, error)
	AbortBuild(org, project, env, component, pipeline, job, buildID string) (*http.Response, error)
	GetBuildEvents(org, project, env, component, pipeline, buildID string) (*string, *http.Response, error)
	OpenBuildEventsStream(ctx context.Context, org, project, env, component, pipeline, buildID, lastEventID string) (io.ReadCloser, *http.Response, error)
	GetBuildPlan(org, project, env, component, pipeline, job, buildID string) (*models.PublicPlan, *http.Response, error)
	GetBuildPreparation(org, project, env, component, pipeline, job, buildID string) (*models.Preparation, *http.Response, error)
	GetBuildResources(org, project, env, component, pipeline, job, buildID string) (*models.BuildInputsOutputs, *http.Response, error)

	// Project
	CreateProject(org, projectName, project, description, configRepository, owner, team, color, icon string) (*models.Project, *http.Response, error)
	UpdateProject(org, projectName, project, description, configRepository, owner, team, color, icon, cloudProvider string) (*models.Project, *http.Response, error)
	DeleteProject(org, project string, opts DeleteOptions) (*http.Response, error)
	GetProject(org, project string) (*models.Project, *http.Response, error)
	ListProjects(org string, filters ...LHSFilter) ([]*models.Project, *http.Response, error)
	ListProjectEnvs(org, project string, filters ...LHSFilter) ([]*models.ProjectEnvironment, *http.Response, error)

	// Env (org-scoped)
	ListOrgEnvs(org string, filters ...LHSFilter) ([]*models.Environment, *http.Response, error)
	GetOrgEnv(org, env string) (*models.Environment, *http.Response, error)
	CreateOrgEnv(org string, body *models.NewEnvironment) (*models.Environment, *http.Response, error)
	UpdateOrgEnv(org, env string, body *models.UpdateEnvironment) (*models.Environment, *http.Response, error)
	DeleteOrgEnv(org, env string) (*http.Response, error)
	LinkEnvToProject(org, project, env string) (*http.Response, error)
	UnlinkEnvFromProject(org, project, env string, opts DeleteOptions) (*http.Response, error)

	// Cloud accounts
	ListCloudAccounts(org string) ([]*models.CloudAccountDetail, *http.Response, error)
	GetCloudAccount(org, canonical string) (*models.CloudAccountDetail, *http.Response, error)
	CreateCloudAccount(org string, body *models.NewCloudAccount) (*models.CloudAccount, *http.Response, error)
	CreateCloudAccountWithCredentials(org string, body *models.NewCloudAccountWithCredentials) (*models.CloudAccount, *http.Response, error)
	UpdateCloudAccount(org, canonical string, body *models.UpdateCloudAccount) (*models.CloudAccount, *http.Response, error)
	DeleteCloudAccount(org, canonical string) (*http.Response, error)

	// Environment types
	ListEnvironmentTypes(org string) ([]*models.EnvironmentType, *http.Response, error)
	GetEnvironmentType(org, canonical string) (*models.EnvironmentType, *http.Response, error)
	CreateEnvironmentType(org string, body *models.NewEnvironmentType) (*models.EnvironmentType, *http.Response, error)
	UpdateEnvironmentType(org, canonical string, body *models.UpdateEnvironmentType) (*models.EnvironmentType, *http.Response, error)
	DeleteEnvironmentType(org, canonical string) (*http.Response, error)
	SetEnvironmentTypeLabelSelector(org, canonical string, body *models.LabelSelector) (*models.EnvironmentType, *http.Response, error)
	DeleteEnvironmentTypeLabelSelector(org, canonical string) (*http.Response, error)

	// Component
	CreateOrUpdateComponent(org, project, env, component, description, name, stackRef, versionTag, versionBranch, versionCommitHash, useCase, cloudProvider string, vars models.FormVariables, secrets ComponentSecrets) (*models.Component, *http.Response, error)
	ListComponents(org, project, env string, filters ...LHSFilter) ([]*models.Component, *http.Response, error)
	GetComponent(org, project, env, component string) (*models.Component, *http.Response, error)
	MigrateComponent(org, project, env, component, targetProject, targetEnv, newCanonical, newName string) (*models.Component, *http.Response, error)
	DeleteComponent(org, project, env, component string, opts DeleteOptions) (*http.Response, error)
	UpdateComponent(org, project, env, component, name, description string) (*models.Component, *http.Response, error)
	LockComponent(org, project, env, component, reason string) (*models.Component, *http.Response, error)
	UnlockComponent(org, project, env, component string) (*models.Component, *http.Response, error)
	GetComponentConfig(org, project, env, component, versionTag, versionBranch, versionCommitHash string, versionID uint32) (models.FormVariables, *http.Response, error)
	GetComponentStackConfig(org, project, env, component, useCase, versionTag, versionBranch, versionCommitHash string) (models.ServiceCatalogConfigs, *http.Response, error)

	DeleteRole(org, role string) (*http.Response, error)
	GetRole(org, role string) (*models.Role, *http.Response, error)
	ListRoles(org string, filters ...LHSFilter) ([]*models.Role, *http.Response, error)
	CreateRole(org string, name, canonical, description *string, rules []*models.NewRule) (*models.NewRole, *http.Response, error)
	UpdateRole(org, roleCanonical string, name, canonical, description *string, rules []*models.NewRule) (*models.Role, *http.Response, error)

	// inventory
	ListInventoryResources(org string, filters ...LHSFilter) ([]*models.InventoryResource, *http.Response, error)
	ListInventoryOutputs(org string, filters ...LHSFilter) ([]*InventoryOutput, *http.Response, error)
	CreateInventoryResource(org string, body *models.NewInventoryResource) (*models.InventoryResource, *http.Response, error)
	DeleteInventoryResource(org string, id uint32) (*http.Response, error)

	// ApiKeys
	ListAPIKeys(org string, filters ...LHSFilter) ([]*models.APIKey, *http.Response, error)
	GetAPIKey(org, canonical string) (*models.APIKey, *http.Response, error)
	CreateAPIKey(org, canonical, description, owner string, name *string, rules []*models.NewRule) (*models.APIKey, *http.Response, error)
	DeleteAPIKey(org, canonical string) (*http.Response, error)

	// organization_plugin_managers
	ListPluginManagers(org string) ([]*models.PluginManager, *http.Response, error)
	GetPluginManager(org string, id uint32) (*models.PluginManager, *http.Response, error)
	CreatePluginManager(org, name, url string, autoRegister bool) (*models.PluginManager, *http.Response, error)
	UpdatePluginManager(org string, id uint32, inviteStatus string) (*models.PluginManager, *http.Response, error)
	DeletePluginManager(org string, id uint32) (*http.Response, error)

	// organization_plugins (installs)
	ListPlugins(org string) ([]*models.Plugin, *http.Response, error)
	GetPlugin(org string, id uint32) (*models.Plugin, *http.Response, error)
	UpdatePlugin(org string, id, versionID uint32, config map[string]string) (*models.PluginInstall, *http.Response, error)
	DeletePlugin(org string, id uint32) (*http.Response, error)
	ListPluginLogs(org string, id uint32) (*models.PluginLogs, *http.Response, error)
	RefreshPluginInstallStatus(org string, id uint32) (*models.PluginInstall, *http.Response, error)

	// organization_plugin_registries
	ListPluginRegistries(org string) ([]*models.PluginRegistry, *http.Response, error)
	GetPluginRegistry(org string, id uint32) (*models.PluginRegistry, *http.Response, error)
	CreatePluginRegistry(org, name, url string) (*models.PluginRegistry, *http.Response, error)
	UpdatePluginRegistry(org string, id uint32, name string) (*models.PluginRegistry, *http.Response, error)
	DeletePluginRegistry(org string, id uint32) (*http.Response, error)

	// organization_plugin_registries — plugins
	ListRegistryPlugins(org string, registryID uint32) ([]*models.Plugin, *http.Response, error)
	GetRegistryPlugin(org string, registryID, pluginID uint32) (*models.Plugin, *http.Response, error)
	CreateRegistryPlugin(org string, registryID uint32, name string) (*models.Plugin, *http.Response, error)
	UpdateRegistryPlugin(org string, registryID, pluginID uint32, name string) (*models.Plugin, *http.Response, error)
	DeleteRegistryPlugin(org string, registryID, pluginID uint32) (*http.Response, error)

	// organization_plugin_registries — versions
	ListPluginVersions(org string, registryID, pluginID uint32) ([]*models.PluginVersion, *http.Response, error)
	GetPluginVersion(org string, registryID, pluginID, versionID uint32) (*models.PluginVersion, *http.Response, error)
	CreatePluginVersion(org string, registryID, pluginID uint32, url string) (*models.PluginVersion, *http.Response, error)
	DeletePluginVersion(org string, registryID, pluginID, versionID uint32) (*http.Response, error)
	InstallPluginVersion(org string, registryID, pluginID, versionID uint32, configuration map[string]string) (*models.PluginInstall, *http.Response, error)
	RetryPluginVersion(org string, registryID, pluginID, versionID uint32) (*http.Response, error)
	ListPluginVersionLogs(org string, registryID, pluginID, versionID uint32) ([]*models.PluginVersionLog, *http.Response, error)

	// component plugins
	ListComponentPlugins(org, project, env, component string) ([]*models.Plugin, *http.Response, error)
	SetComponentPluginRelation(org, project, env, component string, pluginInstallID uint32, enabled bool) (*models.PluginRelation, *http.Response, error)

	// org plugin widgets
	ListPluginWidgets(org, placement string) ([]*models.PluginWidget, *http.Response, error)
	QueryPluginWidget(org string, widgetID uint32) (*models.PluginWidgetData, *http.Response, error)

	// component plugin widgets
	ListComponentPluginWidgets(org, project, env, component string) ([]*models.PluginWidget, *http.Response, error)
	QueryComponentPluginWidget(org, project, env, component string, widgetID uint32) (*models.PluginWidgetData, *http.Response, error)

	// plugin install sharing
	GetPluginInstallSharing(org string, pluginInstallID uint32) (*models.PluginInstallSharing, *http.Response, error)
	SetPluginInstallSharing(org string, pluginInstallID uint32, visibility, mode string, organizations []string, widgetsEnabled *bool) (*http.Response, error)

	// plugin widget views
	ListPluginWidgetViews(org string, pluginInstallID uint32) ([]*models.PluginWidgetView, *http.Response, error)
	UpdatePluginWidgetView(org string, widgetViewID uint32, enabled bool, urlSlug string) (*http.Response, error)

	// CostEstimation will consume the backend API endpoint for cost estimation
	CostEstimation(org string, plan []byte) (*models.CostEstimationResult, *http.Response, error)

	// Extra actions out of the api
	InitFirstOrg(org, userName, fullName, email, password, licence string, apiKeyCanonical *string) (*FirstOrgData, *http.Response, error)

	// Generic request for un-implemented routes
	GenericRequest(req Request, response any) (*http.Response, error)
}

type FirstOrgData struct {
	Org                 string
	Username            string
	FullName            string
	Email               string
	Password            string
	Token               string
	APIKey              *string
	CredentialCanonical *string
}

type apiClient struct {
	api           *common.APIClient
	GenericClient http.Client
}

func NewAPIClient(api *common.APIClient) APIClient {
	client := http.DefaultClient
	client.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: api.Config.Insecure,
		},
	}
	return &apiClient{
		api:           api,
		GenericClient: *client,
	}
}
