/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package local

import (
	"testing"

	"github.com/nethesis/my/backend/models"
	"github.com/stretchr/testify/assert"
)

func TestParseUIAddressFacts(t *testing.T) {
	ui := []byte(`{"luci": true, "port443": true, "port9090": false}`)
	networks := []byte(`{
		"eth0": {"name": "eth0", "props": {"zone": "lan", "ipaddr": "192.168.5.251", "interface": "LAN"}},
		"eth5": {"name": "eth5", "props": {"zone": "wan", "ipaddr": "198.51.100.82", "interface": "FTTC_BCK"}},
		"eth4": {"name": "eth4", "props": {"zone": "wan", "ipaddr": "198.51.100.207", "interface": "f1000"}},
		"eth6": {"name": "eth6", "props": {"zone": "wan", "ipaddr": "", "interface": "down"}}
	}`)
	facts := parseUIAddressFacts("203.0.113.169", ui, networks)
	assert.Equal(t, "203.0.113.169", facts.DefaultIPv4)
	assert.Equal(t, false, *facts.Port9090)
	assert.Equal(t, true, *facts.Port443)
	assert.Equal(t, []models.UIWAN{
		{Interface: "f1000", IP: "198.51.100.207"},
		{Interface: "FTTC_BCK", IP: "198.51.100.82"},
	}, facts.WANs)
}

func TestParseUIAddressFactsMissing(t *testing.T) {
	facts := parseUIAddressFacts("", nil, []byte(`not json`))
	assert.Nil(t, facts.Port9090)
	assert.Nil(t, facts.Port443)
	assert.Empty(t, facts.WANs)
}
