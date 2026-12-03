/*
 * Copyright (C) 2025 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 *
 * author: Edoardo Spadoni <edoardo.spadoni@nethesis.it>
 */

package config

import (
	"fmt"
	"strings"
)

// Config represents the complete configuration structure
type Config struct {
	Metadata          Metadata          `yaml:"metadata" json:"metadata"`
	OrganizationRoles []Role            `yaml:"organization_roles" json:"organization_roles"`
	UserRoles         []Role            `yaml:"user_roles" json:"user_roles"`
	Resources         []Resource        `yaml:"resources" json:"resources"`
	ThirdPartyApps    []Application     `yaml:"third_party_apps,omitempty" json:"third_party_apps,omitempty"`
	SignInExperience  *SignInExperience `yaml:"sign_in_experience,omitempty" json:"sign_in_experience,omitempty"`
	Connectors        *Connectors       `yaml:"connectors,omitempty" json:"connectors,omitempty"`
}

// Metadata contains configuration metadata
type Metadata struct {
	Name        string `yaml:"name" json:"name"`
	Version     string `yaml:"version" json:"version"`
	Description string `yaml:"description" json:"description"`
}

// Role represents a role with permissions
type Role struct {
	ID            string         `yaml:"id" json:"id"`
	Name          string         `yaml:"name" json:"name"`
	Type          string         `yaml:"type" json:"type"`
	Priority      int            `yaml:"priority,omitempty" json:"priority,omitempty"`
	Permissions   []Permission   `yaml:"permissions" json:"permissions"`
	AccessControl *AccessControl `yaml:"access_control,omitempty" json:"access_control,omitempty"` // Access control for role assignment
}

// Permission represents a permission/scope
type Permission struct {
	ID   string `yaml:"id,omitempty" json:"id,omitempty"`
	Name string `yaml:"name,omitempty" json:"name,omitempty"`
}

// Resource represents an API resource with actions
type Resource struct {
	Name    string   `yaml:"name" json:"name"`
	Actions []string `yaml:"actions" json:"actions"`
	// Container is the Logto API resource that hosts this resource's scopes.
	// Logto bills per API resource and not per scope, so several config
	// resources can share one container. Scope names stay "{action}:{name}"
	// regardless of the container, so grouping is invisible to roles and to
	// the backend. Defaults to Name, i.e. one Logto resource per entry.
	Container string `yaml:"container,omitempty" json:"container,omitempty"`
}

// ContainerName returns the Logto API resource hosting this resource's scopes.
func (r Resource) ContainerName() string {
	if r.Container != "" {
		return r.Container
	}
	return r.Name
}

// ResourceContainer is a Logto API resource together with the scopes it hosts.
type ResourceContainer struct {
	Name   string
	Scopes []ResourceScope
}

// ResourceScope is a single permission inside a container.
type ResourceScope struct {
	Name        string
	Description string
}

// GetResourceContainers collapses the configured resources into the distinct
// Logto API resources that must exist, preserving config order. Scope names are
// unaffected by the grouping.
func (c *Config) GetResourceContainers() []ResourceContainer {
	order := make([]string, 0, len(c.Resources))
	byName := make(map[string]*ResourceContainer)

	for _, resource := range c.Resources {
		containerName := resource.ContainerName()
		container, exists := byName[containerName]
		if !exists {
			container = &ResourceContainer{Name: containerName}
			byName[containerName] = container
			order = append(order, containerName)
		}

		for _, action := range resource.Actions {
			container.Scopes = append(container.Scopes, ResourceScope{
				Name:        fmt.Sprintf("%s:%s", action, resource.Name),
				Description: fmt.Sprintf("Permission to %s %s", action, resource.Name),
			})
		}
	}

	containers := make([]ResourceContainer, 0, len(order))
	for _, name := range order {
		containers = append(containers, *byName[name])
	}

	return containers
}

