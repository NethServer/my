/*
 * Copyright (C) 2025 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 *
 * author: Edoardo Spadoni <edoardo.spadoni@nethesis.it>
 */

package local

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/nethesis/my/backend/cache"
	"github.com/nethesis/my/backend/database"
	"github.com/nethesis/my/backend/entities"
	"github.com/nethesis/my/backend/helpers"
	"github.com/nethesis/my/backend/logger"
	"github.com/nethesis/my/backend/models"
	"github.com/nethesis/my/backend/services/alerting"
	"github.com/nethesis/my/backend/services/logto"
	"github.com/nethesis/my/backend/storage"
)

// LocalSystemsService handles business logic for systems management
type LocalSystemsService struct {
	logtoClient *logto.LogtoManagementClient
}

// NewSystemsService creates a new systems service
func NewSystemsService() *LocalSystemsService {
	return &LocalSystemsService{
		logtoClient: logto.NewManagementClient(),
	}
}

// =============================================================================
// PUBLIC METHODS
// =============================================================================

// CreateSystem creates a new system with automatic secret generation
func (s *LocalSystemsService) CreateSystem(request *models.CreateSystemRequest, creatorInfo *models.SystemCreator, userOrgRole, userOrgID string) (*models.System, error) {
	// Validate organization access: user can only create systems for organizations they can manage
	if canCreate, reason := s.CanCreateSystemForOrganization(userOrgRole, userOrgID, request.OrganizationID); !canCreate {
		return nil, fmt.Errorf("access denied: %s", reason)
	}

	// Generate unique system ID
	systemID := uuid.New().String()

	// Generate system key (NETH-XXXX-XXXX format)
	systemKey, err := s.generateSystemKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate system key: %w", err)
	}

	// Generate system secret token in format: my_<public>.<secret>
	fullToken, publicPart, secretPart, err := s.generateSystemSecretToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate system secret token: %w", err)
	}

	// Hash the secret part using SHA256 (fast, negligible memory)
	hashedSecretSHA256, err := helpers.HashSystemSecretSHA256(secretPart)
	if err != nil {
		return nil, fmt.Errorf("failed to hash system secret: %w", err)
	}

	now := time.Now()

	// Honor the created_at override (validated by the handler: owner/distributor
	// only, not in the future); default to the API call time.
	createdAt := now
	if request.CreatedAt != nil {
		createdAt = *request.CreatedAt
	}

	// Convert custom_data to JSON for storage
	customDataJSON, err := json.Marshal(request.CustomData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal custom_data: %w", err)
	}

	// Convert created_by to JSON for storage
	createdByJSON, err := json.Marshal(creatorInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal created_by: %w", err)
	}

	// Insert system into database (type starts as NULL, status defaults to 'unknown' until first inventory)
	query := `
		INSERT INTO systems (id, name, type, status, system_key, system_secret_public, system_secret_sha256, organization_id, custom_data, notes, created_at, updated_at, created_by, registered_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err = database.DB.Exec(query, systemID, request.Name, nil, "unknown", systemKey, publicPart, hashedSecretSHA256, request.OrganizationID,
		customDataJSON, request.Notes, createdAt, now, createdByJSON, request.RegisteredAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create system: %w", err)
	}

	// The RBAC cache's allowed-system lists were computed before this row
	// existed; without invalidation the new system gets 403 on applications
	// endpoints until the cache TTL expires.
	cache.GetRBACCache().InvalidateAll()

	// Fetch organization info (name and type)
	organization := s.getOrganizationInfo(request.OrganizationID)

	// Create system object (type is nil until first inventory, status defaults to 'unknown')
	system := &models.System{
		ID:           systemID,
		Name:         request.Name,
		Type:         nil,
		Status:       "unknown",
		SystemKey:    systemKey,
		Organization: organization,
		// FQDN, IPv4Address, IPv6Address, Version will be populated by collect service
		CustomData:   request.CustomData,
		SystemSecret: fullToken, // Return full token only during creation (my_<public>.<secret>)
		Notes:        request.Notes,
		CreatedAt:    createdAt,
		UpdatedAt:    now,
		RegisteredAt: request.RegisteredAt,
		CreatedBy:    *creatorInfo,
	}

	logger.Info().
		Str("system_id", systemID).
		Str("system_name", system.Name).
		Str("organization_id", request.OrganizationID).
		Str("created_by_user", creatorInfo.UserID).
		Str("created_by_org", creatorInfo.OrganizationID).
		Msg("System created successfully")

	return system, nil
}

// GetSystemsByOrganization retrieves systems filtered by organization access
func (s *LocalSystemsService) GetSystemsByOrganization(userID string, userOrgRole, userRole string) ([]*models.System, error) {
	query := `
		SELECT s.id, s.name, s.type, s.status, s.fqdn, s.ipv4_address, s.ipv6_address, s.version,
		       s.system_key, s.organization_id, s.custom_data, s.notes, s.created_at, s.updated_at, s.created_by, s.registered_at, s.unregistered_at, s.suspended_at, s.suspended_by_org_id, h.last_heartbeat, s.last_inventory_at,
		       COALESCE(d.name, r.name, c.name, 'Owner') as organization_name,
		       CASE
		           WHEN d.logto_id IS NOT NULL THEN 'distributor'
		           WHEN r.logto_id IS NOT NULL THEN 'reseller'
		           WHEN c.logto_id IS NOT NULL THEN 'customer'
		           ELSE 'owner'
		       END as organization_type,
		       COALESCE(d.id::text, r.id::text, c.id::text, '') as organization_db_id
		FROM systems s
		LEFT JOIN system_heartbeats h ON s.id = h.system_id
		LEFT JOIN distributors d ON (s.organization_id = d.logto_id OR s.organization_id = d.id::text) AND d.deleted_at IS NULL
		LEFT JOIN resellers r ON (s.organization_id = r.logto_id OR s.organization_id = r.id::text) AND r.deleted_at IS NULL
		LEFT JOIN customers c ON (s.organization_id = c.logto_id OR s.organization_id = c.id::text) AND c.deleted_at IS NULL
		WHERE s.deleted_at IS NULL
		ORDER BY s.created_at DESC
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query systems: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var systems []*models.System
	for rows.Next() {
		system := &models.System{}
		var customDataJSON []byte
		var createdByJSON []byte
		var fqdn, ipv4Address, ipv6Address, version sql.NullString
		var registeredAt, unregisteredAt, suspendedAt, lastHeartbeat, lastInventory sql.NullTime
		var suspendedByOrgID sql.NullString
		var organizationName, organizationType, organizationDBID sql.NullString

		err := rows.Scan(
			&system.ID, &system.Name, &system.Type, &system.Status, &fqdn,
			&ipv4Address, &ipv6Address, &version, &system.SystemKey, &system.Organization.LogtoID,
			&customDataJSON, &system.Notes, &system.CreatedAt, &system.UpdatedAt, &createdByJSON, &registeredAt, &unregisteredAt, &suspendedAt, &suspendedByOrgID, &lastHeartbeat, &lastInventory,
			&organizationName, &organizationType, &organizationDBID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan system: %w", err)
		}

		// Convert NullString to string
		system.FQDN = fqdn.String
		system.IPv4Address = ipv4Address.String
		system.IPv6Address = ipv6Address.String
		system.Version = version.String
		system.Organization.ID = organizationDBID.String
		system.Organization.Name = organizationName.String
		system.Organization.Type = organizationType.String

		// Convert registered_at
		if registeredAt.Valid {
			system.RegisteredAt = &registeredAt.Time
		}

		if unregisteredAt.Valid {
			system.UnregisteredAt = &unregisteredAt.Time
		}

		// Convert suspended_at
		if suspendedAt.Valid {
			system.SuspendedAt = &suspendedAt.Time
		}
		if suspendedByOrgID.Valid {
			system.SuspendedByOrgID = &suspendedByOrgID.String
		}

		// Parse custom_data JSON
		if len(customDataJSON) > 0 {
			if err := json.Unmarshal(customDataJSON, &system.CustomData); err != nil {
				logger.Warn().Err(err).Str("system_id", system.ID).Msg("Failed to parse system custom_data")
				system.CustomData = make(map[string]string)
			}
		} else {
			system.CustomData = make(map[string]string)
		}

		// Parse created_by JSON
		if len(createdByJSON) > 0 {
			if err := json.Unmarshal(createdByJSON, &system.CreatedBy); err != nil {
				logger.Warn().Err(err).Str("system_id", system.ID).Msg("Failed to parse created_by")
			}
		}

		// Set heartbeat and inventory timestamps
		if lastHeartbeat.Valid {
			system.LastHeartbeat = &lastHeartbeat.Time
		}
		if lastInventory.Valid {
			system.LastInventory = &lastInventory.Time
		}

		// Apply unified status (deleted > suspended > DB status)
		s.applyUnifiedStatus(system)

		// Hide system_key if system is not registered yet
		if system.RegisteredAt == nil {
			system.SystemKey = ""
		}

		systems = append(systems, system)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating systems: %w", err)
	}

	logger.Debug().
		Str("user_id", userID).
		Int("count", len(systems)).
		Msg("Retrieved systems for user")

	return systems, nil
}

