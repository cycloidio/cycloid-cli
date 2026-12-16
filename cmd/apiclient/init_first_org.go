package apiclient

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/pkg/errors"

	"github.com/cycloidio/cycloid-cli/gen/models"
	"github.com/cycloidio/cycloid-cli/utils/ptr"
)

// InitFirstOrg will create the first user, org and inject the licence to the
// current console.
// If apiKeyCanonical != nil, will also create an api key admin and add it to a
// credential.
func (m *apiClient) InitFirstOrg(org, userName, fullName, email, password, licence string, apiKeyCanonical *string) (*FirstOrgData, *http.Response, error) {
	originalToken := m.api.Config.Token
	defer func() { m.api.Config.Token = originalToken }()

	_, err := m.UserSignup(userName, email, password, fullName)
	var signupErr *APIResponseError
	if errors.As(err, &signupErr) {
		if signupErr.StatusCode != 409 && err != nil {
			return nil, nil, fmt.Errorf("failed to signup first user: %w", err)
		}
	}

	login, _, err := m.UserLogin(&org, &email, password)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to login with admin user: %w", err)
	}
	token := *login.Token
	m.api.Config.Token = token

	// Organization creation is closed by default (ENG-439): until the root organization exists,
	// the login above issued a token scoped to no organization, so the root-only gate asks for a
	// refresh rather than letting a stale claim through
	err = m.retryOnStaleToken(org, &token, func() error {
		_, _, err := m.CreateOrganization(org)
		return err
	})
	var orgErr *APIResponseError
	if errors.As(err, &orgErr) {
		if orgErr.StatusCode != 409 && err != nil {
			return nil, nil, fmt.Errorf("failed to create first org: %w", err)
		}
	}

	refresh, _, err := m.RefreshToken(&org, nil, token)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to refresh token: %w", err)
	}
	token = *refresh.Token
	m.api.Config.Token = token

	err = m.retryOnStaleToken(org, &token, func() error {
		_, err := m.ActivateLicence(org, licence)
		return err
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to activate Licence: %w", err)
	}

	output := &FirstOrgData{
		Org:      org,
		Username: userName,
		FullName: fullName,
		Email:    email,
		Password: password,
		Token:    token,
	}

	if apiKeyCanonical == nil {
		return output, nil, nil
	}

	refresh, _, err = m.RefreshToken(&org, nil, token)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to refresh token: %w", err)
	}
	token = *refresh.Token
	m.api.Config.Token = token

	var apiKeyToken *string
	err = m.retryOnStaleToken(org, &token, func() error {
		var err error
		apiKeyToken, err = m.provisionAdminAPIKey(org, fullName, apiKeyCanonical)
		return err
	})
	if err != nil {
		return output, nil, err
	}

	output.APIKey = apiKeyToken
	output.CredentialCanonical = apiKeyCanonical
	return output, nil, nil
}

// staleTokenAttempts bounds the runs of one InitFirstOrg step while the API answers 403 "Need to
// refresh token". Every test package runs InitFirstOrg against the same shared org at once, and
// each run changes the admin's roles, so a single refresh can lose the race again
const staleTokenAttempts = 5

// staleTokenBackoff is the wait before the first retry; the n-th retry waits n times as long
var staleTokenBackoff = 250 * time.Millisecond

// retryOnStaleToken runs call and, while it fails with a stale token, refreshes *token (and the
// client's token) and runs it again, staleTokenAttempts runs at most
//
// RefreshToken is passed the token that was just rejected: the rejection is about the claims
// baked into it being stale (authenticate_user.go), not about its signature, and RefreshToken
// re-derives fresh claims from it rather than re-checking the old ones
func (m *apiClient) retryOnStaleToken(org string, token *string, call func() error) error {
	err := call()
	for attempt := 1; attempt < staleTokenAttempts && isStaleTokenErr(err); attempt++ {
		time.Sleep(time.Duration(attempt) * staleTokenBackoff)
		refresh, _, refreshErr := m.RefreshToken(&org, nil, *token)
		if refreshErr != nil {
			return fmt.Errorf("failed to refresh token: %w", refreshErr)
		}
		*token = *refresh.Token
		m.api.Config.Token = *token
		err = call()
	}
	return err
}