// Application represents a third-party application configuration
type Application struct {
	Name                   string               `yaml:"name" json:"name"`                                                               // FQDN of the application
	Description            string               `yaml:"description" json:"description"`                                                 // Description of the application
	DisplayName            string               `yaml:"display_name" json:"display_name"`                                               // Display name for branding
	LoginURL               string               `yaml:"login_url,omitempty" json:"login_url,omitempty"`                                 // Login URL for OAuth authentication
	InfoURL                string               `yaml:"info_url,omitempty" json:"info_url,omitempty"`                                   // Info URL for getting user data from the application
	Scopes                 []string             `yaml:"scopes,omitempty" json:"scopes,omitempty"`                                       // Custom scopes (optional)
	RedirectUris           []string             `yaml:"redirect_uris,omitempty" json:"redirect_uris,omitempty"`                         // Redirect URIs for OAuth flow
	PostLogoutRedirectUris []string             `yaml:"post_logout_redirect_uris,omitempty" json:"post_logout_redirect_uris,omitempty"` // Post logout redirect URIs
	CorsAllowed            []string             `yaml:"cors_allowed,omitempty" json:"cors_allowed,omitempty"`                           // CORS allowed origins
	AccessControl          *AccessControl       `yaml:"access_control,omitempty" json:"access_control,omitempty"`                       // Access control configuration
	Branding               *ApplicationBranding `yaml:"branding,omitempty" json:"branding,omitempty"`                                   // Icons shown on the consent/sign-in page
}

// ApplicationBranding defines the icons of a third-party application, shown by
// Logto on the sign-in and consent pages. Paths are relative to the config file
// directory, like the sign-in experience assets.
type ApplicationBranding struct {
	LogoPath     string `yaml:"logo_path,omitempty" json:"logo_path,omitempty"`           // Icon for light theme
	LogoDarkPath string `yaml:"logo_dark_path,omitempty" json:"logo_dark_path,omitempty"` // Icon for dark theme
}

// AccessControl defines which roles and organizations can access a third-party application
type AccessControl struct {
	OrganizationIDs   []string `yaml:"organization_ids,omitempty" json:"organization_ids,omitempty"`     // Organization IDs that can access the app
	OrganizationRoles []string `yaml:"organization_roles,omitempty" json:"organization_roles,omitempty"` // Organization roles that can access the app
	UserRoles         []string `yaml:"user_roles,omitempty" json:"user_roles,omitempty"`                 // User roles that can access the app
	// IDPEnforced asks the backend to mirror the organization dimension of this
	// access control into Logto app-level access control: the application then
	// refuses the sign-in of any organization the portal would not offer it to
	// (owner, admitted distributors, resellers/customers whose distributor
	// grants the portal). true = enforce, false = make sure Logto enforces
	// nothing, omitted = leave Logto alone. User roles cannot be enforced this
	// way (Logto combines its rules with OR) and stay a portal-side filter.
	IDPEnforced *bool `yaml:"idp_enforced,omitempty" json:"idp_enforced,omitempty"`
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Metadata.Name == "" {
		return fmt.Errorf("metadata.name is required")
	}

	if c.Metadata.Version == "" {
		return fmt.Errorf("metadata.version is required")
	}

	// Validate organization roles
	orgRoleNames := make(map[string]bool)
	for _, role := range c.OrganizationRoles {
		if err := c.validateRole(role, "organization"); err != nil {
			return fmt.Errorf("organization role validation failed: %w", err)
		}

		if orgRoleNames[role.ID] {
			return fmt.Errorf("duplicate organization role ID: %s", role.ID)
		}
		orgRoleNames[role.ID] = true
	}

	// Validate user roles
	userRoleNames := make(map[string]bool)
	for _, role := range c.UserRoles {
		if err := c.validateRole(role, "user"); err != nil {
			return fmt.Errorf("user role validation failed: %w", err)
		}

		if userRoleNames[role.ID] {
			return fmt.Errorf("duplicate user role ID: %s", role.ID)
		}
		userRoleNames[role.ID] = true
	}

	// Validate resources
	resourceNames := make(map[string]bool)
	for _, resource := range c.Resources {
		if err := c.validateResource(resource); err != nil {
			return fmt.Errorf("resource validation failed: %w", err)
		}

		if resourceNames[resource.Name] {
			return fmt.Errorf("duplicate resource name: %s", resource.Name)
		}
		resourceNames[resource.Name] = true
	}

	// Validate permission references
	if err := c.validatePermissionReferences(); err != nil {
		return fmt.Errorf("permission reference validation failed: %w", err)
	}

	// Validate third-party apps
	appNames := make(map[string]bool)
	for _, app := range c.ThirdPartyApps {
		if err := c.validateApplication(app); err != nil {
			return fmt.Errorf("third-party app validation failed: %w", err)
		}

		if appNames[app.Name] {
			return fmt.Errorf("duplicate third-party app name: %s", app.Name)
		}
		appNames[app.Name] = true
	}

	// Validate the MFA policy before Logto refuses it with a bare 400
	if c.SignInExperience != nil && c.SignInExperience.MFA != nil {
		if err := c.validateSignInMFA(c.SignInExperience.MFA); err != nil {
			return fmt.Errorf("sign-in experience validation failed: %w", err)
		}
	}

	return nil
}

