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
		{"matrix", "ghcr.io/nethserver/matrix", 2, ApplicationCertificationCommunity},
		{"jitsi", "ghcr.io/someone/jitsi", 1, ApplicationCertificationThirdParty},
		{"jitsi", "ghcr.io/someone/jitsi", 0, ApplicationCertificationThirdParty},
	}
	for _, c := range cases {
		app := &Application{InstanceOf: c.instanceOf, InventoryData: json.RawMessage(fmt.Sprintf(`{"certification_level": %d}`, c.level))}
		if c.source != "" {
			app.Source = &c.source
		}
		assert.Equal(t, c.want, app.CertificationStatus(), "%s %s level %d", c.instanceOf, c.source, c.level)
		assert.Equal(t, c.want, app.ToListItem().Certification)
	}

	assert.Equal(t, ApplicationCertificationThirdParty, (&Application{InstanceOf: "jitsi"}).CertificationStatus(), "no inventory data")
}