// GetSystemsByOrganizationPaginated retrieves systems filtered by organization with pagination, search, sorting and RBAC
func (s *LocalSystemsService) GetSystemsByOrganizationPaginated(ctx context.Context, userID, userOrgID, userOrgRole string, page, pageSize int, search, sortBy, sortDirection string, filters models.SystemListFilters) ([]*models.System, int, error) {
	// Owner can access all systems - pass nil to skip RBAC filtering in query
	var allowedOrgIDs []string
	if !models.IsGlobalOrgRole(userOrgRole) {
		userService := NewUserService()
		var err error
		allowedOrgIDs, err = userService.GetHierarchicalOrganizationIDs(strings.ToLower(userOrgRole), userOrgID)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to get hierarchical organization IDs: %w", err)
		}
	}

	// Use repository layer for pagination, search, sorting and filters
	systemRepo := entities.NewLocalSystemRepository()
	systems, totalCount, err := systemRepo.ListByCreatedByOrganizations(ctx, allowedOrgIDs, page, pageSize, search, sortBy, sortDirection, filters)
	if err != nil {
		return nil, 0, err
	}

	for _, system := range systems {
		// Hide system_key for systems that are not registered yet
		if system.RegisteredAt == nil {
			system.SystemKey = ""
		}
		// Apply unified status (deleted > suspended > DB status)
		s.applyUnifiedStatus(system)
	}

	return systems, totalCount, nil
}

// GetSystem retrieves a specific system with RBAC validation
func (s *LocalSystemsService) GetSystem(systemID, userOrgRole, userOrgID string) (*models.System, error) {
	// Get the system first
	systemRepo := entities.NewLocalSystemRepository()
	system, err := systemRepo.GetByID(systemID)
	if err != nil {
		return nil, err
	}

	// Validate hierarchical access
	if canAccess, reason := s.CanAccessSystem(system, userOrgRole, userOrgID); !canAccess {
		return nil, fmt.Errorf("access denied: %s", reason)
	}

	// Apply unified status (deleted > suspended > DB status)
	s.applyUnifiedStatus(system)

	// Hide system_key if system is not registered yet
	if system.RegisteredAt == nil {
		system.SystemKey = ""
	}

	logger.Debug().
		Str("system_id", systemID).
		Str("status", system.Status).
		Msg("Retrieved system by ID")

	return system, nil
}

// GetSystemIncludingDeleted is like GetSystem but also returns a system that
// has already been soft-deleted. It is used by the destroy flow so a backup
// purge can resolve the (org_id, system_key) tuple even for a row whose
// deleted_at is set — GetSystem would otherwise return "system not found"
// and the purge would be silently skipped, leaving ciphertext in the bucket.
func (s *LocalSystemsService) GetSystemIncludingDeleted(systemID, userOrgRole, userOrgID string) (*models.System, error) {
	systemRepo := entities.NewLocalSystemRepository()
	system, err := systemRepo.GetByIDIncludingDeleted(systemID)
	if err != nil {
		return nil, err
	}

	if canAccess, reason := s.CanAccessSystem(system, userOrgRole, userOrgID); !canAccess {
		return nil, fmt.Errorf("access denied: %s", reason)
	}

	return system, nil
}

// UpdateSystemRequestContext carries the actor metadata used by the audit log
// (cross-org transfer events) and ties a reassignment back to the originating
// HTTP request. Pass an empty struct from non-HTTP code paths.
type UpdateSystemRequestContext struct {
	ActorIP   string
	UserAgent string
}