func (c *Config) validateSignInMFA(mfa *SignInMFA) error {
	if !validMFAPolicies[mfa.Policy] {
		return fmt.Errorf("mfa.policy %q is not a Logto MFA policy", mfa.Policy)
	}

	seen := make(map[string]bool)
	verifiers := 0
	for _, factor := range mfa.Factors {
		if !validMFAFactors[factor] {
			return fmt.Errorf("mfa.factors: %q is not a Logto MFA factor", factor)
		}
		if seen[factor] {
			return fmt.Errorf("mfa.factors: duplicate factor %s", factor)
		}
		seen[factor] = true
		if factor != "BackupCode" {
			verifiers++
		}
	}

	// Backup codes only recover a factor the user has already set up
	if seen["BackupCode"] && verifiers == 0 {
		return fmt.Errorf("mfa.factors: BackupCode cannot be the only factor")
	}

	if mandatoryMFAPolicies[mfa.Policy] && verifiers == 0 {
		return fmt.Errorf("mfa.policy %s requires at least one factor the user can verify with", mfa.Policy)
	}

	if td := mfa.TrustedDevice; td != nil && td.Enabled && td.DurationDays <= 0 {
		return fmt.Errorf("mfa.trusted_device.duration_days must be a positive number of days when enabled")
	}

	return nil
}

func (c *Config) validateRole(role Role, roleType string) error {
	if role.ID == "" {
		return fmt.Errorf("role ID is required")
	}

	if role.Name == "" {
		return fmt.Errorf("role name is required for role %s", role.ID)
	}

	if role.Type != "" && role.Type != roleType && role.Type != "user" && role.Type != "org" {
		return fmt.Errorf("invalid role type %s for role %s", role.Type, role.ID)
	}

	if role.Priority < 0 {
		return fmt.Errorf("role priority must be non-negative for role %s", role.ID)
	}

	// Validate permissions
	permissionIDs := make(map[string]bool)
	for _, perm := range role.Permissions {
		if perm.ID == "" {
			return fmt.Errorf("permission ID is required for role %s", role.ID)
		}

		if permissionIDs[perm.ID] {
			return fmt.Errorf("duplicate permission ID %s in role %s", perm.ID, role.ID)
		}
		permissionIDs[perm.ID] = true
	}

	// Validate access control if provided
	if role.AccessControl != nil {
		if err := c.validateAccessControl(*role.AccessControl, role.ID); err != nil {
			return fmt.Errorf("access control validation failed for role %s: %w", role.ID, err)
		}
	}

	return nil
}

func (c *Config) validateResource(resource Resource) error {
	if resource.Name == "" {
		return fmt.Errorf("resource name is required")
	}

	if len(resource.Actions) == 0 {
		return fmt.Errorf("resource %s must have at least one action", resource.Name)
	}

	// Validate actions
	actionMap := make(map[string]bool)
	for _, action := range resource.Actions {
		if action == "" {
			return fmt.Errorf("empty action in resource %s", resource.Name)
		}

		if actionMap[action] {
			return fmt.Errorf("duplicate action %s in resource %s", action, resource.Name)
		}
		actionMap[action] = true
	}

	return nil
}

func (c *Config) validatePermissionReferences() error {
	// Build map of valid permissions from resources
	validPermissions := make(map[string]bool)

	for _, resource := range c.Resources {
		for _, action := range resource.Actions {
			permissionID := fmt.Sprintf("%s:%s", action, resource.Name)
			validPermissions[permissionID] = true
		}
	}

	// Check organization roles
	for _, role := range c.OrganizationRoles {
		for _, perm := range role.Permissions {
			if !validPermissions[perm.ID] && !c.isSystemPermission(perm.ID) {
				return fmt.Errorf("invalid permission reference %s in organization role %s", perm.ID, role.ID)
			}
		}
	}

	// Check user roles
	for _, role := range c.UserRoles {
		for _, perm := range role.Permissions {
			if !validPermissions[perm.ID] && !c.isSystemPermission(perm.ID) {
				return fmt.Errorf("invalid permission reference %s in user role %s", perm.ID, role.ID)
			}
		}
	}

	return nil
}

