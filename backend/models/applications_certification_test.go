/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package models

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestApplicationCertificationStatus(t *testing.T) {
	cases := []struct {
		instanceOf, source string
		level              int
		want               string
	}{
		{"nethvoice", "ghcr.io/nethesis/nethvoice", 5, ApplicationCertificationCertified},
		{"collabora", "ghcr.io/someone/collabora", 4, ApplicationCertificationCertified},
		{"nethvoice", "ghcr.io/nethesis/nethvoice", 1, ApplicationCertificationUnofficialRepository},
		{"nethvoice", "ghcr.io/someone/nethvoice", 1, ApplicationCertificationUnofficialImage},
		{"nethvoice", "ghcr.io/nethesis/ghsa-pjp3/nethvoice", 1, ApplicationCertificationUnofficialImage},
		{"mail", "", 2, ApplicationCertificationUnofficialImage},
		{"matrix", "ghcr.io/nethserver/matrix", 2, ApplicationCertificationOther},
		{"collabora", "ghcr.io/someone/collabora", 3, ApplicationCertificationOther},
		{"jitsi", "ghcr.io/someone/jitsi", 1, ApplicationCertificationOther},
		{"jitsi", "ghcr.io/someone/jitsi", 0, ApplicationCertificationOther},
		// an unknown level says nothing about the image or the repository
		{"nethvoice", "ghcr.io/someone/nethvoice", 0, ApplicationCertificationOther},
		{"nethvoice", "ghcr.io/nethesis/nethvoice", 0, ApplicationCertificationOther},
	}
	for _, c := range cases {
		app := &Application{InstanceOf: c.instanceOf, InventoryData: json.RawMessage(fmt.Sprintf(`{"certification_level": %d}`, c.level))}
		if c.source != "" {
			app.Source = &c.source
		}
		assert.Equal(t, c.want, app.CertificationStatus(), "%s %s level %d", c.instanceOf, c.source, c.level)
		assert.Equal(t, c.want, app.ToListItem().Certification)
		assert.Equal(t, c.level, app.ToListItem().CertificationLevel)
		app.SetCertification()
		assert.Equal(t, c.want, app.Certification)
		assert.Equal(t, c.level, app.CertificationLevel)
	}

	noData := &Application{InstanceOf: "nethvoice"}
	assert.Equal(t, ApplicationCertificationOther, noData.CertificationStatus(), "no inventory data")
	assert.Equal(t, 0, noData.GetCertificationLevel(), "no inventory data")
	outOfRange := &Application{InstanceOf: "jitsi", InventoryData: json.RawMessage(`{"certification_level": 9}`)}
	assert.Equal(t, 0, outOfRange.GetCertificationLevel(), "level out of range")
}