// UpdateSystem updates an existing system with access validation. When the
// caller changes organization_id the function also runs the cross-org
// migration of system-scoped resources (backups, silences, alert history,
// app assignments) under a Redis advisory lock that serialises concurrent
// PUTs against the same system, and writes an immutable audit row.
func (s *LocalSystemsService) UpdateSystem(systemID string, request *models.UpdateSystemRequest, userID, userOrgID, userOrgRole string, reqCtx UpdateSystemRequestContext) (*models.System, error) {
	// Get the system first to check permissions
	system, err := s.GetSystem(systemID, userOrgRole, userOrgID)
	if err != nil {
		return nil, err
	}

	// Validate update permissions on the current owning org
	if canUpdate, reason := s.CanUpdateSystem(system, userOrgRole, userOrgID); !canUpdate {
		return nil, fmt.Errorf("access denied: %s", reason)
	}

	// Update system fields
	now := time.Now()

	if request.Name != "" {
		system.Name = request.Name
	}
	// Note: Type and SystemKey are not modifiable via update API
	// Validate organization_id change if provided
	previousOrg := system.Organization
	previousOrgID := previousOrg.LogtoID
	var transferPlan *models.SystemTransferPlan
	orgChanging := request.OrganizationID != "" && request.OrganizationID != previousOrgID
	if orgChanging {
		// Cross-org migration touches per-system resources (S3 backup prefix,
		// Mimir silences, alert_history reassignment) that are all keyed by
		// system_key. GetSystem strips system_key for unregistered systems, so
		// running the migration on one would leave those internal calls with
		// an empty key and silently no-op them. In production this can't
		// happen because unregistered systems don't accumulate any of those
		// resources, but we fail fast to keep the contract explicit.
		if system.RegisteredAt == nil {
			return nil, fmt.Errorf("cannot reassign organization: system must be registered before its organization can be changed")
		}
		// Validate user can assign system to the new organization
		if canCreate, reason := s.CanCreateSystemForOrganization(userOrgRole, userOrgID, request.OrganizationID); !canCreate {
			return nil, fmt.Errorf("access denied for organization change: %s", reason)
		}
		// Update organization with new info
		system.Organization = s.getOrganizationInfo(request.OrganizationID)
	}
	// FQDN, IPv4Address, IPv6Address are managed by collect service, not via API updates
	if request.CustomData != nil {
		system.CustomData = request.CustomData
	}
	// Update notes if provided (empty string clears notes)
	if request.Notes != "" || request.Notes == "" {
		system.Notes = request.Notes
	}
	if request.UIURL != nil {
		uiURL, err := models.NormalizeUIURL(*request.UIURL, system.Type, system.FQDN)
		if err != nil {
			return nil, err
		}
		system.UIURL = uiURL
	}
	sharingBefore := system.ShareApplications
	if request.ShareApplications != nil {
		system.ShareApplications = *request.ShareApplications
	}
	// the choice belongs to whoever managed the system: the new organization makes its own
	if orgChanging {
		system.ShareApplications = false
	}

	system.UpdatedAt = now

	// Convert custom_data to JSON for storage
	customDataJSON, err := json.Marshal(system.CustomData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal custom_data: %w", err)
	}

	// Take a Redis-backed advisory lock for the entire reassignment block.
	// Without it, two concurrent PUTs with different target orgs would both
	// pass validation, both copy the donor prefix to their respective
	// destinations, and only one's UPDATE would commit — leaving live
	// ciphertext under the losing destination's prefix where it is readable
	// by that org's admin (a real cross-tenant data leak). Failure to
	// acquire the lock returns 409.
	if orgChanging {
		release, err := cache.AcquireSystemReassignLock(context.Background(), systemID, 5*time.Minute)
		if err != nil {
			return nil, err
		}
		defer release()

		// Planned under the lock, so a concurrent move cannot change what
		// this one stops.
		transferPlan, err = s.planSystemTransfer(systemID, previousOrg, system.Organization, userOrgRole, userOrgID)
		if err != nil {
			return nil, err
		}
	}

	// Copy backups onto the destination organization's S3 prefix BEFORE the
	// authoritative organization_id flip. Backup reads on `my` resolve the
	// prefix from the system's current organization, so the new owner must
	// see its objects from the moment the row updates. CopyObject is
	// idempotent: a partial run can be retried without producing duplicates.
	// A failure here aborts the reassignment so the source prefix stays
	// authoritative and the admin can retry safely.
	var backupsCopied int
	if orgChanging {
		ctx := context.Background()
		copied, err := storage.CopyBackupPrefix(ctx, previousOrgID, system.Organization.LogtoID, system.SystemKey)
		if err != nil {
			return nil, fmt.Errorf("failed to migrate system backups across organizations: %w", err)
		}
		backupsCopied = copied
	}

	// Update system in database (FQDN and IP addresses are managed by collect service)
	// Note: type and system_key are not modifiable
	query := `
		UPDATE systems
		SET name = $2, organization_id = $3, custom_data = $4, notes = $5, updated_at = $6, ui_url = $7, share_applications = $8
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err = database.DB.Exec(query, systemID, system.Name, system.Organization.LogtoID, customDataJSON, system.Notes, now, system.UIURL, system.ShareApplications)
	if err != nil {
		return nil, fmt.Errorf("failed to update system: %w", err)
	}
	if system.ShareApplications != sharingBefore {
		cache.GetAppsCache().InvalidateAll()
	}

	// A reassigned system belongs to a different RBAC subtree: drop the
	// cached allowed-system lists so both donor and recipient hierarchies
	// see the change immediately.
	if orgChanging {
		cache.GetRBACCache().InvalidateAll()
	}

	// After the row has flipped, drop the source-org backups, prune silences
	// targeting this system in the donor tenant, follow alert history into
	// the new tenant, and clear app-to-org assignments scoped to the donor's
	// RBAC hierarchy. Each step is best-effort and tracked with a counter
	// for the audit row.
	var backupsDeleted, silencesCleared, historyRows, appsUnassigned int
	if orgChanging {
		ctx := context.Background()
		if deleted, err := storage.DeleteBackupPrefix(ctx, previousOrgID, system.SystemKey); err != nil {
			logger.Warn().Err(err).
				Str("system_id", systemID).
				Str("system_key", system.SystemKey).
				Str("previous_org_id", previousOrgID).
				Msg("source-org backup cleanup failed after reassignment; orphan objects left under donor prefix")
		} else {
			backupsDeleted = deleted
		}
		// Both org-usage counters in Redis are now stale: the donor lost
		// `backupsDeleted` bytes and the recipient gained `backupsCopied`
		// bytes, but neither was incrementally updated by collect (collect
		// only sees the appliance's own writes). Drop both keys so the next
		// quota check on either side recomputes from S3.
		cache.InvalidateOrgBackupUsage(ctx, previousOrgID)
		cache.InvalidateOrgBackupUsage(ctx, system.Organization.LogtoID)
		// A customer's alerts live in its manager's tenant.
		fromTenant, toTenant := previousOrgID, system.Organization.LogtoID
		if t, err := alerting.TenantForOrg(previousOrgID); err == nil {
			fromTenant = t
		}
		if t, err := alerting.TenantForOrg(system.Organization.LogtoID); err == nil {
			toTenant = t
		}
		cleared, err := alerting.CleanupSystemSilences(fromTenant, system.SystemKey)
		if err != nil {
			logger.Warn().Err(err).
				Str("system_id", systemID).
				Str("system_key", system.SystemKey).
				Str("tenant", fromTenant).
				Msg("source-org silence cleanup failed after reassignment; donor-tenant silences will expire naturally")
		}
		silencesCleared = cleared
		// Mute what the system leaves firing under the old organization, and
		// lift the mute an earlier move out of the new one may have left.
		if err := alerting.SilenceSystemHandover(fromTenant, previousOrgID, system.SystemKey); err != nil {
			logger.Warn().Err(err).
				Str("system_id", systemID).
				Str("system_key", system.SystemKey).
				Str("tenant", fromTenant).
				Msg("failed to silence the system's alerts under the organization it left")
		}
		if _, err := alerting.ClearSystemHandover(toTenant, system.Organization.LogtoID, system.SystemKey); err != nil {
			logger.Warn().Err(err).
				Str("system_id", systemID).
				Str("system_key", system.SystemKey).
				Str("tenant", toTenant).
				Msg("failed to clear the handover silence under the system's new organization")
		}
		// Move alert_history rows to the new organization so the new owner
		// sees the system's full history and the donor — which no longer
		// owns the system — loses visibility along with the row.
		alertHistoryRepo := entities.NewLocalAlertHistoryRepository()
		if rows, err := alertHistoryRepo.ReassignSystemAlertHistory(system.SystemKey, previousOrgID, system.Organization.LogtoID); err != nil {
			logger.Warn().Err(err).
				Str("system_id", systemID).
				Str("system_key", system.SystemKey).
				Str("previous_org_id", previousOrgID).
				Msg("alert history reassignment failed after org change; rows remain attributed to donor and will be invisible to the new owner")
		} else {
			historyRows = int(rows)
		}
		// Strip organization assignments from every application that lives on
		// this system: the donor's RBAC scope is gone; the new owner may sit
		// in a different hierarchy where the previously chosen org has no
		// meaning. The apps themselves (system_id FK, inventory data) stay
		// with the system.
		appsRepo := entities.NewLocalApplicationRepository()
		if rows, err := appsRepo.UnassignAllForSystem(systemID); err != nil {
			logger.Warn().Err(err).
				Str("system_id", systemID).
				Str("previous_org_id", previousOrgID).
				Msg("failed to clear app organization assignments after org change; apps remain assigned to the donor's hierarchy")
		} else {
			appsUnassigned = int(rows)
			cache.GetAppsCache().InvalidateAll()
		}

		// Add-ons bought by a side that no longer manages the system stay
		// valid until they expire, then are not renewed.
		renewalsStopped, err := entities.NewLocalSystemEntitlementRepository().StopRenewals(transferPlan.StoppingEntitlements(), models.EntitlementRenewalStoppedSystemTransferred)
		if err != nil {
			logger.Error().Err(err).
				Str("system_id", systemID).
				Str("previous_org_id", previousOrgID).
				Msg("failed to stop add-on renewals after org change")
		} else if renewalsStopped > 0 {
			logger.Info().
				Str("system_id", systemID).
				Str("previous_org_id", previousOrgID).
				Int("renewals_stopped", renewalsStopped).
				Msg("add-on renewals stopped after org change")
		}

		// Append the immutable audit row last, so a forensic query has both
		// the actor identity and the outcome counters in a single record.
		// Failure to write the audit row degrades to a warning: the system
		// is already authoritatively owned by the new organization, refusing
		// the request now would be misleading. The structured logger keeps
		// a fallback trace.
		auditRepo := entities.NewLocalSystemOrgTransfersRepository()
		auditRow := &entities.SystemOrgTransfer{
			SystemID:              systemID,
			SystemKey:             system.SystemKey,
			FromOrgID:             previousOrgID,
			ToOrgID:               system.Organization.LogtoID,
			ActorUserID:           sql.NullString{String: userID, Valid: userID != ""},
			ActorOrganizationID:   sql.NullString{String: userOrgID, Valid: userOrgID != ""},
			ActorIP:               sql.NullString{String: reqCtx.ActorIP, Valid: reqCtx.ActorIP != ""},
			UserAgent:             sql.NullString{String: reqCtx.UserAgent, Valid: reqCtx.UserAgent != ""},
			BackupsCopied:         backupsCopied,
			BackupsDeleted:        backupsDeleted,
			SilencesCleared:       silencesCleared,
			HistoryRowsReassigned: historyRows,
			AppsUnassigned:        appsUnassigned,
		}
		if _, err := auditRepo.Insert(auditRow); err != nil {
			logger.Warn().Err(err).
				Str("system_id", systemID).
				Str("from_org_id", previousOrgID).
				Str("to_org_id", system.Organization.LogtoID).
				Msg("failed to record cross-org transfer audit row")
		}

		// Recipient scopes naming this system are rendered into the tenant
		// that holds it: refresh both the donor and the receiving tenant.
		alerting.ProvisionDefaultConfigAsync(previousOrgID, "system", systemID)
		alerting.ProvisionDefaultConfigAsync(system.Organization.LogtoID, "system", systemID)
	}

	logger.Info().
		Str("system_id", systemID).
		Str("updated_by", userID).
		Bool("org_changed", orgChanging).
		Msg("System updated successfully")

	return system, nil
}

// DeleteSystem deletes a system with access validation
func (s *LocalSystemsService) DeleteSystem(systemID, userID, userOrgID, userOrgRole string) error {
	// Get the system first to check permissions
	system, err := s.GetSystem(systemID, userOrgRole, userOrgID)
	if err != nil {
		return err
	}

	// Validate delete permissions based on created_by
	if canDelete, reason := s.CanDeleteSystem(system, userOrgRole, userOrgID); !canDelete {
		return fmt.Errorf("access denied: %s", reason)
	}

	// Soft delete system from database (set deleted_at timestamp and status to 'deleted')
	query := `UPDATE systems SET deleted_at = NOW(), updated_at = NOW(), status = 'deleted' WHERE id = $1 AND deleted_at IS NULL`

	result, err := database.DB.Exec(query, systemID)
	if err != nil {
		return fmt.Errorf("failed to delete system: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("system not found")
	}

	cache.InvalidateSystemAuth(context.Background(), system.SystemKey)
	// Deleted systems leave the allowed-system lists (deleted_at IS NULL filter)
	cache.GetRBACCache().InvalidateAll()
	// Their applications leave the cached totals too (reads filter on live systems)
	cache.GetAppsCache().InvalidateAll()
	// Drop the system from any recipient scope route of its tenant
	alerting.ProvisionDefaultConfigAsync(system.Organization.LogtoID, "system", systemID)

	logger.Info().
		Str("system_id", systemID).
		Str("deleted_by", userID).
		Msg("System deleted successfully")

	return nil
}

// RestoreSystem restores a soft-deleted system
func (s *LocalSystemsService) RestoreSystem(systemID, userID, userOrgID, userOrgRole string) error {
	// First, check if system exists and is deleted (query without deleted_at filter)
	query := `
		SELECT s.id, s.name, s.type, s.status, s.fqdn, s.ipv4_address, s.ipv6_address, s.version,
		       s.system_key, s.organization_id, s.custom_data, s.notes, s.created_at, s.updated_at, s.created_by, s.registered_at, s.deleted_at,
		       COALESCE(d.name, r.name, c.name, 'Owner') as organization_name,
		       CASE
		           WHEN d.logto_id IS NOT NULL THEN 'distributor'
		           WHEN r.logto_id IS NOT NULL THEN 'reseller'
		           WHEN c.logto_id IS NOT NULL THEN 'customer'
		           ELSE 'owner'
		       END as organization_type,
		       COALESCE(d.id::text, r.id::text, c.id::text, '') as organization_db_id
		FROM systems s
		LEFT JOIN distributors d ON (s.organization_id = d.logto_id OR s.organization_id = d.id::text) AND d.deleted_at IS NULL
		LEFT JOIN resellers r ON (s.organization_id = r.logto_id OR s.organization_id = r.id::text) AND r.deleted_at IS NULL
		LEFT JOIN customers c ON (s.organization_id = c.logto_id OR s.organization_id = c.id::text) AND c.deleted_at IS NULL
		WHERE s.id = $1
	`

	system := &models.System{}
	var customDataJSON []byte
	var createdByJSON []byte
	var fqdn, ipv4Address, ipv6Address, version sql.NullString
	var registeredAt, deletedAt sql.NullTime
	var organizationName, organizationType, organizationDBID sql.NullString
	var systemType sql.NullString

	err := database.DB.QueryRow(query, systemID).Scan(
		&system.ID, &system.Name, &systemType, &system.Status, &fqdn,
		&ipv4Address, &ipv6Address, &version, &system.SystemKey, &system.Organization.LogtoID,
		&customDataJSON, &system.Notes, &system.CreatedAt, &system.UpdatedAt, &createdByJSON, &registeredAt, &deletedAt,
		&organizationName, &organizationType, &organizationDBID,
	)

	if err == sql.ErrNoRows {
		return fmt.Errorf("system not found")
	}
	if err != nil {
		return fmt.Errorf("failed to query system: %w", err)
	}

	// Check if system is actually deleted
	if !deletedAt.Valid {
		return fmt.Errorf("system is not deleted")
	}

	// Convert nullable fields
	if systemType.Valid {
		system.Type = &systemType.String
	}
	system.FQDN = fqdn.String
	system.IPv4Address = ipv4Address.String
	system.IPv6Address = ipv6Address.String
	system.Version = version.String
	system.Organization.ID = organizationDBID.String
	system.Organization.Name = organizationName.String
	system.Organization.Type = organizationType.String

	// Convert registered_at
	if registeredAt.Valid {
		system.RegisteredAt = &registeredAt.Time
	}

	// Parse created_by JSON
	if err := json.Unmarshal(createdByJSON, &system.CreatedBy); err != nil {
		return fmt.Errorf("failed to parse created_by: %w", err)
	}

	// Parse custom_data JSON
	if customDataJSON != nil {
		if err := json.Unmarshal(customDataJSON, &system.CustomData); err != nil {
			return fmt.Errorf("failed to parse custom_data: %w", err)
		}
	}

	// Validate delete permissions based on created_by
	// Use same permission check as delete - if user could delete it, they can restore it
	if canDelete, reason := s.CanDeleteSystem(system, userOrgRole, userOrgID); !canDelete {
		return fmt.Errorf("access denied: %s", reason)
	}

	// entities.RestoredSystemStatus explains the status a restored system gets.
	restoreQuery := `
		UPDATE systems
		SET deleted_at = NULL,
		    updated_at = NOW(),
		    status = ` + entities.RestoredSystemStatus + `
		WHERE id = $1 AND deleted_at IS NOT NULL`

	result, err := database.DB.Exec(restoreQuery, systemID)
	if err != nil {
		return fmt.Errorf("failed to restore system: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("system not found or already restored")
	}

	// The restored system must re-enter the cached allowed-system lists
	cache.GetRBACCache().InvalidateAll()
	cache.GetAppsCache().InvalidateAll()
	// Recipient scopes naming the system must route its alerts again
	alerting.ProvisionDefaultConfigAsync(system.Organization.LogtoID, "system", systemID)

	logger.Info().
		Str("system_id", systemID).
		Str("restored_by", userID).
		Msg("System restored successfully")

	return nil
}

// DestroySystem permanently deletes a system from the database
func (s *LocalSystemsService) DestroySystem(systemID, userID, userOrgID, userOrgRole string) error {
	// Query system including deleted (same pattern as RestoreSystem)
	query := `
		SELECT s.id, s.name, s.type, s.status, s.fqdn, s.ipv4_address, s.ipv6_address, s.version,
		       s.system_key, s.organization_id, s.custom_data, s.notes, s.created_at, s.updated_at, s.created_by, s.registered_at, s.deleted_at,
		       COALESCE(d.name, r.name, c.name, 'Owner') as organization_name,
		       CASE
		           WHEN d.logto_id IS NOT NULL THEN 'distributor'
		           WHEN r.logto_id IS NOT NULL THEN 'reseller'
		           WHEN c.logto_id IS NOT NULL THEN 'customer'
		           ELSE 'owner'
		       END as organization_type,
		       COALESCE(d.id::text, r.id::text, c.id::text, '') as organization_db_id
		FROM systems s
		LEFT JOIN distributors d ON (s.organization_id = d.logto_id OR s.organization_id = d.id::text) AND d.deleted_at IS NULL
		LEFT JOIN resellers r ON (s.organization_id = r.logto_id OR s.organization_id = r.id::text) AND r.deleted_at IS NULL
		LEFT JOIN customers c ON (s.organization_id = c.logto_id OR s.organization_id = c.id::text) AND c.deleted_at IS NULL
		WHERE s.id = $1
	`

	system := &models.System{}
	var customDataJSON []byte
	var createdByJSON []byte
	var fqdn, ipv4Address, ipv6Address, version sql.NullString
	var registeredAt, deletedAt sql.NullTime
	var organizationName, organizationType, organizationDBID sql.NullString
	var systemType sql.NullString

	err := database.DB.QueryRow(query, systemID).Scan(
		&system.ID, &system.Name, &systemType, &system.Status, &fqdn,
		&ipv4Address, &ipv6Address, &version, &system.SystemKey, &system.Organization.LogtoID,
		&customDataJSON, &system.Notes, &system.CreatedAt, &system.UpdatedAt, &createdByJSON, &registeredAt, &deletedAt,
		&organizationName, &organizationType, &organizationDBID,
	)

	if err == sql.ErrNoRows {
		return fmt.Errorf("system not found")
	}
	if err != nil {
		return fmt.Errorf("failed to query system: %w", err)
	}

	// Parse created_by JSON for permission check
	if err := json.Unmarshal(createdByJSON, &system.CreatedBy); err != nil {
		return fmt.Errorf("failed to parse created_by: %w", err)
	}

	// Validate permissions based on created_by
	if canDelete, reason := s.CanDeleteSystem(system, userOrgRole, userOrgID); !canDelete {
		return fmt.Errorf("access denied: %s", reason)
	}

	// Hard-delete system from DB
	systemRepo := entities.NewLocalSystemRepository()
	err = systemRepo.HardDelete(systemID)
	if err != nil {
		return fmt.Errorf("failed to hard-delete system: %w", err)
	}

	cache.InvalidateSystemAuth(context.Background(), system.SystemKey)
	cache.GetRBACCache().InvalidateAll()
	cache.GetAppsCache().InvalidateAll()

	logger.Info().
		Str("system_id", systemID).
		Str("destroyed_by", userID).
		Msg("System permanently destroyed")

	return nil
}

// RegenerateSystemSecret generates a new secret for an existing system
func (s *LocalSystemsService) RegenerateSystemSecret(systemID, userID, userOrgID, userOrgRole string) (*models.System, error) {
	// Get the system first to check permissions
	system, err := s.GetSystem(systemID, userOrgRole, userOrgID)
	if err != nil {
		return nil, err
	}

	// Validate update permissions (regenerating secret is an update operation) based on created_by
	if canUpdate, reason := s.CanUpdateSystem(system, userOrgRole, userOrgID); !canUpdate {
		return nil, fmt.Errorf("access denied: %s", reason)
	}

	// The secret can only be regenerated before registration: once registered,
	// the machine authenticates with the secret it registered with and there is
	// no path to install a new one on the appliance
	if system.RegisteredAt != nil {
		return nil, fmt.Errorf("system is already registered")
	}

	// Generate new token (format: my_<public>.<secret>)
	fullToken, publicPart, secretPart, err := s.generateSystemSecretToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate system secret token: %w", err)
	}

	now := time.Now()

	// Hash the secret part using SHA256 (fast, negligible memory)
	hashedSecretSHA256, err := helpers.HashSystemSecretSHA256(secretPart)
	if err != nil {
		return nil, fmt.Errorf("failed to hash system secret: %w", err)
	}

	// Update secret with new SHA256 hash
	query := `
		UPDATE systems
		SET system_secret_public = $2, system_secret_sha256 = $3, updated_at = $4
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err = database.DB.Exec(query, systemID, publicPart, hashedSecretSHA256, now)
	if err != nil {
		return nil, fmt.Errorf("failed to update system credentials: %w", err)
	}

	// Update the existing system object in memory instead of re-fetching
	system.UpdatedAt = now
	system.SystemSecret = fullToken

	cache.InvalidateSystemAuth(context.Background(), system.SystemKey)

	logger.Info().
		Str("system_id", systemID).
		Str("regenerated_by", userID).
		Msg("System secret regenerated successfully")

	return system, nil
}

