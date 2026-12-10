package service

import (
	"encoding/json"
	"strings"

	"github.com/poise52/3x-ui/v3/internal/database/model"
	"github.com/poise52/3x-ui/v3/internal/util/common"
	"github.com/poise52/3x-ui/v3/internal/util/version"

	"gorm.io/gorm"
)

// inboundCanEnableTlsFlow mirrors the frontend's canEnableTlsFlow: xray-core runs Vision over
// TLS/REALITY on raw TCP, or inside VLESS encryption on any transport but XDRIVE (#7182).
func inboundCanEnableTlsFlow(protocol, streamSettings, settings string) bool {
	return inboundCanEnableTlsFlowIdx(protocol, streamSettings, settings, nil)
}

func inboundCanEnableTlsFlowIdx(protocol, streamSettings, settings string, idx *fastSettingsIndex) bool {
	if protocol != string(model.VLESS) {
		return false
	}
	var stream struct {
		Network  string `json:"network"`
		Security string `json:"security"`
	}
	_ = json.Unmarshal([]byte(streamSettings), &stream)
	if stream.Network == "xdrive" {
		return false
	}
	if stream.Network == "tcp" && (stream.Security == "tls" || stream.Security == "reality") {
		return true
	}
	if idx != nil {
		return idx.hasVlessEnc
	}
	return vlessEncryptionEnabled(settings)
}

// nodeEligibleProtocols mirrors the frontend's NODE_ELIGIBLE_PROTOCOLS. A sidecar
// protocol's row is local on the node it is pushed to, so that panel runs it.
var nodeEligibleProtocols = map[model.Protocol]bool{
	model.VLESS:     true,
	model.Hysteria:  true,
	model.WireGuard: true,
	model.TUIC:      true,
	model.MASQUE:    true,
}

// nodeProtocolFirstRelease is the panel release that introduced each protocol
// newer than node support itself; an older node would hand it to Xray as-is.
var nodeProtocolFirstRelease = map[model.Protocol]string{
	model.TUIC:      "v3.8.0",
	model.MASQUE:    "v3.9.1",
}

// checkNodeCanHostProtocol refuses assigning protocol to nodeID unless the
// protocol may live on a node and that node's panel is new enough to run it.
func checkNodeCanHostProtocol(db *gorm.DB, nodeID int, protocol model.Protocol) error {
	if !nodeEligibleProtocols[protocol] {
		return common.NewErrorf("%s inbounds cannot be assigned to a node", protocol)
	}
	firstRelease, ok := nodeProtocolFirstRelease[protocol]
	if !ok {
		return nil
	}
	var node model.Node
	if err := db.Select("id", "name", "panel_version").First(&node, nodeID).Error; err != nil {
		return err
	}
	if strings.TrimSpace(node.PanelVersion) == "" {
		return common.NewErrorf("node %q has not reported its panel version yet; %s inbounds need %s or newer",
			node.Name, protocol, firstRelease)
	}
	// A dev build reports "dev+<sha>": it tracks main, which carries every protocol.
	if cmp, ok := version.Compare(node.PanelVersion, firstRelease); ok && cmp < 0 {
		return common.NewErrorf("node %q runs panel %s; %s inbounds need %s or newer",
			node.Name, node.PanelVersion, protocol, firstRelease)
	}
	return nil
}

// vlessEncryptionEnabled reports whether a VLESS inbound has VLESS-level
// encryption (vlessenc / ML-KEM) configured. When enabled these fields hold a
// generated dotted string (e.g. "mlkem768x25519plus.native.0rtt.<key>"); "none"
// or empty means off. The value is never the literal "vlessenc" — that is the
// name of the `xray vlessenc` CLI subcommand, not a stored value.
//
// Both fields are checked: decryption is the authoritative server-side value
// xray-core reads, while encryption is stored by the panel for link generation.
// The ML-KEM/X25519 buttons set both, but accepting either keeps the gate
// working for inbounds configured via the API or raw JSON.
func vlessEncryptionEnabled(settings string) bool {
	if settings == "" {
		return false
	}
	if enc, dec, ok := scanTopLevelStringFields(settings, "encryption", "decryption"); ok {
		return vlessEncValueSet(enc) || vlessEncValueSet(dec)
	}
	var s struct {
		Encryption string `json:"encryption"`
		Decryption string `json:"decryption"`
	}
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		return false
	}
	return vlessEncValueSet(s.Encryption) || vlessEncValueSet(s.Decryption)
}

// vlessEncValueSet reports whether a VLESS encryption/decryption field holds a
// real (generated) value rather than the "none"/empty sentinel.
func vlessEncValueSet(v string) bool {
	return v != "" && v != "none"
}

// inboundCanHostFallbacks gates the settings.fallbacks injection.
// Xray only honors fallbacks on VLESS and Trojan inbounds carried over
// TCP transport with TLS or Reality security. This is intentionally stricter
// than inboundCanEnableTlsFlow (which also accepts any vlessenc stream): fallbacks
// are a raw-TCP-only feature.
func inboundCanHostFallbacks(ib *model.Inbound) bool {
	if ib == nil {
		return false
	}
	if ib.Protocol != model.VLESS {
		return false
	}
	if vlessDecryptionEnabled(ib.Settings) {
		return false
	}
	return streamSupportsFallbacks(ib.StreamSettings)
}

// streamSupportsFallbacks reports whether the stream is raw TCP carried over
// TLS or REALITY — the only transport Xray honors inbound fallbacks on (and the
// classic requirement for XTLS Vision before vlessenc).
func streamSupportsFallbacks(streamSettings string) bool {
	if streamSettings == "" {
		return false
	}
	var stream struct {
		Network  string `json:"network"`
		Security string `json:"security"`
	}
	if err := json.Unmarshal([]byte(streamSettings), &stream); err != nil {
		return false
	}
	if stream.Network != "tcp" {
		return false
	}
	return stream.Security == "tls" || stream.Security == "reality"
}

// validateClientConfigAllowedIPs checks the export-only [Peer] AllowedIPs that
// WireGuard .conf downloads carry (#7343, #7072).
func validateClientConfigAllowedIPs(protocol model.Protocol, settings string) error {
	if protocol != model.WireGuard {
		return nil
	}
	var parsed struct {
		ClientAllowedIPs string `json:"clientAllowedIPs"`
	}
	if json.Unmarshal([]byte(settings), &parsed) != nil {
		return nil
	}
	value := parsed.ClientAllowedIPs
	if strings.TrimSpace(value) == "" {
		return nil
	}
	if strings.ContainsAny(value, "\r\n\x00") {
		return common.NewError("clientAllowedIPs: control characters are not allowed")
	}
	for entry := range strings.SplitSeq(value, ",") {
		if _, ok := parseWireguardAllowedIP(entry); !ok {
			return common.NewErrorf("clientAllowedIPs: invalid entry %q", strings.TrimSpace(entry))
		}
	}
	return nil
}
