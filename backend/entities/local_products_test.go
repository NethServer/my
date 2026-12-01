/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package entities

import (
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nethesis/my/backend/database"
	"github.com/nethesis/my/backend/models"
)

func setupProductsMock(t *testing.T) (sqlmock.Sqlmock, func()) {
	originalDB := database.DB
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	database.DB = mockDB
	return mock, func() {
		database.DB = originalDB
		_ = mockDB.Close()
	}
}

// A user domain shared by several applications is one NethService license:
// every source must dedupe, including the unscoped one that has no UNION.
func TestNethServiceCount_CountsUserDomainsOnce(t *testing.T) {
	for _, orgSet := range []string{"", "$1"} {
		q := nethServiceCount(orgSet)
		assert.Equal(t, strings.Count(q, "SELECT a.system_id"), 0, "every source must be DISTINCT")
		assert.Contains(t, q, "SELECT DISTINCT a.system_id, d->>'name'")
		assert.Contains(t, q, "a.instance_of IN "+nethServiceApps)
	}
	assert.Contains(t, nethServiceCount("$1"), " UNION SELECT DISTINCT")
}

// An application belongs to the organization it is assigned to, or to the one
// of its system while unassigned: a scoped count must read both.
func TestProductsCount_ScopedReadsAssignedAndHostedApplications(t *testing.T) {
	q := productsCount("$1", "_hierarchy")

	assert.Contains(t, q, "a.organization_id IN ($1)")
	assert.Contains(t, q, "(a.organization_id IS NULL OR a.organization_id = '') AND s.organization_id IN ($1)")
	assert.Contains(t, q, "s.type = 'nsec' AND s.organization_id IN ($1)")
	assert.Contains(t, q, "as products_nethservice_hierarchy")
	assert.Contains(t, q, "as products_nethsecurity_hierarchy")
	assert.Contains(t, q, "as products_nethvoice_hierarchy")
}

func TestProductsCount_UnscopedHasNoOrganizationFilter(t *testing.T) {
	assert.NotContains(t, productsCount("", ""), "organization_id")
}

func TestCountProducts_EmptyScopeReturnsZeroWithoutQuerying(t *testing.T) {
	mock, cleanup := setupProductsMock(t)
	defer cleanup()

	counts, err := CountProducts([]string{})

	assert.NoError(t, err)
	assert.Equal(t, models.ProductCounts{}, counts)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCountProducts_ScansTheThreeProducts(t *testing.T) {
	mock, cleanup := setupProductsMock(t)
	defer cleanup()

	mock.ExpectQuery("SELECT(.|\n)*products_nethvoice").
		WillReturnRows(sqlmock.NewRows([]string{"nethservice", "nethsecurity", "nethvoice"}).AddRow(40, 152, 76))

	counts, err := CountProducts([]string{"org-a"})

	assert.NoError(t, err)
	assert.Equal(t, models.ProductCounts{NethService: 40, NethSecurity: 152, NethVoice: 76}, counts)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCountProducts_NilScopeQueriesWithoutArguments(t *testing.T) {
	mock, cleanup := setupProductsMock(t)
	defer cleanup()

	mock.ExpectQuery("SELECT(.|\n)*products_nethvoice").WithArgs().
		WillReturnRows(sqlmock.NewRows([]string{"nethservice", "nethsecurity", "nethvoice"}).AddRow(747, 11435, 3002))

	counts, err := CountProducts(nil)

	assert.NoError(t, err)
	assert.Equal(t, 747, counts.NethService)
	assert.NoError(t, mock.ExpectationsWereMet())
}