// RegisterSystem registers a system using its system_secret token and returns the system_key
func (s *LocalSystemsService) RegisterSystem(systemSecret string) (*models.RegisterSystemResponse, error) {
	// Split token format: my_<public>.<secret>
	parts := strings.Split(systemSecret, ".")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid system secret format")
	}

	// Extract public part (remove "my_" prefix)
	publicPart := strings.TrimPrefix(parts[0], "my_")
	if publicPart == parts[0] {
		return nil, fmt.Errorf("invalid system secret format: missing 'my_' prefix")
	}
	secretPart := parts[1]

	// Fast lookup using system_secret_public
	query := `
		SELECT id, system_key, system_secret_sha256, deleted_at, registered_at
		FROM systems
		WHERE system_secret_public = $1
	`

	var systemID, systemKey string
	var hashedSecretSHA256 sql.NullString
	var deletedAt, registeredAt sql.NullTime

	err := database.DB.QueryRow(query, publicPart).Scan(&systemID, &systemKey, &hashedSecretSHA256, &deletedAt, &registeredAt)
	if err == sql.ErrNoRows {
		logger.Warn().Str("public_part", publicPart).Msg("System not found with provided public part")
		return nil, fmt.Errorf("invalid system secret")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query system: %w", err)
	}

	// Check if system is deleted
	if deletedAt.Valid {
		logger.Warn().Str("system_id", systemID).Msg("Attempted to register deleted system")
		return nil, fmt.Errorf("system has been deleted")
	}

	// Check if system is already registered
	if registeredAt.Valid {
		logger.Warn().Str("system_id", systemID).Msg("Attempted to register already registered system")
		return nil, fmt.Errorf("system is already registered")
	}

	// Verify the secret part using SHA256
	valid := false
	if hashedSecretSHA256.Valid {
		valid, err = helpers.VerifySystemSecretSHA256(secretPart, hashedSecretSHA256.String)
		if err != nil {
			return nil, fmt.Errorf("failed to verify system secret: %w", err)
		}
	}
	if !valid {
		logger.Warn().Str("system_id", systemID).Msg("Invalid secret part provided during registration")
		return nil, fmt.Errorf("invalid system secret")
	}

	// Update registered_at timestamp
	now := time.Now()
	updateQuery := `
		UPDATE systems
		SET registered_at = $1
		WHERE id = $2
	`

	_, err = database.DB.Exec(updateQuery, now, systemID)
	if err != nil {
		return nil, fmt.Errorf("failed to update registration timestamp: %w", err)
	}

	logger.Info().
		Str("system_id", systemID).
		Str("system_key", systemKey).
		Msg("System registered successfully")

	return &models.RegisterSystemResponse{
		SystemKey:    systemKey,
		RegisteredAt: now,
	}, nil
}

