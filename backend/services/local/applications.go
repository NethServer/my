/*
Copyright (C) 2025 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package local

import (
	"context"
	"fmt"
	"strings"

	"github.com/lib/pq"
	"github.com/nethesis/my/backend/cache"
	"github.com/nethesis/my/backend/database"
	"github.com/nethesis/my/backend/entities"
	"github.com/nethesis/my/backend/logger"
	"github.com/nethesis/my/backend/models"
)

// LocalApplicationsService handles business logic for applications management
type LocalApplicationsService struct {
	repo *entities.LocalApplicationRepository
}

// NewApplicationsService creates a new applications service
func NewApplicationsService() *LocalApplicationsService {
	return &LocalApplicationsService{
		repo: entities.NewLocalApplicationRepository(),
	}
}

// GetApplications retrieves paginated list of applications with filters
func (s *LocalApplicationsService) GetApplications(
	ctx context.Context,
	userOrgRole, userOrgID string,
	page, pageSize int,
	search, sortBy, sortDirection string,
	filterTypes, filterVersions, filterSystemIDs, filterOrgIDs, filterManagedByOrgIDs, filterStatuses []string,
	certifications, userDomains []string,
) ([]*models.Application, int, error) {
	scope, err := s.ApplicationScope(userOrgRole, userOrgID)
	if err != nil {
		return nil, 0, err
	}

	// Only show user-facing applications
	apps, total, err := s.repo.List(
		ctx,
		scope,
		page, pageSize,
		search, sortBy, sortDirection,
		filterTypes, filterVersions, filterSystemIDs, filterOrgIDs, filterManagedByOrgIDs, filterStatuses,
		certifications, userDomains,
		true, // userFacingOnly
	)
	if err != nil {
		return nil, 0, err
	}
	markRestrictedSystems(apps, scope)
	return apps, total, nil
}

// markRestrictedSystems flags the applications the scope reaches only
// through their assignment, so the UI does not link their system, and drops
// what belongs to the hosting system's hierarchy: notes, node label, backup
// and services data.
func markRestrictedSystems(apps []*models.Application, scope *entities.ApplicationScope) {
	if scope == nil {
		return
	}
	reachable := make(map[string]bool, len(scope.SystemIDs))
	for _, id := range scope.SystemIDs {
		reachable[id] = true
	}
	for _, app := range apps {
		restrictSystem(app, !reachable[app.SystemID])
	}
}

func restrictSystem(app *models.Application, restricted bool) {
	app.SystemRestricted = restricted
	if restricted {
		app.Notes = nil
		app.NodeLabel = nil
		app.BackupData = nil
		app.ServicesData = nil
	}
}

// GetApplication retrieves a single application by ID with access validation
func (s *LocalApplicationsService) GetApplication(id, userOrgRole, userOrgID string) (*models.Application, error) {
	app, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	onSystem := s.canAccessSystem(app.SystemID, userOrgRole, userOrgID)
	if !onSystem && !s.sharedWithHierarchy(app, userOrgRole, userOrgID) {
		return nil, fmt.Errorf("access denied: user cannot access this application")
	}
	restrictSystem(app, !onSystem)

	// here, so that every response carrying the application has them: the
	// detail, and the update, assign and unassign results
	app.SetCertification()

	return app, nil
}

// UpdateApplication updates an application's display name, notes, or URL
func (s *LocalApplicationsService) UpdateApplication(id string, req *models.UpdateApplicationRequest, userOrgRole, userOrgID string) error {
	// Validate access
	app, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	// notes are shared with the hosting system's hierarchy: only it writes them
	if !s.canAccessSystem(app.SystemID, userOrgRole, userOrgID) {
		return fmt.Errorf("access denied: user cannot modify this application")
	}

	err = s.repo.Update(id, req)
	if err != nil {
		return err
	}

	logger.Info().
		Str("application_id", id).
		Str("module_id", app.ModuleID).
		Str("user_org_id", userOrgID).
		Msg("Application updated successfully")

	return nil
}

// AssignOrganization assigns an organization to an application
func (s *LocalApplicationsService) AssignOrganization(id string, req *models.AssignApplicationRequest, userOrgRole, userOrgID string) error {
	// Validate access
	app, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if !s.canAccessSystem(app.SystemID, userOrgRole, userOrgID) {
		return fmt.Errorf("access denied: user cannot modify this application")
	}

	// Validate that user can assign to the target organization
	if !s.canAssignToOrganization(userOrgRole, userOrgID, req.OrganizationID) {
		return fmt.Errorf("access denied: user cannot assign application to this organization")
	}

	// Get organization type
	orgType, err := s.getOrganizationType(req.OrganizationID)
	if err != nil {
		return fmt.Errorf("failed to get organization type: %w", err)
	}

	err = s.repo.AssignOrganization(id, req.OrganizationID, orgType)
	if err != nil {
		return err
	}

	cache.GetAppsCache().InvalidateAll()

	logger.Info().
		Str("application_id", id).
		Str("module_id", app.ModuleID).
		Str("organization_id", req.OrganizationID).
		Str("organization_type", orgType).
		Str("assigned_by_org", userOrgID).
		Msg("Application assigned to organization successfully")

	return nil
}

// UnassignOrganization removes organization assignment from an application
func (s *LocalApplicationsService) UnassignOrganization(id, userOrgRole, userOrgID string) error {
	// Validate access
	app, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if !s.canAccessSystem(app.SystemID, userOrgRole, userOrgID) {
		return fmt.Errorf("access denied: user cannot modify this application")
	}

	err = s.repo.UnassignOrganization(id)
	if err != nil {
		return err
	}

	cache.GetAppsCache().InvalidateAll()

	logger.Info().
		Str("application_id", id).
		Str("module_id", app.ModuleID).
		Str("unassigned_by_org", userOrgID).
		Msg("Application unassigned from organization successfully")

	return nil
}

// DeleteApplication soft-deletes an application
func (s *LocalApplicationsService) DeleteApplication(id, userOrgRole, userOrgID string) error {
	// Validate access
	app, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if !s.canAccessSystem(app.SystemID, userOrgRole, userOrgID) {
		return fmt.Errorf("access denied: user cannot delete this application")
	}

	err = s.repo.Delete(id)
	if err != nil {
		return err
	}

	cache.GetAppsCache().InvalidateAll()

	logger.Info().
		Str("application_id", id).
		Str("module_id", app.ModuleID).
		Str("deleted_by_org", userOrgID).
		Msg("Application deleted successfully")

	return nil
}

// GetApplicationTotals returns statistics for applications
func (s *LocalApplicationsService) GetApplicationTotals(userOrgRole, userOrgID string) (*models.ApplicationTotals, error) {
	// Check cache
	ac := cache.GetAppsCache()
	var cached models.ApplicationTotals
	if ac.Get("totals", userOrgRole, userOrgID, &cached) {
		return &cached, nil
	}

	scope, err := s.ApplicationScope(userOrgRole, userOrgID)
	if err != nil {
		return nil, err
	}

	result, err := s.repo.GetTotals(scope, true) // userFacingOnly
	if err != nil {
		return nil, err
	}

	ac.Set("totals", userOrgRole, userOrgID, result)
	return result, nil
}

// GetApplicationTypes returns distinct application types
func (s *LocalApplicationsService) GetApplicationTypes(userOrgRole, userOrgID string) ([]models.ApplicationType, error) {
	ac := cache.GetAppsCache()
	var cached []models.ApplicationType
	if ac.Get("types", userOrgRole, userOrgID, &cached) {
		return cached, nil
	}

	scope, err := s.ApplicationScope(userOrgRole, userOrgID)
	if err != nil {
		return nil, err
	}

	result, err := s.repo.GetDistinctTypes(scope, true, nil)
	if err != nil {
		return nil, err
	}

	ac.Set("types", userOrgRole, userOrgID, result)
	return result, nil
}

// GetApplicationVersions returns distinct application versions grouped by instance_of
func (s *LocalApplicationsService) GetApplicationVersions(userOrgRole, userOrgID string) (map[string]entities.ApplicationVersionGroup, error) {
	ac := cache.GetAppsCache()
	var cached map[string]entities.ApplicationVersionGroup
	if ac.Get("versions", userOrgRole, userOrgID, &cached) {
		return cached, nil
	}

	scope, err := s.ApplicationScope(userOrgRole, userOrgID)
	if err != nil {
		return nil, err
	}

	result, err := s.repo.GetDistinctVersions(scope, true, nil)
	if err != nil {
		return nil, err
	}

	ac.Set("versions", userOrgRole, userOrgID, result)
	return result, nil
}

// GetApplicationTypesWithScope returns distinct types using a pre-computed scope
func (s *LocalApplicationsService) GetApplicationTypesWithScope(scope *entities.ApplicationScope, certifications []string) ([]models.ApplicationType, error) {
	return s.repo.GetDistinctTypes(scope, true, certifications)
}

// GetApplicationVersionsWithScope returns distinct versions using a pre-computed scope
func (s *LocalApplicationsService) GetApplicationVersionsWithScope(scope *entities.ApplicationScope, certifications []string) (map[string]entities.ApplicationVersionGroup, error) {
	return s.repo.GetDistinctVersions(scope, true, certifications)
}

// GetApplicationsTrend returns trend data for applications over a specified period
func (s *LocalApplicationsService) GetApplicationsTrend(userOrgRole, userOrgID string, period int) ([]struct {
	Date  string
	Count int
}, int, int, error) {
	scope, err := s.ApplicationScope(userOrgRole, userOrgID)
	if err != nil {
		return nil, 0, 0, err
	}

	return s.repo.GetTrend(scope, period)
}

// =============================================================================
// PRIVATE HELPER METHODS
// =============================================================================

// ApplicationScope returns the applications the user may see: those on a
// system of their hierarchy and, on the systems that share their
// applications, those assigned to an organization of it. Global roles get
// nil, which applies no filter.
func (s *LocalApplicationsService) ApplicationScope(userOrgRole, userOrgID string) (*entities.ApplicationScope, error) {
	if models.IsGlobalOrgRole(userOrgRole) {
		return nil, nil
	}
	systemIDs, err := s.GetAllowedSystemIDs(userOrgRole, userOrgID)
	if err != nil {
		return nil, fmt.Errorf("failed to get allowed systems: %w", err)
	}
	orgIDs, err := s.GetAllowedOrganizationIDs(userOrgRole, userOrgID)
	if err != nil {
		return nil, fmt.Errorf("failed to get allowed organizations: %w", err)
	}
	return entities.NewApplicationScope(systemIDs, orgIDs), nil
}

// sharedWithHierarchy is the single-application form of the assignment side
// of ApplicationScope: read access only, every write stays on canAccessSystem.
func (s *LocalApplicationsService) sharedWithHierarchy(app *models.Application, userOrgRole, userOrgID string) bool {
	if app.OrganizationID == nil || *app.OrganizationID == "" {
		return false
	}
	var shared bool
	if err := database.DB.QueryRow(`
		SELECT share_applications FROM systems WHERE id = $1 AND deleted_at IS NULL
	`, app.SystemID).Scan(&shared); err != nil || !shared {
		return false
	}
	allowedOrgIDs, err := s.getAllowedOrganizationIDs(userOrgRole, userOrgID)
	if err != nil {
		return false
	}
	for _, id := range allowedOrgIDs {
		if id == *app.OrganizationID {
			return true
		}
	}
	return false
}

// GetAllowedSystemIDs returns list of system IDs the user can access based on hierarchy.
// Results are cached for performance (5-minute TTL).
func (s *LocalApplicationsService) GetAllowedSystemIDs(userOrgRole, userOrgID string) ([]string, error) {
	normalizedRole := strings.ToLower(userOrgRole)

	// Check cache first
	rbac := cache.GetRBACCache()
	if cached, ok := rbac.GetSystemIDs(normalizedRole, userOrgID); ok {
		return cached, nil
	}

	// Get allowed organization IDs based on hierarchy
	allowedOrgIDs, err := s.GetAllowedOrganizationIDs(userOrgRole, userOrgID)
	if err != nil {
		return nil, err
	}

	if len(allowedOrgIDs) == 0 {
		rbac.SetSystemIDs(normalizedRole, userOrgID, []string{})
		return []string{}, nil
	}

	// Filter on the current owning organization (systems.organization_id),
	// not on the creator org (created_by ->> 'organization_id'): a
	// reassigned system must follow the new owner's RBAC scope. Same rule
	// as the systems list in entities/local_systems.go.
	query := `
		SELECT id FROM systems
		WHERE deleted_at IS NULL AND organization_id = ANY($1::text[])
	`

	rows, err := database.DB.Query(query, pq.Array(allowedOrgIDs))
	if err != nil {
		return nil, fmt.Errorf("failed to query systems: %w", err)
	}
	defer func() { _ = rows.Close() }()

	systemIDs := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan system ID: %w", err)
		}
		systemIDs = append(systemIDs, id)
	}

	// Cache result
	rbac.SetSystemIDs(normalizedRole, userOrgID, systemIDs)

	return systemIDs, nil
}

// GetAllowedOrganizationIDs returns list of organization IDs the user can access.
// Results are cached for performance (5-minute TTL).
func (s *LocalApplicationsService) GetAllowedOrganizationIDs(userOrgRole, userOrgID string) ([]string, error) {
	normalizedRole := strings.ToLower(userOrgRole)

	// Check cache first
	rbac := cache.GetRBACCache()
	if cached, ok := rbac.GetOrgIDs(normalizedRole, userOrgID); ok {
		return cached, nil
	}

	allowedOrgIDs, err := s.computeAllowedOrganizationIDs(normalizedRole, userOrgID)
	if err != nil {
		return nil, err
	}

	// Cache result
	rbac.SetOrgIDs(normalizedRole, userOrgID, allowedOrgIDs)

	return allowedOrgIDs, nil
}

// getAllowedOrganizationIDs is a private alias for backward compatibility within the service
func (s *LocalApplicationsService) getAllowedOrganizationIDs(userOrgRole, userOrgID string) ([]string, error) {
	return s.GetAllowedOrganizationIDs(userOrgRole, userOrgID)
}

// computeAllowedOrganizationIDs performs the actual DB queries for allowed org IDs
func (s *LocalApplicationsService) computeAllowedOrganizationIDs(normalizedRole, userOrgID string) ([]string, error) {
	allowedOrgIDs := make([]string, 0)

	switch normalizedRole {
	case "owner":
		// Owner-organization roles can access all organizations - single UNION query
		query := `
			SELECT logto_id FROM distributors WHERE deleted_at IS NULL AND logto_id IS NOT NULL
			UNION ALL
			SELECT logto_id FROM resellers WHERE deleted_at IS NULL AND logto_id IS NOT NULL
			UNION ALL
			SELECT logto_id FROM customers WHERE deleted_at IS NULL AND logto_id IS NOT NULL
		`
		rows, err := database.DB.Query(query)
		if err != nil {
			return nil, fmt.Errorf("failed to query organizations: %w", err)
		}
		defer func() { _ = rows.Close() }()

		for rows.Next() {
			var orgID string
			if err := rows.Scan(&orgID); err != nil {
				return nil, fmt.Errorf("failed to scan org ID: %w", err)
			}
			allowedOrgIDs = append(allowedOrgIDs, orgID)
		}
		// Also include owner's own org ID
		allowedOrgIDs = append(allowedOrgIDs, userOrgID)

	case "distributor":
		// Distributor can access own org and child resellers/customers
		allowedOrgIDs = append(allowedOrgIDs, userOrgID)

		// Get child resellers
		resellerQuery := `
			SELECT logto_id FROM resellers
			WHERE deleted_at IS NULL AND logto_id IS NOT NULL
			AND custom_data->>'createdBy' = $1
		`
		resellerRows, err := database.DB.Query(resellerQuery, userOrgID)
		if err != nil {
			return nil, fmt.Errorf("failed to query resellers: %w", err)
		}
		defer func() { _ = resellerRows.Close() }()

		var resellerIDs []string
		for resellerRows.Next() {
			var resID string
			if err := resellerRows.Scan(&resID); err != nil {
				return nil, fmt.Errorf("failed to scan reseller ID: %w", err)
			}
			resellerIDs = append(resellerIDs, resID)
			allowedOrgIDs = append(allowedOrgIDs, resID)
		}

		// Get child customers (direct and through resellers)
		if len(resellerIDs) > 0 {
			createdByIDs := append([]string{userOrgID}, resellerIDs...)

			customerQuery := `
				SELECT logto_id FROM customers
				WHERE deleted_at IS NULL AND logto_id IS NOT NULL
				AND custom_data->>'createdBy' = ANY($1::text[])
			`

			customerRows, err := database.DB.Query(customerQuery, pq.Array(createdByIDs))
			if err != nil {
				return nil, fmt.Errorf("failed to query customers: %w", err)
			}
			defer func() { _ = customerRows.Close() }()

			for customerRows.Next() {
				var custID string
				if err := customerRows.Scan(&custID); err != nil {
					return nil, fmt.Errorf("failed to scan customer ID: %w", err)
				}
				allowedOrgIDs = append(allowedOrgIDs, custID)
			}
		} else {
			// Only direct customers
			customerQuery := `
				SELECT logto_id FROM customers
				WHERE deleted_at IS NULL AND logto_id IS NOT NULL
				AND custom_data->>'createdBy' = $1
			`
			customerRows, err := database.DB.Query(customerQuery, userOrgID)
			if err != nil {
				return nil, fmt.Errorf("failed to query customers: %w", err)
			}
			defer func() { _ = customerRows.Close() }()

			for customerRows.Next() {
				var custID string
				if err := customerRows.Scan(&custID); err != nil {
					return nil, fmt.Errorf("failed to scan customer ID: %w", err)
				}
				allowedOrgIDs = append(allowedOrgIDs, custID)
			}
		}

	case "reseller":
		// Reseller can access own org and child customers
		allowedOrgIDs = append(allowedOrgIDs, userOrgID)

		customerQuery := `
			SELECT logto_id FROM customers
			WHERE deleted_at IS NULL AND logto_id IS NOT NULL
			AND custom_data->>'createdBy' = $1
		`
		customerRows, err := database.DB.Query(customerQuery, userOrgID)
		if err != nil {
			return nil, fmt.Errorf("failed to query customers: %w", err)
		}
		defer func() { _ = customerRows.Close() }()

		for customerRows.Next() {
			var custID string
			if err := customerRows.Scan(&custID); err != nil {
				return nil, fmt.Errorf("failed to scan customer ID: %w", err)
			}
			allowedOrgIDs = append(allowedOrgIDs, custID)
		}

	case "customer":
		// Customer can only access own org
		allowedOrgIDs = append(allowedOrgIDs, userOrgID)

	default:
		return nil, fmt.Errorf("unknown organization role: %s", normalizedRole)
	}

	return allowedOrgIDs, nil
}

// canAccessSystem checks if user can access a specific system
func (s *LocalApplicationsService) canAccessSystem(systemID, userOrgRole, userOrgID string) bool {
	// Get the system's current owning organization (not the creator org:
	// a reassigned system must follow the new owner's RBAC scope)
	var systemOrgID string
	err := database.DB.QueryRow(`
		SELECT organization_id FROM systems WHERE id = $1 AND deleted_at IS NULL
	`, systemID).Scan(&systemOrgID)
	if err != nil {
		return false
	}

	// Check if the owning org is in user's allowed orgs
	allowedOrgIDs, err := s.getAllowedOrganizationIDs(userOrgRole, userOrgID)
	if err != nil {
		return false
	}

	allowedMap := make(map[string]bool, len(allowedOrgIDs))
	for _, id := range allowedOrgIDs {
		allowedMap[id] = true
	}
	return allowedMap[systemOrgID]
}

// canAssignToOrganization checks if user can assign application to target organization
func (s *LocalApplicationsService) canAssignToOrganization(userOrgRole, userOrgID, targetOrgID string) bool {
	// Get allowed organizations
	allowedOrgIDs, err := s.getAllowedOrganizationIDs(userOrgRole, userOrgID)
	if err != nil {
		return false
	}

	allowedMap := make(map[string]bool, len(allowedOrgIDs))
	for _, id := range allowedOrgIDs {
		allowedMap[id] = true
	}
	return allowedMap[targetOrgID]
}

// getOrganizationType returns the organization type for a given organization ID
func (s *LocalApplicationsService) getOrganizationType(orgID string) (string, error) {
	var orgType string
	err := database.DB.QueryRow(`
		SELECT CASE
			WHEN EXISTS (SELECT 1 FROM distributors WHERE logto_id = $1 AND deleted_at IS NULL) THEN 'distributor'
			WHEN EXISTS (SELECT 1 FROM resellers WHERE logto_id = $1 AND deleted_at IS NULL) THEN 'reseller'
			WHEN EXISTS (SELECT 1 FROM customers WHERE logto_id = $1 AND deleted_at IS NULL) THEN 'customer'
			ELSE 'owner'
		END
	`, orgID).Scan(&orgType)
	if err != nil {
		return "", err
	}
	return orgType, nil
}

// GetApplicationTypeSummary returns applications grouped by type, optionally filtered by organization
func (s *LocalApplicationsService) GetApplicationTypeSummary(userOrgRole, userOrgID, organizationID, systemID string, includeHierarchy bool, page, pageSize int, sortBy, sortDirection string) (*models.ApplicationTypeSummary, error) {
	scope, err := s.ApplicationScope(userOrgRole, userOrgID)
	if err != nil {
		return nil, err
	}

	// A specific system must be in the user's hierarchy; its applications
	// are then all visible, whoever they are assigned to.
	if systemID != "" {
		if scope != nil {
			found := false
			for _, id := range scope.SystemIDs {
				if id == systemID {
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("access denied: system not in user hierarchy")
			}
		}
		scope = entities.NewApplicationScope([]string{systemID}, nil)
	}

	var orgIDsToFilter []string

	if organizationID != "" {
		// Validate that the requested organization is within the user's hierarchy (skip for owner)
		if !models.IsGlobalOrgRole(userOrgRole) {
			allowedOrgIDs, err := s.getAllowedOrganizationIDs(userOrgRole, userOrgID)
			if err != nil {
				return nil, fmt.Errorf("failed to get allowed organizations: %w", err)
			}

			found := false
			for _, id := range allowedOrgIDs {
				if id == organizationID {
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("access denied: organization not in user hierarchy")
			}
		}

		if includeHierarchy {
			// Get the target org + all its children
			childIDs, err := s.getChildOrganizationIDs(organizationID)
			if err != nil {
				return nil, fmt.Errorf("failed to get child organizations: %w", err)
			}

			if models.IsGlobalOrgRole(userOrgRole) {
				// Owner-organization roles can access all children
				orgIDsToFilter = append(orgIDsToFilter, childIDs...)
			} else {
				// Intersect with allowed org IDs for safety
				allowedOrgIDs, _ := s.getAllowedOrganizationIDs(userOrgRole, userOrgID)
				allowedSet := make(map[string]bool, len(allowedOrgIDs))
				for _, id := range allowedOrgIDs {
					allowedSet[id] = true
				}
				for _, id := range childIDs {
					if allowedSet[id] {
						orgIDsToFilter = append(orgIDsToFilter, id)
					}
				}
			}
		} else {
			orgIDsToFilter = []string{organizationID}
		}
	}
	// If organizationID is empty, orgIDsToFilter stays nil -> no org filter, all apps on allowed systems

	return s.repo.GetTypeSummary(scope, orgIDsToFilter, true, page, pageSize, sortBy, sortDirection) // userFacingOnly
}

// getChildOrganizationIDs returns the given org plus all its children in the
// hierarchy (delegates to the shared organization-service expansion).
func (s *LocalApplicationsService) getChildOrganizationIDs(orgID string) ([]string, error) {
	return NewOrganizationService().ExpandOrganizationIDs([]string{orgID})
}
