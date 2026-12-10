/*
 * Copyright (C) 2026 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */

package initcmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nethesis/my/sync/internal/client"
)

// fakeLogto answers the token request, the search of users and their creation
func fakeLogto(t *testing.T, users []map[string]interface{}, createStatus int, createBody string) (*client.LogtoClient, *[]map[string]interface{}) {
	t.Helper()
	var created []map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/oidc/token":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"access_token": "test-token", "expires_in": 3600})
		case r.Method == http.MethodGet && r.URL.Path == "/api/users":
			_ = json.NewEncoder(w).Encode(users)
		case r.Method == http.MethodPost && r.URL.Path == "/api/users":
			var body map[string]interface{}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			created = append(created, body)
			w.WriteHeader(createStatus)
			_, _ = w.Write([]byte(createBody))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return client.NewLogtoClient(server.URL, "id", "secret"), &created
}

func TestEnsureOwnerUserCreatesMissingOwner(t *testing.T) {
	c, created := fakeLogto(t, []map[string]interface{}{}, http.StatusOK, `{"id":"u1"}`)

	ok, err := EnsureOwnerUser(c, "owner", "owner@example.com", "Company Owner", "s3cret!")

	require.NoError(t, err)
	assert.True(t, ok)
	require.Len(t, *created, 1)
	assert.Equal(t, map[string]interface{}{
		"username":     "owner",
		"primaryEmail": "owner@example.com",
		"name":         "Company Owner",
		"password":     "s3cret!",
	}, (*created)[0])
}

func TestEnsureOwnerUserKeepsExistingOwner(t *testing.T) {
	c, created := fakeLogto(t, []map[string]interface{}{{"id": "u1", "username": "owner"}}, http.StatusOK, `{}`)

	ok, err := EnsureOwnerUser(c, "owner", "owner@example.com", "Company Owner", "s3cret!")

	require.NoError(t, err)
	assert.False(t, ok)
	assert.Empty(t, *created)
}

func TestEnsureOwnerUserUsernameTaken(t *testing.T) {
	// the search missed the owner, the creation finds it
	c, _ := fakeLogto(t, []map[string]interface{}{}, http.StatusUnprocessableEntity,
		`{"code":"user.username_already_in_use","message":"This username is already in use."}`)

	ok, err := EnsureOwnerUser(c, "owner", "owner@example.com", "Company Owner", "s3cret!")

	require.NoError(t, err)
	assert.False(t, ok)
}

func TestEnsureOwnerUserEmailTaken(t *testing.T) {
	c, _ := fakeLogto(t, []map[string]interface{}{}, http.StatusUnprocessableEntity,
		`{"code":"user.email_already_in_use","message":"This email is associated with an existing account."}`)

	_, err := EnsureOwnerUser(c, "owner", "owner@example.com", "Company Owner", "s3cret!")

	assert.Error(t, err)
}