// GetTotals returns total counts and status for systems based on hierarchical RBAC
func (s *LocalSystemsService) GetTotals(userOrgRole, userOrgID string) (*models.SystemTotals, error) {
	// Normalize role to lowercase for case-insensitive comparison
	normalizedRole := strings.ToLower(userOrgRole)

	// First validate that the user can access systems (basic RBAC check)
	switch normalizedRole {
	case "owner", "distributor", "reseller", "customer":
		// These roles can access system totals
	default:
		return nil, fmt.Errorf("insufficient permissions to access system totals")
	}

	// Owner-organization roles can access all systems - pass nil to skip RBAC filtering
	var allowedOrgIDs []string
	if !models.IsGlobalOrgRole(normalizedRole) {
		userService := NewUserService()
		var err error
		allowedOrgIDs, err = userService.GetHierarchicalOrganizationIDs(normalizedRole, userOrgID)
		if err != nil {
			return nil, fmt.Errorf("failed to get hierarchical organization IDs: %w", err)
		}
	}

	return s.GetTotalsByCreatedByOrganizations(allowedOrgIDs)
}

// Systems can now be created by any authenticated user
// Access control is based on the created_by field which is set to the creator's organization

// canActOnSystem implements the read/update/delete RBAC gate. The decision
// is taken on the system's CURRENT owning organization (system.Organization.LogtoID),
// not on the creator org (system.CreatedBy.OrganizationID): a system that has
// been reassigned to another customer must lose visibility from the donor and
// gain visibility from the recipient. The creator field stays as audit metadata.
//
// `verb` is purely cosmetic — it shapes the denial message ("access" / "update"
// / "delete") so audit logs and API errors stay readable.
func (s *LocalSystemsService) canActOnSystem(system *models.System, userOrgRole, userOrgID, verb string) (bool, string) {
	normalizedRole := strings.ToLower(userOrgRole)
	ownerOrgID := system.Organization.LogtoID

	switch normalizedRole {
	case "owner":
		return true, ""
	case "distributor":
		userService := NewUserService()
		if userService.IsOrganizationInHierarchy(normalizedRole, userOrgID, ownerOrgID) {
			return true, ""
		}
		return false, fmt.Sprintf("distributors can only %s systems owned by organizations they manage", verb)
	case "reseller":
		if ownerOrgID == userOrgID {
			return true, ""
		}
		userService := NewUserService()
		if userService.IsOrganizationInHierarchy(normalizedRole, userOrgID, ownerOrgID) {
			return true, ""
		}
		return false, fmt.Sprintf("resellers can only %s systems owned by their own organization or by customers they manage", verb)
	case "customer":
		if ownerOrgID == userOrgID {
			return true, ""
		}
		return false, fmt.Sprintf("customers can only %s systems owned by their own organization", verb)
	default:
		return false, fmt.Sprintf("insufficient permissions to %s systems", verb)
	}
}

