/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package entities

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/nethesis/my/backend/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupAppRepoMock(t *testing.T) (*LocalApplicationRepository, sqlmock.Sqlmock, func()) {
	originalDB := database.DB
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	database.DB = mockDB
	repo := NewLocalApplicationRepository()

	cleanup := func() {
		database.DB = originalDB
		_ = mockDB.Close()
	}
	return repo, mock, cleanup
}

func TestUnassignAllForSystem(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	mock.ExpectExec(`UPDATE applications\s+SET organization_id = NULL,\s+organization_type = NULL,\s+status = 'unassigned',\s+updated_at = \$2\s+WHERE system_id = \$1\s+AND deleted_at IS NULL\s+AND organization_id IS NOT NULL`).
		WithArgs("sys-1", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 3))

	rows, err := repo.UnassignAllForSystem("sys-1")
	require.NoError(t, err)
	assert.Equal(t, int64(3), rows)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUnassignAllForSystemRejectsEmpty(t *testing.T) {
	repo, _, cleanup := setupAppRepoMock(t)
	defer cleanup()

	_, err := repo.UnassignAllForSystem("")
	assert.Error(t, err)
}

func TestUnassignAllForSystemReturnsZeroWhenNothingAssigned(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	// Idempotency: rerun on a system whose apps are already unassigned
	// produces zero matches but no error.
	mock.ExpectExec(`UPDATE applications`).
		WithArgs("sys-1", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 0))

	rows, err := repo.UnassignAllForSystem("sys-1")
	require.NoError(t, err)
	assert.Equal(t, int64(0), rows)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Soft-deleting a system does not cascade to its applications (they must
// survive a restore), so the read paths hide them themselves: otherwise the
// detail endpoint answers 403 (the system lookup fails) instead of 404 and
// the owner, who has no system filter, keeps seeing phantom apps in the list.
func TestGetByIDIgnoresApplicationsOnDeletedSystems(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	mock.ExpectQuery(`FROM applications a\s+LEFT JOIN systems s ON a\.system_id = s\.id.*WHERE a\.id = \$1 AND a\.deleted_at IS NULL AND EXISTS \(SELECT 1 FROM systems s2 WHERE s2\.id = a\.system_id AND s2\.deleted_at IS NULL\)`).
		WithArgs("sys-1-nextcloud1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	_, err := repo.GetByID("sys-1-nextcloud1")
	assert.EqualError(t, err, "application not found")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListOwnerScopeRequiresLiveSystem(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	// nil allowedSystemIDs = owner: no RBAC system filter, so the live-system
	// invariant is the only thing keeping deleted systems' apps out.
	mock.ExpectQuery(`FROM applications a\s+LEFT JOIN systems s ON a\.system_id = s\.id.*WHERE a\.deleted_at IS NULL AND EXISTS \(SELECT 1 FROM systems s2 WHERE s2\.id = a\.system_id AND s2\.deleted_at IS NULL\) AND a\.is_user_facing = TRUE`).
		WithArgs(20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	apps, total, err := repo.List(context.Background(), nil, 1, 20, "", "", "", nil, nil, nil, nil, nil, nil, nil, nil, true)
	require.NoError(t, err)
	assert.Empty(t, apps)
	assert.Equal(t, 0, total)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListSearchMatchesModuleFQDNsLiterally(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	// One escaped parameter feeds every ILIKE, including the one over the
	// module FQDNs in inventory_data: "_" is a literal underscore, not a
	// single-character wildcard.
	mock.ExpectQuery(`OR s\.name ILIKE \$1 ESCAPE '\\' OR EXISTS \(SELECT 1 FROM jsonb_array_elements_text\(CASE WHEN jsonb_typeof\(a\.inventory_data->'fqdns'\) = 'array' THEN a\.inventory_data->'fqdns' END\) AS module_fqdn\(value\) WHERE module_fqdn\.value ILIKE \$1 ESCAPE '\\'\)\)`).
		WithArgs(`%cti\_acme.example.it%`, 20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	apps, total, err := repo.List(context.Background(), nil, 1, 20, "cti_acme.example.it", "", "", nil, nil, nil, nil, nil, nil, nil, nil, true)
	require.NoError(t, err)
	assert.Empty(t, apps)
	assert.Equal(t, 0, total)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListSearchFollowsRBACSystemFilterPlaceholder(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	// Non-owner: the scope takes $1 (systems) and $2 (organizations), so
	// every search ILIKE (FQDN subquery included) must read $3.
	mock.ExpectQuery(`\(a\.system_id = ANY\(\$1::text\[\]\) OR \(a\.organization_id = ANY\(\$2::text\[\]\) AND a\.system_id = ANY\(ARRAY\(SELECT shs\.id FROM systems shs WHERE shs\.share_applications AND shs\.deleted_at IS NULL\)\)\)\).*a\.module_id ILIKE \$3 ESCAPE '\\'.*WHERE module_fqdn\.value ILIKE \$3 ESCAPE '\\'\)\)`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "%cti.acme%", 20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	apps, total, err := repo.List(context.Background(), NewApplicationScope([]string{"sys-1"}, []string{"org-1"}), 1, 20, "cti.acme", "", "", nil, nil, nil, nil, nil, nil, nil, nil, true)
	require.NoError(t, err)
	assert.Empty(t, apps)
	assert.Equal(t, 0, total)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestApplicationCertificationClause(t *testing.T) {
	certified := " AND (a.inventory_data->>'certification_level')::int IN (4, 5)"

	assert.Equal(t, certified, applicationCertificationClause(nil), "certified is the default")
	assert.Equal(t, certified, applicationCertificationClause([]string{ApplicationCertificationFilterCertified}))
	// uncertified keeps every other application: our products, community and third party
	assert.Equal(t, " AND "+notCertifiedApplication, applicationCertificationClause([]string{ApplicationCertificationFilterUncertified}))
	assert.Equal(t, "", applicationCertificationClause([]string{ApplicationCertificationFilterAll}))
	assert.Equal(t, "", applicationCertificationClause([]string{ApplicationCertificationFilterCertified, ApplicationCertificationFilterAll}))
	assert.Equal(t, "", applicationCertificationClause([]string{
		ApplicationCertificationFilterUncertified, ApplicationCertificationFilterCertified,
	}))
}

func TestApplicationUserDomainClause(t *testing.T) {
	assert.Equal(t, "", applicationUserDomainClause(nil))
	assert.Equal(t, "", applicationUserDomainClause([]string{ApplicationUserDomainFilterBound, ApplicationUserDomainFilterUnbound}))
	bound := applicationUserDomainClause([]string{ApplicationUserDomainFilterBound})
	assert.True(t, strings.HasPrefix(bound, " AND EXISTS (SELECT 1 FROM jsonb_array_elements("))
	assert.Contains(t, bound, namedUserDomain)
	assert.Equal(t, strings.Replace(bound, " AND EXISTS", " AND NOT EXISTS", 1), applicationUserDomainClause([]string{ApplicationUserDomainFilterUnbound}))
}

func TestListAppliesCertificationAndUserDomainFilters(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	mock.ExpectQuery(`a\.is_user_facing = TRUE AND EXISTS \(SELECT 1 FROM jsonb_array_elements\(`).
		WithArgs(20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	_, _, err := repo.List(context.Background(), nil, 1, 20, "", "", "", nil, nil, nil, nil, nil, nil, []string{ApplicationCertificationFilterAll}, []string{ApplicationUserDomainFilterBound}, true)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDistinctTypesFollowCertification(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	mock.ExpectQuery(`COALESCE\(\(a\.inventory_data->>'certification_level'\)::int, 0\) NOT IN \(4, 5\)`).
		WillReturnRows(sqlmock.NewRows([]string{"instance_of", "name", "count"}))

	_, err := repo.GetDistinctTypes(nil, true, []string{ApplicationCertificationFilterUncertified})
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestApplicationScope(t *testing.T) {
	var global *ApplicationScope
	assert.False(t, global.Empty(), "a nil scope is global, not empty")
	clause, args := global.clause(nil)
	assert.Equal(t, "", clause)
	assert.Empty(t, args)

	assert.True(t, NewApplicationScope(nil, nil).Empty())
	assert.True(t, NewApplicationScope([]string{""}, []string{""}).Empty(), "empty ids never grant access")
	assert.False(t, NewApplicationScope(nil, []string{"org-1"}).Empty(), "assigned applications alone are a scope")
	assert.Equal(t, []string{"org-1"}, NewApplicationScope(nil, []string{"", "org-1"}).OrgIDs)

	clause, args = NewApplicationScope([]string{"sys-1"}, []string{"org-1"}).clause([]interface{}{"x"})
	assert.Equal(t, " AND (a.system_id = ANY($2::text[]) OR (a.organization_id = ANY($3::text[]) AND a.system_id = ANY("+sharingSystems+")))", clause, "an assignment counts only on a system that shares its applications")
	assert.Len(t, args, 3)
}

func TestEmptyScopeReadsNothing(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	empty := NewApplicationScope(nil, nil)
	apps, total, err := repo.List(context.Background(), empty, 1, 20, "", "", "", nil, nil, nil, nil, nil, nil, nil, nil, true)
	require.NoError(t, err)
	assert.Empty(t, apps)
	assert.Equal(t, 0, total)

	totals, err := repo.GetTotals(empty, true)
	require.NoError(t, err)
	assert.Equal(t, int64(0), totals.Total)

	summary, err := repo.GetTypeSummary(empty, nil, true, 0, 0, "", "")
	require.NoError(t, err)
	assert.Equal(t, int64(0), summary.Total)

	types, err := repo.GetDistinctTypes(empty, true, nil)
	require.NoError(t, err)
	assert.Empty(t, types)

	versions, err := repo.GetDistinctVersions(empty, true, nil)
	require.NoError(t, err)
	assert.Empty(t, versions)

	points, _, _, err := repo.GetTrend(empty, 7)
	require.NoError(t, err)
	assert.Empty(t, points)

	assert.NoError(t, mock.ExpectationsWereMet(), "an empty scope must not query")
}

func TestScopedTotalsCountAssignedApplications(t *testing.T) {
	repo, mock, cleanup := setupAppRepoMock(t)
	defer cleanup()

	mock.ExpectQuery(`WHERE deleted_at IS NULL AND EXISTS .* AND \(a\.system_id = ANY\(\$1::text\[\]\) OR \(a\.organization_id = ANY\(\$2::text\[\]\) AND a\.system_id = ANY\(ARRAY\(SELECT shs\.id FROM systems shs WHERE shs\.share_applications`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"total", "unassigned", "assigned", "with_errors", "by_type", "by_status"}).
			AddRow(2, 0, 2, 0, []byte(`{"nethvoice":2}`), []byte(`{}`)))

	totals, err := repo.GetTotals(NewApplicationScope(nil, []string{"org-1"}), true)
	require.NoError(t, err)
	assert.Equal(t, int64(2), totals.Total)
	assert.NoError(t, mock.ExpectationsWereMet())
}
