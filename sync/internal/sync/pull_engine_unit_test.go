/*
 * Copyright (C) 2026 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */

package sync

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/nethesis/my/sync/internal/client"
)

func TestIsUserInOwnerOrganization(t *testing.T) {
	cases := []struct {
		name string
		orgs []client.UserOrganization
		want bool
	}{
		{"no organization", nil, false},
		{"partner organization", []client.UserOrganization{{ID: "d1", Name: "Acme"}}, false},
		{"owner organization", []client.UserOrganization{{ID: "o1", Name: "Owner"}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isUserInOwnerOrganization(tc.orgs); got != tc.want {
				t.Errorf("isUserInOwnerOrganization() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHoldsOwnerUserRole(t *testing.T) {
	cases := []struct {
		name        string
		roleIDs     []string
		ownerRoleID string
		want        bool
	}{
		{"bootstrap owner", []string{"r-owner"}, "r-owner", true},
		{"staff member", []string{"r-staff"}, "r-owner", false},
		{"no roles", nil, "r-owner", false},
		{"tenant without an Owner role", []string{"r-staff"}, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := holdsOwnerUserRole(tc.roleIDs, tc.ownerRoleID); got != tc.want {
				t.Errorf("holdsOwnerUserRole() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsLogtoUserSuspended(t *testing.T) {
	cases := []struct {
		name string
		user map[string]interface{}
		want bool
	}{
		{"suspended", map[string]interface{}{"isSuspended": true}, true},
		{"active", map[string]interface{}{"isSuspended": false}, false},
		{"field missing", map[string]interface{}{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isLogtoUserSuspended(tc.user); got != tc.want {
				t.Errorf("isLogtoUserSuspended() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAddPullOperationCountsFailures(t *testing.T) {
	e := &PullEngine{}
	result := &PullResult{}
	e.addPullOperation(result, "user", "create", "alice", "Created user alice", false, nil)
	if len(result.Errors) != 0 {
		t.Fatalf("a successful operation added errors: %v", result.Errors)
	}
	e.addPullOperation(result, "user", "create/update", "bob", "Process user bob", false, errors.New("no roles"))
	if len(result.Errors) != 1 || result.Errors[0] != "user bob: no roles" {
		t.Fatalf("Errors = %v, want [user bob: no roles]", result.Errors)
	}
	if len(result.Operations) != 2 || result.Operations[1].Success {
		t.Fatalf("the failed operation is not recorded as failed: %+v", result.Operations)
	}
}

func TestLogtoCreatedAt(t *testing.T) {
	fallback := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := logtoCreatedAt(0, fallback); !got.Equal(fallback) {
		t.Errorf("missing createdAt: got %v, want the fallback %v", got, fallback)
	}
	var org client.LogtoOrganization
	if err := json.Unmarshal([]byte(`{"id":"o1","name":"n","createdAt":1765965600123}`), &org); err != nil {
		t.Fatal(err)
	}
	want := time.UnixMilli(1765965600123)
	if got := logtoCreatedAt(org.CreatedAt, fallback); !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
