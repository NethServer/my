/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package entities

import (
	"fmt"

	"github.com/lib/pq"

	"github.com/nethesis/my/backend/database"
	"github.com/nethesis/my/backend/models"
)

// Product (license) counts of the systems and applications managed here.
//
//   - NethSecurity: one per system of type nsec.
//   - NethVoice: one per nethvoice instance bound to a user domain.
//   - NethService: one per user domain with at least one of nethServiceApps
//     bound to it. A domain belongs to its cluster, so it is identified by
//     (system, domain name) and counted once however many applications use it.
//
// An application counts for the organization it is assigned to, or for the
// organization of the system hosting it while unassigned.

// samba is in the list as a file server: its domain counts even with no other
// application bound to it.
const nethServiceApps = "('webtop', 'mail', 'roundcubemail', 'nextcloud', 'samba')"

// appUserDomains unnests the user domains of "applications a" as d.
const appUserDomains = "jsonb_array_elements(CASE WHEN jsonb_typeof(a.inventory_data->'user_domains') = 'array' THEN a.inventory_data->'user_domains' ELSE '[]'::jsonb END) d"

const namedUserDomain = "COALESCE(d->>'name', '') <> ''"

// productAppSources returns the FROM/WHERE fragments selecting the live
// applications of orgSet, one per way an application belongs to an
// organization. An empty orgSet means every organization.
func productAppSources(orgSet, lateral string) []string {
	from := "FROM applications a JOIN systems s ON s.id = a.system_id AND s.deleted_at IS NULL" + lateral + " WHERE a.deleted_at IS NULL"
	if orgSet == "" {
		return []string{from}
	}
	return []string{
		from + " AND a.organization_id IN (" + orgSet + ")",
		from + " AND (a.organization_id IS NULL OR a.organization_id = '') AND s.organization_id IN (" + orgSet + ")",
	}
}

func nethSecurityCount(orgSet string) string {
	q := "(SELECT COUNT(*) FROM systems s WHERE s.deleted_at IS NULL AND s.type = 'nsec'"
	if orgSet != "" {
		q += " AND s.organization_id IN (" + orgSet + ")"
	}
	return q + ")"
}

func nethVoiceCount(orgSet string) string {
	q := ""
	for i, src := range productAppSources(orgSet, "") {
		if i > 0 {
			q += " + "
		}
		q += "(SELECT COUNT(*) " + src + " AND a.instance_of = 'nethvoice' AND EXISTS (SELECT 1 FROM " + appUserDomains + " WHERE " + namedUserDomain + "))"
	}
	return "(" + q + ")"
}

func nethServiceCount(orgSet string) string {
	q := ""
	for i, src := range productAppSources(orgSet, " CROSS JOIN LATERAL "+appUserDomains) {
		if i > 0 {
			q += " UNION "
		}
		q += "SELECT DISTINCT a.system_id, d->>'name' AS domain " + src + " AND a.instance_of IN " + nethServiceApps + " AND " + namedUserDomain
	}
	return "(SELECT COUNT(*) FROM (" + q + ") user_domains)"
}

// productsCount builds the three product columns for orgSet, in the order
// scanned by productsDest, aliased with the given suffix.
func productsCount(orgSet, suffix string) string {
	return nethServiceCount(orgSet) + " as products_nethservice" + suffix + ",\n\t\t\t" +
		nethSecurityCount(orgSet) + " as products_nethsecurity" + suffix + ",\n\t\t\t" +
		nethVoiceCount(orgSet) + " as products_nethvoice" + suffix
}

func productsDest(p *models.ProductCounts) []interface{} {
	return []interface{}{&p.NethService, &p.NethSecurity, &p.NethVoice}
}

// CountProducts returns the product counts of the given organizations.
// nil = every organization (owner), empty = none.
func CountProducts(orgIDs []string) (models.ProductCounts, error) {
	var out models.ProductCounts
	if orgIDs != nil && len(orgIDs) == 0 {
		return out, nil
	}

	orgSet := ""
	args := []interface{}{}
	if orgIDs != nil {
		orgSet = "SELECT unnest($1::text[])"
		args = append(args, pq.Array(orgIDs))
	}

	err := database.DB.QueryRow("SELECT "+productsCount(orgSet, ""), args...).Scan(productsDest(&out)...)
	if err != nil {
		return models.ProductCounts{}, fmt.Errorf("count products: %w", err)
	}
	return out, nil
}