func (c *Config) isSystemPermission(permissionID string) bool {
	// Allow certain system permissions that might not be defined in resources
	systemPatterns := []string{
		"admin:",
		"manage:",
		"view:",
		"create:",
		"read:",
		"update:",
		"delete:",
		"destroy:",
		"audit:",
		"backup:",
	}

	for _, pattern := range systemPatterns {
		if strings.HasPrefix(permissionID, pattern) {
			return true
		}
	}

	return false
}

func (c *Config) validateApplication(app Application) error {
	if app.Name == "" {
		return fmt.Errorf("application name is required")
	}

	if app.Description == "" {
		return fmt.Errorf("application description is required for app %s", app.Name)
	}

	if app.DisplayName == "" {
		return fmt.Errorf("application display_name is required for app %s", app.Name)
	}

	// Validate scopes if provided
	if len(app.Scopes) > 0 {
		scopeMap := make(map[string]bool)
		for _, scope := range app.Scopes {
			if scope == "" {
				return fmt.Errorf("empty scope in application %s", app.Name)
			}

			if scopeMap[scope] {
				return fmt.Errorf("duplicate scope %s in application %s", scope, app.Name)
			}
			scopeMap[scope] = true
		}
	}

	// Validate access control if provided
	if app.AccessControl != nil {
		if err := c.validateAccessControl(*app.AccessControl, app.Name); err != nil {
			return fmt.Errorf("access control validation failed for app %s: %w", app.Name, err)
		}
	}

	return nil
}

func (c *Config) validateAccessControl(accessControl AccessControl, appName string) error {
	// Build map of valid organization roles
	validOrgRoles := make(map[string]bool)
	for _, role := range c.OrganizationRoles {
		validOrgRoles[role.ID] = true
	}

	// Build map of valid user roles
	validUserRoles := make(map[string]bool)
	for _, role := range c.UserRoles {
		validUserRoles[role.ID] = true
	}

	// Validate organization roles
	for _, roleID := range accessControl.OrganizationRoles {
		if roleID == "" {
			return fmt.Errorf("empty organization role in application %s", appName)
		}
		if !validOrgRoles[roleID] {
			return fmt.Errorf("invalid organization role %s in application %s", roleID, appName)
		}
	}

	// Validate user roles
	for _, roleID := range accessControl.UserRoles {
		if roleID == "" {
			return fmt.Errorf("empty user role in application %s", appName)
		}
		if !validUserRoles[roleID] {
			return fmt.Errorf("invalid user role %s in application %s", roleID, appName)
		}
	}

	// Validate organization IDs
	for _, orgID := range accessControl.OrganizationIDs {
		if orgID == "" {
			return fmt.Errorf("empty organization ID in application %s", appName)
		}
		// Note: We don't validate if organization IDs exist in Logto here
		// as they are external references that will be validated during sync
	}

	return nil
}

// GetDefaultScopes returns the default scopes for third-party applications
func (c *Config) GetDefaultScopes() []string {
	return []string{
		"profile",
		"email",
		"roles",
		"urn:logto:scope:organizations",
		"urn:logto:scope:organization_roles",
	}
}

// GetUserTypeRoles returns only roles with type "user" or empty type
func (c *Config) GetUserTypeRoles(roles []Role) []Role {
	var userRoles []Role
	for _, role := range roles {
		if role.Type == "user" || role.Type == "" {
			userRoles = append(userRoles, role)
		}
	}
	return userRoles
}

// GetOrgTypeRoles returns only roles with type "org" or "organization"
func (c *Config) GetOrgTypeRoles(roles []Role) []Role {
	var orgRoles []Role
	for _, role := range roles {
		if role.Type == "org" || role.Type == "organization" {
			orgRoles = append(orgRoles, role)
		}
	}
	return orgRoles
}