// CanAccessSystem validates if a user can read a specific system. Gates on the
// current owning organization, NOT the creator: a reassigned system follows
// the new owner.
func (s *LocalSystemsService) CanAccessSystem(system *models.System, userOrgRole, userOrgID string) (bool, string) {
	return s.canActOnSystem(system, userOrgRole, userOrgID, "access")
}

// CanUpdateSystem validates if a user can update a system. Same gating as
// CanAccessSystem (current owner-based).
func (s *LocalSystemsService) CanUpdateSystem(system *models.System, userOrgRole, userOrgID string) (bool, string) {
	return s.canActOnSystem(system, userOrgRole, userOrgID, "update")
}

// CanDeleteSystem validates if a user can delete a system. Same gating as
// CanAccessSystem (current owner-based).
func (s *LocalSystemsService) CanDeleteSystem(system *models.System, userOrgRole, userOrgID string) (bool, string) {
	return s.canActOnSystem(system, userOrgRole, userOrgID, "delete")
}

// =============================================================================
// PRIVATE METHODS
// =============================================================================

// applyUnifiedStatus overrides the DB status with the unified status.
// Priority: deleted > unregistered > suspended > DB status
// (unknown/active/inactive).
// Deleted wins over suspended (same convention as orgs/users): a system
// suspended and then archived must read as "deleted" so the frontend offers
// restore, not reactivate (which 404s on soft-deleted rows).
// Unregistered outranks suspended because it is terminal: a system whose org
// is also suspended would otherwise read as "suspended" and promise that
// reactivating the org brings the machine back, which no action can do.
func (s *LocalSystemsService) applyUnifiedStatus(system *models.System) {
	if system.DeletedAt != nil {
		system.Status = "deleted"
		return
	}
	if system.UnregisteredAt != nil {
		system.Status = "unregistered"
		return
	}
	if system.SuspendedAt != nil {
		system.Status = "suspended"
		return
	}
	// DB status is already unknown/active/inactive - keep as is
}

// generateSystemKey generates a unique UUID-based system key with prefix.
// A UUID is 32 hex chars, so the format is NETH- followed by eight 4-char
// groups: NETH-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX. Keep collect's
// systemKeyFormat regex (auth_invalidator.go) in sync with this shape.
func (s *LocalSystemsService) generateSystemKey() (string, error) {
	// Generate a new UUID
	id := uuid.New()

	// Convert UUID to uppercase hex string without dashes
	hexStr := strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))

	// Format as: NETH-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX
	// Group into 4-character segments for readability
	var segments []string
	for i := 0; i < len(hexStr); i += 4 {
		end := i + 4
		if end > len(hexStr) {
			end = len(hexStr)
		}
		segments = append(segments, hexStr[i:end])
	}

	return "NETH-" + strings.Join(segments, "-"), nil
}

// generateSecretPublicPart generates the public part of the token (20 random characters)
func (s *LocalSystemsService) generateSecretPublicPart() (string, error) {
	bytes := make([]byte, 15) // 15 bytes = 20 base64 chars (raw URL encoding)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// Use RawURLEncoding (no padding, URL-safe)
	return strings.ToLower(hex.EncodeToString(bytes)[:20]), nil
}

// generateSecretPrivatePart generates the secret part of the token (40 random characters)
func (s *LocalSystemsService) generateSecretPrivatePart() (string, error) {
	bytes := make([]byte, 30) // 30 bytes = 40 base64 chars
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// Use hex encoding for simplicity
	return strings.ToLower(hex.EncodeToString(bytes)[:40]), nil
}

// generateSystemSecretToken generates a complete token in format: my_<public>.<secret>
// Returns: fullToken, publicPart, secretPart, error
func (s *LocalSystemsService) generateSystemSecretToken() (string, string, string, error) {
	publicPart, err := s.generateSecretPublicPart()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to generate public part: %w", err)
	}

	secretPart, err := s.generateSecretPrivatePart()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to generate secret part: %w", err)
	}

	fullToken := fmt.Sprintf("my_%s.%s", publicPart, secretPart)
	return fullToken, publicPart, secretPart, nil
}

