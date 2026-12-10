/*
 * Copyright (C) 2026 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */

package initcmd

import (
	"fmt"
	"strings"

	"github.com/nethesis/my/sync/internal/client"
	"github.com/nethesis/my/sync/internal/logger"
)

// EnsureOwnerUser creates the owner user with the given password when the
// tenant has none, as after the periodic purge of the users of a Logto
// development tenant. An existing owner is left as it is, password included.
// It reports whether the user was created.
func EnsureOwnerUser(logtoClient *client.LogtoClient, username, email, displayName, password string) (bool, error) {
	if _, err := logtoClient.GetUserByUsername(username); err == nil {
		logger.Info("User '%s' already exists, left as it is", username)
		return false, nil
	}

	// the lookup fails both when the user is missing and when the request
	// does: the creation tells the two apart
	_, err := logtoClient.CreateUser(map[string]interface{}{
		"username":     username,
		"primaryEmail": email,
		"name":         displayName,
		"password":     password,
	})
	if err != nil {
		// only the username: an email in use by another user is an error
		if strings.Contains(err.Error(), "username_already_in_use") {
			logger.Info("User '%s' already exists, left as it is", username)
			return false, nil
		}
		return false, fmt.Errorf("failed to create user '%s': %w", username, err)
	}

	logger.Info("Created user '%s'", username)
	return true, nil
}