// GetAllPermissions returns all unique permissions from both organization roles and user roles
func (c *Config) GetAllPermissions() map[string]Permission {
	allPermissions := make(map[string]Permission)

	// Get permissions from organization roles
	organizationRoles := c.GetOrgTypeRoles(c.OrganizationRoles)
	for _, role := range organizationRoles {
		for _, permission := range role.Permissions {
			if permission.ID != "" {
				allPermissions[permission.ID] = permission
			}
		}
	}

	// Get permissions from user roles
	userRoles := c.GetUserTypeRoles(c.UserRoles)
	for _, role := range userRoles {
		for _, permission := range role.Permissions {
			if permission.ID != "" {
				allPermissions[permission.ID] = permission
			}
		}
	}

	return allPermissions
}

// SignInExperience represents the sign-in experience configuration
type SignInExperience struct {
	Colors        *SignInColors          `yaml:"colors,omitempty" json:"colors,omitempty"`
	Branding      *SignInBranding        `yaml:"branding,omitempty" json:"branding,omitempty"`
	CustomCSSPath string                 `yaml:"custom_css_path,omitempty" json:"custom_css_path,omitempty"`
	Language      *SignInLanguage        `yaml:"language,omitempty" json:"language,omitempty"`
	SignIn        *SignInMethod          `yaml:"sign_in,omitempty" json:"sign_in,omitempty"`
	SignUp        *SignUpMethod          `yaml:"sign_up,omitempty" json:"sign_up,omitempty"`
	SocialSignIn  map[string]interface{} `yaml:"social_sign_in,omitempty" json:"social_sign_in,omitempty"`
	MFA           *SignInMFA             `yaml:"mfa,omitempty" json:"mfa,omitempty"`
}

// SignInMFA represents the tenant-wide multi-factor policy. Omit the block to
// leave whatever the Logto console holds untouched.
type SignInMFA struct {
	// Policy is one of Logto's MFA policies: Mandatory (every sign-in needs a
	// second factor), UserControlled, PromptOnlyAtSignIn,
	// PromptAtSignInAndSignUp, NoPrompt, PromptAtSignInAndSignUpMandatory,
	// PromptOnlyAtSignInMandatory
	Policy string `yaml:"policy,omitempty" json:"policy,omitempty"`
	// Factors the user can enroll: Totp (authenticator app), WebAuthn
	// (passkey), BackupCode (one-time codes, never alone),
	// EmailVerificationCode, PhoneVerificationCode
	Factors       []string             `yaml:"factors,omitempty" json:"factors,omitempty"`
	TrustedDevice *SignInTrustedDevice `yaml:"trusted_device,omitempty" json:"trusted_device,omitempty"`
}

// SignInTrustedDevice lets a browser skip the second factor for DurationDays
// after a successful MFA verification
type SignInTrustedDevice struct {
	Enabled      bool `yaml:"enabled" json:"enabled"`
	DurationDays int  `yaml:"duration_days,omitempty" json:"duration_days,omitempty"`
}

// Logto's MFA policies and factors, as accepted by PATCH /api/sign-in-exp
var (
	validMFAPolicies = map[string]bool{
		"UserControlled":                   true,
		"Mandatory":                        true,
		"PromptOnlyAtSignIn":               true,
		"PromptAtSignInAndSignUp":          true,
		"NoPrompt":                         true,
		"PromptAtSignInAndSignUpMandatory": true,
		"PromptOnlyAtSignInMandatory":      true,
	}
	mandatoryMFAPolicies = map[string]bool{
		"Mandatory":                        true,
		"PromptAtSignInAndSignUpMandatory": true,
		"PromptOnlyAtSignInMandatory":      true,
	}
	validMFAFactors = map[string]bool{
		"Totp":                  true,
		"WebAuthn":              true,
		"BackupCode":            true,
		"EmailVerificationCode": true,
		"PhoneVerificationCode": true,
	}
)

// SignInColors represents color configuration for sign-in experience
type SignInColors struct {
	PrimaryColor     string `yaml:"primary_color,omitempty" json:"primary_color,omitempty"`
	PrimaryColorDark string `yaml:"primary_color_dark,omitempty" json:"primary_color_dark,omitempty"`
	DarkModeEnabled  bool   `yaml:"dark_mode_enabled,omitempty" json:"dark_mode_enabled,omitempty"`
}

