/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultUIURL(t *testing.T) {
	assert.Equal(t, "https://ns.example.com/cluster-admin", DefaultUIURL(strPtr("ns8"), "ns.example.com"))
	assert.Equal(t, "https://fw.example.com:9090", DefaultUIURL(strPtr("nsec"), "fw.example.com"))
	assert.Equal(t, "", DefaultUIURL(nil, "fw.example.com"))
	assert.Equal(t, "", DefaultUIURL(strPtr("nsec"), ""))
	assert.Equal(t, "", DefaultUIURL(strPtr("other"), "x.example.com"))
}

func uiURLs(addresses []UIAddress) [][]string {
	out := make([][]string, 0, len(addresses))
	for _, a := range addresses {
		out = append(out, a.URLs)
	}
	return out
}

func boolPtr(b bool) *bool { return &b }

func TestUIAddresses(t *testing.T) {
	assert.Equal(t, [][]string{{"https://ns.example.com/cluster-admin"}}, uiURLs(UIAddresses(nil, strPtr("ns8"), "ns.example.com", nil)))
	assert.Equal(t, [][]string{{"https://fw.example.com:9090", "https://fw.example.com"}}, uiURLs(UIAddresses(nil, strPtr("nsec"), "fw.example.com", nil)))
	assert.Equal(t, [][]string{{"https://custom.example.org:8443"}}, uiURLs(UIAddresses(strPtr("https://custom.example.org:8443"), strPtr("nsec"), "fw.example.com", &UIAddressFacts{DefaultIPv4: "203.0.113.1"})))
	assert.Equal(t, [][]string{{"https://custom.example.org"}}, uiURLs(UIAddresses(strPtr("https://custom.example.org"), nil, "", nil)))
	assert.Nil(t, UIAddresses(nil, nil, "", nil))
	assert.Nil(t, UIAddresses(nil, strPtr("ns8"), "", nil))
}

func TestUIAddressesMultiWAN(t *testing.T) {
	facts := &UIAddressFacts{
		DefaultIPv4: "203.0.113.169",
		Port9090:    boolPtr(true),
		Port443:     boolPtr(true),
		WANs: []UIWAN{
			{Interface: "al_f1000", IP: "203.0.113.168"},
			{Interface: "f1000", IP: "198.51.100.207"},
			{Interface: "fttc", IP: "203.0.113.169"},
			{Interface: "nat", IP: "10.190.25.245"},
			{Interface: "cgnat", IP: "100.64.1.1"},
			{Interface: "anon", IP: "anon-0123456789abcdef"},
		},
	}
	got := UIAddresses(nil, strPtr("nsec"), "fw.example.com", facts)
	assert.Equal(t, []UIAddress{
		{Source: UIAddressSourceFQDN, Host: "fw.example.com", URLs: []string{"https://fw.example.com:9090", "https://fw.example.com"}},
		{Source: UIAddressSourcePublicIP, Host: "203.0.113.169", URLs: []string{"https://203.0.113.169:9090", "https://203.0.113.169"}},
		{Source: UIAddressSourceWAN, Host: "203.0.113.168", Interface: "al_f1000", URLs: []string{"https://203.0.113.168:9090", "https://203.0.113.168"}},
		{Source: UIAddressSourceWAN, Host: "198.51.100.207", Interface: "f1000", URLs: []string{"https://198.51.100.207:9090", "https://198.51.100.207"}},
	}, got)
}

func TestUIAddressesPorts(t *testing.T) {
	only443 := &UIAddressFacts{Port9090: boolPtr(false), Port443: boolPtr(true)}
	assert.Equal(t, [][]string{{"https://fw.example.com"}}, uiURLs(UIAddresses(nil, strPtr("nsec"), "fw.example.com", only443)))
	none := &UIAddressFacts{Port9090: boolPtr(false), Port443: boolPtr(false)}
	assert.Equal(t, [][]string{{"https://fw.example.com:9090", "https://fw.example.com"}}, uiURLs(UIAddresses(nil, strPtr("nsec"), "fw.example.com", none)))
}

func TestUIAddressesWithoutFQDN(t *testing.T) {
	got := UIAddresses(nil, strPtr("nsec"), "", &UIAddressFacts{DefaultIPv4: "203.0.113.1", Port9090: boolPtr(true)})
	assert.Equal(t, [][]string{{"https://203.0.113.1:9090"}}, uiURLs(got))
}

func TestNormalizeUIURL(t *testing.T) {
	ns8 := strPtr("ns8")
	tests := []struct {
		name    string
		raw     string
		want    *string
		wantErr bool
	}{
		{"empty goes back to the default", "  ", nil, false},
		{"the default is not stored", "https://ns.example.com/cluster-admin", nil, false},
		{"a custom https address", " https://ns.example.org:8443/cluster-admin ", strPtr("https://ns.example.org:8443/cluster-admin"), false},
		{"http is accepted", "http://192.0.2.10:9090", strPtr("http://192.0.2.10:9090"), false},
		{"no scheme", "ns.example.org/cluster-admin", nil, true},
		{"another scheme", "javascript:alert(1)", nil, true},
		{"no host", "https:///cluster-admin", nil, true},
		{"credentials", "https://user:pass@ns.example.org", nil, true},
		{"too long", "https://ns.example.org/" + strings.Repeat("a", MaxUIURLLength), nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeUIURL(tt.raw, ns8, "ns.example.com")
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrInvalidUIURL)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
