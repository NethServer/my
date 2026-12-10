/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package models

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// MaxUIURLLength matches the systems.ui_url column.
const MaxUIURLLength = 2048

// ErrInvalidUIURL is returned for a web interface address that is not an
// absolute http(s) URL with a host.
var ErrInvalidUIURL = errors.New("invalid")

// DefaultUIURL is the address the web interface of a system answers on when
// nobody set another one: it follows the FQDN of the latest inventory. Empty
// when the type or the FQDN is not known yet. The frontend derives the same
// address in getDefaultUiUrl, for the helper text of the edit drawer.
func DefaultUIURL(systemType *string, fqdn string) string {
	if systemType == nil || fqdn == "" {
		return ""
	}
	switch *systemType {
	case "ns8":
		return fmt.Sprintf("https://%s/cluster-admin", fqdn)
	case "nsec":
		return fmt.Sprintf("https://%s:9090", fqdn)
	}
	return ""
}

// Where a web interface address comes from.
const (
	UIAddressSourceCustom   = "custom"
	UIAddressSourceFQDN     = "fqdn"
	UIAddressSourcePublicIP = "public_ip"
	UIAddressSourceWAN      = "wan"
)

// MaxUIAddresses caps the addresses offered and probed for one system.
const MaxUIAddresses = 8

// UIWAN is a WAN interface of a NethSecurity and its IPv4 address.
type UIWAN struct {
	Interface string
	IP        string
}

// UIAddressFacts is what the latest NethSecurity inventory tells about where
// its web interface can be reached. A nil port flag means unknown.
type UIAddressFacts struct {
	DefaultIPv4 string
	Port9090    *bool
	Port443     *bool
	WANs        []UIWAN
}

// UIAddress is one address the web interface may answer at: URLs lists the
// ports to try, in order, the first being the one to open when none answers.
type UIAddress struct {
	Source    string
	Host      string
	Interface string
	URLs      []string
}

// UIAddresses lists the addresses of the web interface of a system, in order
// of preference. A custom address is the only one: the admin set it because
// the others do not open the system. Otherwise the FQDN comes first, then, for
// NethSecurity, the public IP and the public address of each WAN: the host
// name set on a firewall is often a short or internal one, unknown to the
// public DNS.
func UIAddresses(customURL *string, systemType *string, fqdn string, facts *UIAddressFacts) []UIAddress {
	if customURL != nil && *customURL != "" {
		host := ""
		if parsed, err := url.Parse(*customURL); err == nil {
			host = parsed.Hostname()
		}
		return []UIAddress{{Source: UIAddressSourceCustom, Host: host, URLs: []string{*customURL}}}
	}
	if systemType == nil {
		return nil
	}

	switch *systemType {
	case "ns8":
		if fqdn == "" {
			return nil
		}
		return []UIAddress{{Source: UIAddressSourceFQDN, Host: fqdn, URLs: []string{DefaultUIURL(systemType, fqdn)}}}
	case "nsec":
	default:
		return nil
	}

	ports := nsecUIPorts(facts)
	seen := map[string]bool{}
	var addresses []UIAddress
	add := func(source, host, iface string) {
		key := strings.ToLower(host)
		if host == "" || seen[key] || len(addresses) >= MaxUIAddresses {
			return
		}
		seen[key] = true
		urls := make([]string, 0, len(ports))
		for _, port := range ports {
			urls = append(urls, nsecUIURL(host, port))
		}
		addresses = append(addresses, UIAddress{Source: source, Host: host, Interface: iface, URLs: urls})
	}

	add(UIAddressSourceFQDN, fqdn, "")
	if facts != nil {
		if isPublicIPv4(facts.DefaultIPv4) {
			add(UIAddressSourcePublicIP, facts.DefaultIPv4, "")
		}
		for _, wan := range facts.WANs {
			if isPublicIPv4(wan.IP) {
				add(UIAddressSourceWAN, wan.IP, wan.Interface)
			}
		}
	}
	return addresses
}

// nsecUIPorts are the ports the NethSecurity web interface is enabled on: the
// inventory tells them, older ones do not, and then both are tried.
func nsecUIPorts(facts *UIAddressFacts) []int {
	if facts != nil && (facts.Port9090 != nil || facts.Port443 != nil) {
		var ports []int
		if facts.Port9090 != nil && *facts.Port9090 {
			ports = append(ports, 9090)
		}
		if facts.Port443 != nil && *facts.Port443 {
			ports = append(ports, 443)
		}
		if len(ports) > 0 {
			return ports
		}
	}
	return []int{9090, 443}
}

func nsecUIURL(host string, port int) string {
	if port == 443 {
		return fmt.Sprintf("https://%s", host)
	}
	return fmt.Sprintf("https://%s:%d", host, port)
}

// isPublicIPv4 tells an address worth offering from a private, NATed or
// anonymized one. The reachability probe checks again before connecting.
func isPublicIPv4(value string) bool {
	ip := net.ParseIP(strings.TrimSpace(value)).To4()
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	return !cgnatRange.Contains(ip)
}

var cgnatRange = &net.IPNet{IP: net.IPv4(100, 64, 0, 0).To4(), Mask: net.CIDRMask(10, 32)}

// NormalizeUIURL validates the address an admin entered for the web interface
// and returns what to store: nil for an empty value or for the default
// address, so that the system keeps following its FQDN.
func NormalizeUIURL(raw string, systemType *string, fqdn string) (*string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, nil
	}
	if len(value) > MaxUIURLLength {
		return nil, ErrInvalidUIURL
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" || parsed.User != nil {
		return nil, ErrInvalidUIURL
	}
	if value == DefaultUIURL(systemType, fqdn) {
		return nil, nil
	}
	return &value, nil
}

// SystemUIAddress is an address of the web interface with the outcome of the
// reachability check.
type SystemUIAddress struct {
	URL       string `json:"url"`
	Source    string `json:"source"`
	Host      string `json:"host"`
	Interface string `json:"interface,omitempty"`
	Reachable bool   `json:"reachable"`
}

// SystemReachability is the outcome of the reachability check: URL is the
// first address that answered, else the first one.
type SystemReachability struct {
	Reachable bool              `json:"reachable"`
	URL       string            `json:"url"`
	Addresses []SystemUIAddress `json:"addresses"`
}