// isStaleTokenErr reports whether err is the API's 403 "Need to refresh token"
// response, returned when the org/user state changed after the token was issued
func isStaleTokenErr(err error) bool {
	var apiErr *APIResponseError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden || apiErr.Payload == nil {
		return false
	}
	for _, e := range apiErr.Payload.Errors {
		if e.Code != nil && *e.Code == "UnauthorizedRefreshToken" {
			return true
		}
	}
	return false
}

// provisionAdminAPIKey makes API key creation idempotent: it recreates the key
// only when the stored credential doesn't already match the current api-key
func (m *apiClient) provisionAdminAPIKey(org, fullName string, apiKeyCanonical *string) (*string, error) {
	cred, _, err := m.GetCredential(org, *apiKeyCanonical)
	var credErr *APIResponseError
	if errors.As(err, &credErr) && credErr.StatusCode != 404 {
		return nil, fmt.Errorf("api error: %w", err)
	}

	currentAPIKey, _, err := m.GetAPIKey(org, *apiKeyCanonical)
	var apiErr *APIResponseError
	if errors.As(err, &apiErr) && apiErr.StatusCode != 404 {
		return nil, fmt.Errorf("failed to fetch current apiKey %q: %w", *apiKeyCanonical, err)
	}

	var credAPIKey string
	if cred != nil {
		credAPIKey, _ = cred.Raw.Raw.(map[string]any)["key"].(string)
	}

	if cred != nil && currentAPIKey != nil && strings.HasSuffix(credAPIKey, *currentAPIKey.LastSeven) {
		return &credAPIKey, nil
	}

	if currentAPIKey != nil {
		_, err := m.DeleteAPIKey(org, *apiKeyCanonical)
		if err != nil {
			return nil, fmt.Errorf("failed to remove previous key %q: %w", *apiKeyCanonical, err)
		}
	}

	APIKey, _, err := m.CreateAPIKey(
		org, *apiKeyCanonical, "Initial api key admin", fullName, apiKeyCanonical,
		[]*models.NewRule{
			// The Organization Admin rules: a key can only grant what its creator holds (ENG-540)
			{Action: ptr.Ptr("organization:**"), Effect: ptr.Ptr("allow"), Resources: []string{}},
			{Action: ptr.Ptr("menu:**"), Effect: ptr.Ptr("allow"), Resources: []string{}},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create api-key %q: %w", *apiKeyCanonical, err)
	}

	var credAPIErr *APIResponseError
	_, _, err = m.CreateCredential(org, *apiKeyCanonical, "custom",
		&models.CredentialRaw{Raw: map[string]string{"key": APIKey.Token}},
		"", *apiKeyCanonical, "First Admin API Key.",
	)
	credentialPreexisted := errors.As(err, &credAPIErr) && credAPIErr.StatusCode == 409
	if credentialPreexisted {
		_, _, err = m.UpdateCredential(org, *apiKeyCanonical, "custom",
			&models.CredentialRaw{Raw: map[string]string{"key": APIKey.Token}},
			"", *apiKeyCanonical, "First Admin API Key.",
		)
	}
	if err != nil {
		// Cleanup in case of failure. Only remove the credential when we created it
		// here: on the update branch it pre-existed, and a failed update leaves it
		// unchanged, so deleting it would leave the org worse off than before this call
		defer m.DeleteAPIKey(org, *apiKeyCanonical)
		if !credentialPreexisted {
			defer m.DeleteCredential(org, *apiKeyCanonical)
		}
		return nil, fmt.Errorf("failed to persist api key to credential %q: %w", *apiKeyCanonical, err)
	}

	return &APIKey.Token, nil
}