// SignInBranding represents branding assets for sign-in experience
type SignInBranding struct {
	LogoPath        string `yaml:"logo_path,omitempty" json:"logo_path,omitempty"`
	LogoDarkPath    string `yaml:"logo_dark_path,omitempty" json:"logo_dark_path,omitempty"`
	FaviconPath     string `yaml:"favicon_path,omitempty" json:"favicon_path,omitempty"`
	FaviconDarkPath string `yaml:"favicon_dark_path,omitempty" json:"favicon_dark_path,omitempty"`
	BackgroundPath  string `yaml:"background_path,omitempty" json:"background_path,omitempty"`
	// the background of the dark theme, for the {{.BackgroundImageDark}} placeholder of the custom CSS
	BackgroundDarkPath string `yaml:"background_dark_path,omitempty" json:"background_dark_path,omitempty"`
}

// SignInLanguage represents language configuration
type SignInLanguage struct {
	AutoDetect       bool   `yaml:"auto_detect,omitempty" json:"auto_detect,omitempty"`
	FallbackLanguage string `yaml:"fallback_language,omitempty" json:"fallback_language,omitempty"`
}

// SignInMethod represents sign-in method configuration
type SignInMethod struct {
	Methods []SignInMethodItem `yaml:"methods,omitempty" json:"methods,omitempty"`
}

// SignInMethodItem represents a single sign-in method
type SignInMethodItem struct {
	Identifier        string `yaml:"identifier,omitempty" json:"identifier,omitempty"`
	Password          bool   `yaml:"password,omitempty" json:"password,omitempty"`
	VerificationCode  bool   `yaml:"verification_code,omitempty" json:"verification_code,omitempty"`
	IsPasswordPrimary bool   `yaml:"is_password_primary,omitempty" json:"is_password_primary,omitempty"`
}

// SignUpMethod represents sign-up method configuration
type SignUpMethod struct {
	Identifiers          []string `yaml:"identifiers,omitempty" json:"identifiers,omitempty"`
	Password             bool     `yaml:"password,omitempty" json:"password,omitempty"`
	Verify               bool     `yaml:"verify,omitempty" json:"verify,omitempty"`
	SecondaryIdentifiers []string `yaml:"secondary_identifiers,omitempty" json:"secondary_identifiers,omitempty"`
}

// Connectors represents connector configurations
type Connectors struct {
	SMTP *SMTPConnector `yaml:"smtp,omitempty" json:"smtp,omitempty"`
}

// SMTPConnector represents SMTP connector configuration for email sending
type SMTPConnector struct {
	Host              string                `yaml:"host" json:"host"`
	Port              int                   `yaml:"port,omitempty" json:"port,omitempty"`
	Username          string                `yaml:"username" json:"username"`
	Password          string                `yaml:"password" json:"password"`
	FromEmail         string                `yaml:"from_email" json:"from_email"`
	FromName          string                `yaml:"from_name,omitempty" json:"from_name,omitempty"`
	TLS               bool                  `yaml:"tls,omitempty" json:"tls,omitempty"`
	Secure            bool                  `yaml:"secure,omitempty" json:"secure,omitempty"`
	Debug             bool                  `yaml:"debug,omitempty" json:"debug,omitempty"`
	Logger            bool                  `yaml:"logger,omitempty" json:"logger,omitempty"`
	DisableFileAccess bool                  `yaml:"disable_file_access,omitempty" json:"disable_file_access,omitempty"`
	DisableUrlAccess  bool                  `yaml:"disable_url_access,omitempty" json:"disable_url_access,omitempty"`
	TemplateSettings  *SMTPTemplateSettings `yaml:"template_settings,omitempty" json:"template_settings,omitempty"`
	CustomHeaders     map[string]string     `yaml:"custom_headers,omitempty" json:"custom_headers,omitempty"`
}

// SMTPTemplateSettings represents template configuration for SMTP
type SMTPTemplateSettings struct {
	CompanyName  string `yaml:"company_name,omitempty" json:"company_name,omitempty"`
	SupportEmail string `yaml:"support_email,omitempty" json:"support_email,omitempty"`
}

// EmailTemplate represents an email template configuration
type EmailTemplate struct {
	Subject     string `yaml:"subject" json:"subject"`
	Content     string `yaml:"content" json:"content"`
	UsageType   string `yaml:"usage_type" json:"usage_type"`
	ContentType string `yaml:"content_type" json:"content_type"`
}