// GetTotalsByCreatedByOrganizations returns total counts and status for systems created by specified organizations
// nil allowedOrgIDs = owner (no RBAC filter), empty = no access
//
// The breakdown reads systems.status, the column the heartbeat monitor in
// collect maintains, with the suspended exclusion of the status filter on
// GET /systems: every count must equal the list it links to. Deriving it
// from the heartbeat age instead disagreed with the list wherever the column
// lags or differs (another timeout, a suspended system, a restored one).
func (s *LocalSystemsService) GetTotalsByCreatedByOrganizations(allowedOrgIDs []string) (*models.SystemTotals, error) {
	// nil = owner (no filter), empty = no access
	if allowedOrgIDs != nil && len(allowedOrgIDs) == 0 {
		return &models.SystemTotals{}, nil
	}

	args := []interface{}{}
	orgClause := ""
	if allowedOrgIDs != nil {
		args = append(args, pq.Array(allowedOrgIDs))
		// Filter on current owning organization, not creator: a reassigned
		// system must contribute to the new owner's totals.
		orgClause = " AND s.organization_id = ANY($1::text[])"
	}

	query := fmt.Sprintf(`
		SELECT
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE s.status = 'active' AND s.suspended_at IS NULL) as active,
			COUNT(*) FILTER (WHERE s.status = 'inactive' AND s.suspended_at IS NULL) as inactive,
			COUNT(*) FILTER (WHERE s.status = 'unknown' AND s.suspended_at IS NULL) as unknown
		FROM systems s
		WHERE s.deleted_at IS NULL%s
	`, orgClause)

	var total, active, inactive, unknown int
	err := database.DB.QueryRow(query, args...).Scan(&total, &active, &inactive, &unknown)
	if err != nil {
		return nil, fmt.Errorf("failed to get systems totals: %w", err)
	}

	// Systems still on the old my, for the same scope. The count is pushed here
	// by the legacy sync, so this is a local read: a legacy outage leaves the
	// number stale, it never slows down or breaks this call. A failure to read
	// it must not take the whole totals response down either — the managed
	// counts are the important part — so it degrades to zero and logs.
	//
	// A nil scope is the Owner organization, which covers Staff too: Staff is a
	// user role inside that org and shares its Owner org role, so it reaches the
	// whole hierarchy here. Only destructive authority separates the two, and
	// this is a read.
	legacyRepo := entities.NewLocalLegacySystemsByOrgRepository()
	var legacySum entities.LegacySystemsSum
	var legacyErr error
	if allowedOrgIDs == nil {
		legacySum, legacyErr = legacyRepo.SumAll()
	} else {
		legacySum, legacyErr = legacyRepo.SumByOrgIDs(allowedOrgIDs)
	}
	if legacyErr != nil {
		logger.ComponentLogger("systems").Warn().
			Err(legacyErr).
			Str("operation", "legacy_systems_totals").
			Msg("Failed to read legacy systems count; reporting zero")
		legacySum = entities.LegacySystemsSum{}
	}

	products, err := entities.CountProducts(allowedOrgIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get product counts: %w", err)
	}

	return &models.SystemTotals{
		Total:           total,
		Active:          active,
		Inactive:        inactive,
		Unknown:         unknown,
		Legacy:          legacySum.Total,
		TotalWithLegacy: total + legacySum.Total,
		LegacyProducts:  legacySum.Products,
		Products:        products,
	}, nil
}

// CanCreateSystemForOrganization validates if a user can create systems for a specific organization
func (s *LocalSystemsService) CanCreateSystemForOrganization(userOrgRole, userOrgID, targetOrgID string) (bool, string) {
	// Normalize organization role to lowercase for case-insensitive comparison
	normalizedOrgRole := strings.ToLower(userOrgRole)

	switch normalizedOrgRole {
	case "owner":
		// Owner-organization roles can assign to any organization in the hierarchy. We still
		// gate the assignment on existence so a typo or stale logto_id can't
		// strand a system under a phantom organization (which would silently
		// route its backups to an unreachable S3 prefix on reassignment).
		userService := NewUserService()
		if userService.IsOrganizationInHierarchy(normalizedOrgRole, userOrgID, targetOrgID) {
			return true, ""
		}
		return false, "target organization does not exist"
	case "distributor":
		// Distributor can create systems for organizations they manage hierarchically
		userService := NewUserService()
		if userService.IsOrganizationInHierarchy(normalizedOrgRole, userOrgID, targetOrgID) {
			return true, ""
		}
		return false, "distributors can only create systems for organizations they manage"
	case "reseller":
		// Reseller can create systems for their own organization and customers they manage
		userService := NewUserService()
		if userService.IsOrganizationInHierarchy(normalizedOrgRole, userOrgID, targetOrgID) {
			return true, ""
		}
		return false, "resellers can only create systems for their own organization and customers they manage"
	case "customer":
		// Customers can create systems for their own organization only
		if targetOrgID == userOrgID {
			return true, ""
		}
		return false, "customers can only create systems for their own organization"
	default:
		return false, "insufficient permissions to create systems"
	}
}

// getOrganizationInfo fetches organization info (name, type and IDs) from distributors, resellers, or customers tables
func (s *LocalSystemsService) getOrganizationInfo(logtoOrgID string) models.Organization {
	query := `
		SELECT
			COALESCE(d.name, r.name, c.name, 'Owner') as name,
			CASE
				WHEN d.logto_id IS NOT NULL THEN 'distributor'
				WHEN r.logto_id IS NOT NULL THEN 'reseller'
				WHEN c.logto_id IS NOT NULL THEN 'customer'
				ELSE 'owner'
			END as type,
			COALESCE(d.id::text, r.id::text, c.id::text, '') as db_id
		FROM (SELECT $1 as logto_id) o
		LEFT JOIN distributors d ON (o.logto_id = d.logto_id OR o.logto_id = d.id::text) AND d.deleted_at IS NULL
		LEFT JOIN resellers r ON (o.logto_id = r.logto_id OR o.logto_id = r.id::text) AND r.deleted_at IS NULL
		LEFT JOIN customers c ON (o.logto_id = c.logto_id OR o.logto_id = c.id::text) AND c.deleted_at IS NULL
	`

	var org models.Organization
	org.LogtoID = logtoOrgID

	err := database.DB.QueryRow(query, logtoOrgID).Scan(&org.Name, &org.Type, &org.ID)
	if err != nil {
		logger.Warn().
			Err(err).
			Str("organization_id", logtoOrgID).
			Msg("Failed to fetch organization info")
		return models.Organization{
			ID:      "",
			LogtoID: logtoOrgID,
			Name:    "Owner",
			Type:    "owner",
		}
	}

	return org
}

