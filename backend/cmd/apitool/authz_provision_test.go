/*
 * Copyright (C) 2026 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */

package main

import "testing"

func TestPickOrgToAdopt(t *testing.T) {
	cases := []struct {
		name    string
		matches []OrgMatch
		parent  string
		want    int
	}{
		{"none", nil, "p1", -1},
		{"only one, right parent", []OrgMatch{{LogtoID: "a", CreatedBy: "p1"}}, "p1", 0},
		{"only one, wrong parent", []OrgMatch{{LogtoID: "a", CreatedBy: "p2"}}, "p1", -1},
		{
			"stale copies: the newest under the parent wins",
			[]OrgMatch{
				{LogtoID: "old", CreatedBy: "p1", CreatedAt: "2026-10-01T00:00:00Z"},
				{LogtoID: "new", CreatedBy: "p1", CreatedAt: "2026-12-01T00:00:00Z"},
				{LogtoID: "mid", CreatedBy: "p1", CreatedAt: "2026-11-01T00:00:00Z"},
			},
			"p1", 1,
		},
		{
			"a newer copy elsewhere is not adopted",
			[]OrgMatch{
				{LogtoID: "here", CreatedBy: "p1", CreatedAt: "2026-10-01T00:00:00Z"},
				{LogtoID: "moved", CreatedBy: "p2", CreatedAt: "2026-12-01T00:00:00Z"},
			},
			"p1", 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pickOrgToAdopt(tc.matches, tc.parent); got != tc.want {
				t.Errorf("pickOrgToAdopt() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestUserFixes(t *testing.T) {
	cases := []struct {
		name  string
		state UserState
		want  userDrift
	}{
		{"as the fixture says", UserState{OrgID: "o1", Roles: []string{"Admin"}}, userDrift{}},
		{"in another organization", UserState{OrgID: "o2", Roles: []string{"Admin"}}, userDrift{wrongOrg: true}},
		{"another role", UserState{OrgID: "o1", Roles: []string{"Reader"}}, userDrift{roles: true}},
		{"an extra role", UserState{OrgID: "o1", Roles: []string{"Admin", "Support"}}, userDrift{roles: true}},
		{"no role", UserState{OrgID: "o1"}, userDrift{roles: true}},
		{"suspended", UserState{OrgID: "o1", Roles: []string{"Admin"}, Suspended: true}, userDrift{reactivate: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := userFixes(&tc.state, "o1", "Admin"); got != tc.want {
				t.Errorf("userFixes() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
