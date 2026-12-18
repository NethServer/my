/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package local

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nethesis/my/backend/entities"
	"github.com/nethesis/my/backend/models"
)

func TestMarkRestrictedSystems(t *testing.T) {
	note := "internal"
	label := "rack-3"
	data := []byte(`{"has_errors":true}`)
	own := &models.Application{ID: "a1", SystemID: "sys-own", Notes: &note, NodeLabel: &label, BackupData: data, ServicesData: data}
	saas := &models.Application{ID: "a2", SystemID: "sys-saas", Notes: &note, NodeLabel: &label, BackupData: data, ServicesData: data}

	markRestrictedSystems([]*models.Application{own, saas}, entities.NewApplicationScope([]string{"sys-own"}, []string{"org-1"}))
	assert.False(t, own.SystemRestricted, "a system of the hierarchy stays linked")
	assert.True(t, saas.SystemRestricted, "an application seen only through its assignment hides its system")
	assert.True(t, saas.ToListItem().SystemRestricted, "the list response carries the flag")
	assert.NotNil(t, own.Notes, "the hosting hierarchy reads the notes")
	assert.Nil(t, saas.Notes, "notes stay with the hosting system's hierarchy")
	assert.NotNil(t, own.NodeLabel)
	assert.NotNil(t, own.BackupData)
	assert.Nil(t, saas.NodeLabel, "the node label is the hosting hierarchy's")
	assert.Nil(t, saas.BackupData, "backup data describes the hosting system")
	assert.Nil(t, saas.ServicesData, "services data describes the hosting system")

	global := &models.Application{ID: "a3", SystemID: "sys-saas"}
	markRestrictedSystems([]*models.Application{global}, nil)
	assert.False(t, global.SystemRestricted, "global roles open every system")
}
