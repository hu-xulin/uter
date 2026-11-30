/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/uter-ai/uter/common"
)

// UterRouteGatewayPolicyOption is the administrator-controlled authorization
// record for a self-hosted Uter Route compatible gateway. A private endpoint
// is never accepted merely because an operator typed it into a channel field.
const UterRouteGatewayPolicyOption = "UterRouteCustomGatewayPolicy"

// UterRouteGatewayPolicy restricts which self-hosted endpoints may be used as
// an Uter Route catalogue. CIDRs and ports are allowlists; an enabled policy
// with no entries authorizes nothing.
type UterRouteGatewayPolicy struct {
	Enabled      bool     `json:"enabled"`
	AllowedCIDRs []string `json:"allowed_cidrs"`
	AllowedPorts []int    `json:"allowed_ports"`
}

// LoadUterRouteGatewayPolicy reads the current authorization record.
func LoadUterRouteGatewayPolicy() *UterRouteGatewayPolicy {
	raw := strings.TrimSpace(common.GetOption(UterRouteGatewayPolicyOption))
	if raw == "" {
		return nil
	}
	var policy UterRouteGatewayPolicy
	if err := common.Unmarshal([]byte(raw), &policy); err != nil {
		return nil
	}
	return &policy
}

// isPrivateUterRouteIP reports whether an address is outside the public
// Internet. It covers RFC1918, loopback, link-local, IPv6 ULA and the known
// cloud instance-metadata addresses.
func isPrivateUterRouteIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if isBlockedUpstreamHost(ip.String()) {
		return true
	}
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() ||
		ip.Equal(net.ParseIP("100.100.100.200")) || ip.Equal(net.ParseIP("fd00:ec2::254"))
}

func upstreamCandidateIPs(host string) ([]net.IP, error) {
	trimmed := strings.TrimSuffix(strings.TrimSpace(host), ".")
	if trimmed == "" {
		return nil, errors.New("upstream endpoint has no host")
	}
	if literal := net.ParseIP(trimmed); literal != nil {
		return []net.IP{literal}, nil
	}
	resolved, err := net.DefaultResolver.LookupIPAddr(context.Background(), trimmed)
	if err != nil || len(resolved) == 0 {
		return nil, fmt.Errorf("unable to resolve upstream host %q", trimmed)
	}
	ips := make([]net.IP, 0, len(resolved))
	for _, candidate := range resolved {
		ips = append(ips, candidate.IP)
	}
	return ips, nil
}

func gatewayPolicyAllows(policy *UterRouteGatewayPolicy, ip net.IP, port string) bool {
	if policy == nil || !policy.Enabled {
		return false
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		return false
	}
	portOK := false
	for _, allowed := range policy.AllowedPorts {
		if allowed == portNumber {
			portOK = true
			break
		}
	}
	if !portOK {
		return false
	}
	for _, cidr := range policy.AllowedCIDRs {
		_, network, err := net.ParseCIDR(strings.TrimSpace(cidr))
		if err != nil {
			continue
		}
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// ValidateUterRouteFetchEndpoint is the SSRF boundary for Uter Route catalogue
// fetches. The configured deployment endpoint is the only legal target. A
// public HTTPS endpoint is accepted directly; a private or plain-HTTP endpoint
// is treated as a self-hosted gateway and requires an explicit administrator
// policy with a matching address and port.
func ValidateUterRouteFetchEndpoint(raw string) error {
	if !IsUterRouteEndpoint(raw) {
		return errors.New("Uter Route fetch requires the configured endpoint")
	}
	parsed, err := validateUpstreamEndpoint(raw)
	if err != nil {
		return err
	}
	host := strings.TrimSuffix(parsed.Hostname(), ".")
	ips, err := upstreamCandidateIPs(host)
	if err != nil {
		return err
	}
	publicHTTPS := strings.EqualFold(parsed.Scheme, "https") &&
		net.ParseIP(host) == nil && !isPrivateUpstreamHostName(host)
	if publicHTTPS {
		for _, ip := range ips {
			if isPrivateUterRouteIP(ip) {
				return fmt.Errorf("official Uter Route endpoint %q resolves to a blocked address", host)
			}
		}
		return nil
	}
	policy := LoadUterRouteGatewayPolicy()
	port := effectiveUpstreamPort(parsed)
	for _, ip := range ips {
		if !gatewayPolicyAllows(policy, ip, port) {
			return fmt.Errorf(
				"self-hosted Uter Route endpoint %s:%s is not authorized by the gateway allowlist", host, port)
		}
	}
	return nil
}

func isPrivateUpstreamHostName(host string) bool {
	lower := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	switch lower {
	case "localhost", "metadata", "metadata.google.internal", "instance-data":
		return true
	}
	return strings.HasSuffix(lower, ".localhost") || strings.HasSuffix(lower, ".internal")
}

// validateUterRouteFetchURL is a small adapter so the policy can be applied to
// an already parsed URL in one place.
func validateUterRouteFetchURL(parsed *url.URL) error {
	if parsed == nil {
		return errors.New("upstream request has no URL")
	}
	return ValidateUterRouteFetchEndpoint(parsed.String())
}