// GetSystemsTrend calculates trend data for systems over a specified period
func (s *LocalSystemsService) GetSystemsTrend(period int, userOrgRole, userOrgID string) (*models.TrendResponse, error) {
	// Get hierarchical organization IDs
	userService := NewUserService()
	allowedOrgIDs, err := userService.GetHierarchicalOrganizationIDs(strings.ToLower(userOrgRole), userOrgID)
	if err != nil {
		return nil, fmt.Errorf("failed to get hierarchical organization IDs: %w", err)
	}

	if len(allowedOrgIDs) == 0 {
		return nil, fmt.Errorf("no accessible organizations")
	}

	// Determine period label and grouping
	var periodLabel string
	var grouping string

	switch period {
	case 7:
		periodLabel = "Last 7 days"
		grouping = "daily"
	case 30:
		periodLabel = "Last 30 days"
		grouping = "daily"
	case 180:
		periodLabel = "Last 6 months"
		grouping = "weekly"
	case 365:
		periodLabel = "Last year"
		grouping = "monthly"
	default:
		return nil, fmt.Errorf("invalid period: %d (supported: 7, 30, 180, 365)", period)
	}

	// Build placeholders for IN clause
	placeholders := make([]string, len(allowedOrgIDs))
	args := make([]interface{}, len(allowedOrgIDs)+1)
	for i, orgID := range allowedOrgIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = orgID
	}
	args[len(allowedOrgIDs)] = period

	placeholdersStr := strings.Join(placeholders, ",")

	// Query for trend data based on grouping
	var query string
	switch grouping {
	case "daily":
		query = fmt.Sprintf(`
			WITH date_series AS (
				SELECT generate_series(
					CURRENT_DATE - INTERVAL '%d days',
					CURRENT_DATE,
					INTERVAL '1 day'
				)::date AS date
			)
			SELECT
				ds.date::text AS period_date,
				COALESCE(
					(SELECT COUNT(*)
					 FROM systems
					 WHERE deleted_at IS NULL
					   AND organization_id IN (%s)
					   AND created_at <= ds.date + INTERVAL '23 hours 59 minutes 59 seconds'),
					0
				) AS count
			FROM date_series ds
			ORDER BY ds.date
		`, period-1, placeholdersStr)
	case "weekly":
		query = fmt.Sprintf(`
			WITH week_series AS (
				SELECT generate_series(
					DATE_TRUNC('week', CURRENT_DATE - INTERVAL '%d days'),
					DATE_TRUNC('week', CURRENT_DATE),
					INTERVAL '1 week'
				)::date AS week_start
			)
			SELECT
				ws.week_start::text AS period_date,
				COALESCE(
					(SELECT COUNT(*)
					 FROM systems
					 WHERE deleted_at IS NULL
					   AND organization_id IN (%s)
					   AND created_at <= ws.week_start + INTERVAL '6 days 23 hours 59 minutes 59 seconds'),
					0
				) AS count
			FROM week_series ws
			ORDER BY ws.week_start
		`, period, placeholdersStr)
	default: // monthly
		query = fmt.Sprintf(`
			WITH month_series AS (
				SELECT generate_series(
					DATE_TRUNC('month', CURRENT_DATE - INTERVAL '%d days'),
					DATE_TRUNC('month', CURRENT_DATE),
					INTERVAL '1 month'
				)::date AS month_start
			)
			SELECT
				ms.month_start::text AS period_date,
				COALESCE(
					(SELECT COUNT(*)
					 FROM systems
					 WHERE deleted_at IS NULL
					   AND organization_id IN (%s)
					   AND created_at <= ms.month_start + INTERVAL '1 month' - INTERVAL '1 second'),
					0
				) AS count
			FROM month_series ms
			ORDER BY ms.month_start
		`, period, placeholdersStr)
	}

	// Execute query
	rows, err := database.DB.Query(query, args[:len(args)-1]...)
	if err != nil {
		return nil, fmt.Errorf("failed to query trend data: %w", err)
	}
	defer func() { _ = rows.Close() }()

	// Parse results
	var trendData []models.TrendDataPoint
	for rows.Next() {
		var dp models.TrendDataPoint
		if err := rows.Scan(&dp.Date, &dp.Count); err != nil {
			return nil, fmt.Errorf("failed to scan trend data: %w", err)
		}
		trendData = append(trendData, dp)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating trend data: %w", err)
	}

	// Calculate current and previous totals
	currentTotal := 0
	previousTotal := 0
	if len(trendData) > 0 {
		currentTotal = trendData[len(trendData)-1].Count
		if len(trendData) > 1 {
			previousTotal = trendData[0].Count
		}
	}

	// Calculate delta and trend
	delta := currentTotal - previousTotal
	deltaPercentage := 0.0
	if previousTotal > 0 {
		deltaPercentage = (float64(delta) / float64(previousTotal)) * 100
	}

	trend := "stable"
	if delta > 0 {
		trend = "up"
	} else if delta < 0 {
		trend = "down"
	}

	return &models.TrendResponse{
		Period:          period,
		PeriodLabel:     periodLabel,
		CurrentTotal:    currentTotal,
		PreviousTotal:   previousTotal,
		Delta:           delta,
		DeltaPercentage: deltaPercentage,
		Trend:           trend,
		DataPoints:      trendData,
	}, nil
}

// CanSuspendSystem validates if a user can suspend/reactivate a system based on hierarchical permissions
func (s *LocalSystemsService) CanSuspendSystem(userOrgRole, userOrgID, systemOrgID string) (bool, string) {
	normalizedRole := strings.ToLower(userOrgRole)

	// Check the target organization type is manageable by the user's role
	if database.DB != nil {
		userService := NewUserService()
		targetOrgType := userService.GetOrganizationType(systemOrgID)
		if !userService.CanAccessOrgType(normalizedRole, targetOrgType) {
			return false, "cannot suspend systems in higher-level organizations"
		}
	}

	switch normalizedRole {
	case "owner":
		return true, ""
	case "distributor":
		userService := NewUserService()
		if userService.IsOrganizationInHierarchy(normalizedRole, userOrgID, systemOrgID) {
			return true, ""
		}
		return false, "distributors can only suspend systems in organizations they manage"
	case "reseller":
		userService := NewUserService()
		if userService.IsOrganizationInHierarchy(normalizedRole, userOrgID, systemOrgID) {
			return true, ""
		}
		return false, "resellers can only suspend systems in their own organization or customers they manage"
	case "customer":
		if systemOrgID == userOrgID {
			return true, ""
		}
		return false, "customers can only suspend systems in their own organization"
	default:
		return false, "insufficient permissions to suspend systems"
	}
}

// SuspendSystem suspends a single system
func (s *LocalSystemsService) SuspendSystem(systemID, userOrgRole, userOrgID string) error {
	systemRepo := entities.NewLocalSystemRepository()
	system, err := systemRepo.GetByID(systemID)
	if err != nil {
		return err
	}

	if canSuspend, reason := s.CanSuspendSystem(userOrgRole, userOrgID, system.Organization.LogtoID); !canSuspend {
		return fmt.Errorf("access denied: %s", reason)
	}

	if err := systemRepo.SuspendSystem(systemID); err != nil {
		return err
	}

	// Drop collect's cached credentials so the suspended system stops
	// authenticating immediately, the same way DeleteSystem revokes access.
	cache.InvalidateSystemAuth(context.Background(), system.SystemKey)
	return nil
}

// ReactivateSystem reactivates a suspended system
func (s *LocalSystemsService) ReactivateSystem(systemID, userOrgRole, userOrgID string) error {
	systemRepo := entities.NewLocalSystemRepository()
	system, err := systemRepo.GetByID(systemID)
	if err != nil {
		return err
	}

	if canSuspend, reason := s.CanSuspendSystem(userOrgRole, userOrgID, system.Organization.LogtoID); !canSuspend {
		return fmt.Errorf("access denied: %s", reason)
	}

	// If the system was cascade-suspended by an org, the user must have authority over that org to reactivate
	if system.SuspendedByOrgID != nil && *system.SuspendedByOrgID != "" {
		if canReactivate, reason := s.CanSuspendSystem(userOrgRole, userOrgID, *system.SuspendedByOrgID); !canReactivate {
			return fmt.Errorf("access denied: system was suspended by organization cascade, %s", reason)
		}
	}

	if err := systemRepo.ReactivateSystem(systemID); err != nil {
		return err
	}

	// Refresh collect's auth cache so the reactivated system can authenticate
	// again without waiting for the negative cache entry to expire.
	cache.InvalidateSystemAuth(context.Background(), system.SystemKey)
	return nil
}
