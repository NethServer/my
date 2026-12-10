/*
 * Copyright (C) 2026 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */

package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/nethesis/my/sync/internal/cli/initcmd"
	"github.com/nethesis/my/sync/internal/cli/syncmd"
	"github.com/nethesis/my/sync/internal/logger"
)

var (
	ensureOwnerUsername    string
	ensureOwnerDisplayName string
)

var ensureOwnerCmd = &cobra.Command{
	Use:   "ensure-owner",
	Short: "Create the owner user when the tenant has none",
	Long: `Create the owner user, with its Owner user role and its membership of the
Owner organization, when the tenant has none. An existing owner is left as it is.

Meant for a Logto development tenant, which deletes its users every three
months: the end-to-end suite recreates its owner with known credentials, so
that the secrets it signs in with stay valid.

The email and the password come from the environment, never from a flag, so
that the password does not show in the process list:

  OWNER_EMAIL=owner@example.com OWNER_PASSWORD=... sync ensure-owner`,
	RunE: runEnsureOwner,
}

func init() {
	rootCmd.AddCommand(ensureOwnerCmd)
	ensureOwnerCmd.Flags().StringVar(&ensureOwnerUsername, "owner-username", "owner", "Owner user username")
	ensureOwnerCmd.Flags().StringVar(&ensureOwnerDisplayName, "owner-name", "Company Owner", "Owner user display name")
}

func runEnsureOwner(cmd *cobra.Command, args []string) error {
	if err := validateEnvironment(); err != nil {
		return fmt.Errorf("environment validation failed: %w", err)
	}
	email := os.Getenv("OWNER_EMAIL")
	password := os.Getenv("OWNER_PASSWORD")
	if email == "" || password == "" {
		return fmt.Errorf("OWNER_EMAIL and OWNER_PASSWORD must be set")
	}

	logtoClient, err := syncmd.CreateLogtoClient()
	if err != nil {
		return err
	}

	if _, err := initcmd.EnsureOwnerUser(logtoClient, ensureOwnerUsername, email, ensureOwnerDisplayName, password); err != nil {
		return err
	}

	// run also for an existing owner, so that a previous run that created the
	// user and then failed is completed: each step skips what is already there
	if err := initcmd.SyncBasicConfiguration(logtoClient, ensureOwnerUsername); err != nil {
		return fmt.Errorf("failed to configure the owner user: %w", err)
	}

	logger.Info("Owner user ready")
	return nil
}
