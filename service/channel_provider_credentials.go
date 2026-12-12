package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/uter-ai/uter/common"
)

// Channel-provider connection settings are stored as individual option keys so
// the existing option API can mask secrets and skip masked write-backs without
// introducing a second credential lifecycle.
const (
	ChannelProviderFeaturedPrefix     = "channel_provider.featured"
	ChannelProviderSubscriptionPrefix = "channel_provider.subscription"
	// Uter-Claude / Uter-GPT 是独立品牌渠道：各自保存上游凭据与充值成本率，
	// 不共用 subscription 分组，也不迁移历史 subscription 数据。
	ChannelProviderUterClaudePrefix = "channel_provider.uterclaude"
	ChannelProviderUterGPTPrefix    = "channel_provider.utergpt"
	// Uter-Bailian 是独立品牌渠道：不共用 bailian 分组，独立保存上游凭据。
	ChannelProviderUterBailianPrefix = "channel_provider.uterbailian"

	ChannelProviderFeaturedLoginURLOption     = ChannelProviderFeaturedPrefix + ".login_url"
	ChannelProviderFeaturedUsernameOption     = ChannelProviderFeaturedPrefix + ".username"
	ChannelProviderFeaturedPasswordOption     = ChannelProviderFeaturedPrefix + ".password"
	ChannelProviderFeaturedAPIKeyOption       = ChannelProviderFeaturedPrefix + ".api_key"
	ChannelProviderFeaturedAPIURLOption       = ChannelProviderFeaturedPrefix + ".api_url"
	ChannelProviderSubscriptionLoginURLOption = ChannelProviderSubscriptionPrefix + ".login_url"
	ChannelProviderSubscriptionUsernameOption = ChannelProviderSubscriptionPrefix + ".username"
	ChannelProviderSubscriptionPasswordOption = ChannelProviderSubscriptionPrefix + ".password"
	ChannelProviderSubscriptionAPIKeyOption   = ChannelProviderSubscriptionPrefix + ".api_key"
	ChannelProviderSubscriptionAPIURLOption   = ChannelProviderSubscriptionPrefix + ".api_url"
	ChannelProviderUterClaudeLoginURLOption   = ChannelProviderUterClaudePrefix + ".login_url"
	ChannelProviderUterClaudeUsernameOption   = ChannelProviderUterClaudePrefix + ".username"
	ChannelProviderUterClaudePasswordOption   = ChannelProviderUterClaudePrefix + ".password"
	ChannelProviderUterClaudeAPIKeyOption     = ChannelProviderUterClaudePrefix + ".api_key"
	ChannelProviderUterClaudeAPIURLOption     = ChannelProviderUterClaudePrefix + ".api_url"
	ChannelProviderUterGPTLoginURLOption      = ChannelProviderUterGPTPrefix + ".login_url"
	ChannelProviderUterGPTUsernameOption      = ChannelProviderUterGPTPrefix + ".username"
	ChannelProviderUterGPTPasswordOption      = ChannelProviderUterGPTPrefix + ".password"
	ChannelProviderUterGPTAPIKeyOption        = ChannelProviderUterGPTPrefix + ".api_key"
	ChannelProviderUterGPTAPIURLOption        = ChannelProviderUterGPTPrefix + ".api_url"
	ChannelProviderUterBailianLoginURLOption  = ChannelProviderUterBailianPrefix + ".login_url"
	ChannelProviderUterBailianUsernameOption  = ChannelProviderUterBailianPrefix + ".username"
	ChannelProviderUterBailianPasswordOption  = ChannelProviderUterBailianPrefix + ".password"
	ChannelProviderUterBailianAPIKeyOption    = ChannelProviderUterBailianPrefix + ".api_key"
	ChannelProviderUterBailianAPIURLOption    = ChannelProviderUterBailianPrefix + ".api_url"
	// AccessKey authenticates Model Studio OpenAPI for the Uter-Bailian brand.
	ChannelProviderUterBailianAccessKeyIDOption     = ChannelProviderUterBailianPrefix + ".access_key_id"
	ChannelProviderUterBailianAccessKeySecretOption = ChannelProviderUterBailianPrefix + ".access_key_secret"
)

const (
	// ChannelProviderCredentialSlotsOption holds the non-secret slot metadata for
	// one provider: id, group, add mode and rotation strategy. Keys are stored in
	// a separate option per slot so the existing secret masking/reveal pipeline
	// keeps working.
	ChannelProviderCredentialSlotsOption = ".credential_slots"
	channelProviderSlotAPIKeyOptionFmt   = "%s.slot_%s_api_key"
	ChannelProviderMaxCredentialSlots    = 20
)

var channelProviderSlotIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ChannelProviderCredentialSlot is one saved group/key-kind row from System
// Settings → Channels. Mode follows the same three values as the create wizard:
// single, batch (one channel per key) and multi_to_single (one channel, rotated
// keys).
type ChannelProviderCredentialSlot struct {
	ID       string   `json:"id"`
	Group    string   `json:"group"`
	Label    string   `json:"label,omitempty"`
	Mode     string   `json:"mode"`
	Strategy string   `json:"strategy,omitempty"`
	Keys     []string `json:"-"`
}

func ChannelProviderCredentialSlotsOptionKey(prefix string) string {
	return prefix + ChannelProviderCredentialSlotsOption
}

func ChannelProviderSlotAPIKeyOption(prefix, id string) (string, bool) {
	if !channelProviderSlotIDPattern.MatchString(id) {
		return "", false
	}
	return fmt.Sprintf(channelProviderSlotAPIKeyOptionFmt, prefix, id), true
}

func normalizeChannelProviderSlotMode(mode string) string {
	switch mode {
	case "single", "batch", "multi_to_single":
		return mode
	default:
		return "single"
	}
}

func normalizeChannelProviderSlotStrategy(strategy string) string {
	switch strategy {
	case "random", "polling":
		return strategy
	default:
		return "random"
	}
}

// channelProviderSecretOptionKeys are the only keys a step-up proof may reveal
// in clear. Login URL and username are deliberately absent: they are not
// secrets and are supplied by GET /api/option/ in plain.
var channelProviderSecretOptionKeys = map[string]struct{}{
	ChannelProviderFeaturedPasswordOption:           {},
	ChannelProviderFeaturedAPIKeyOption:             {},
	ChannelProviderSubscriptionPasswordOption:       {},
	ChannelProviderSubscriptionAPIKeyOption:         {},
	ChannelProviderUterClaudePasswordOption:         {},
	ChannelProviderUterClaudeAPIKeyOption:           {},
	ChannelProviderUterGPTPasswordOption:            {},
	ChannelProviderUterGPTAPIKeyOption:              {},
	ChannelProviderUterBailianPasswordOption:        {},
	ChannelProviderUterBailianAPIKeyOption:          {},
	ChannelProviderUterBailianAccessKeyIDOption:     {},
	ChannelProviderUterBailianAccessKeySecretOption: {},
}

// IsChannelProviderSecretOptionKey reports whether an option key is a
// channel-provider credential that requires step-up verification to reveal.
func IsChannelProviderSecretOptionKey(key string) bool {
	if _, ok := channelProviderSecretOptionKeys[key]; ok {
		return true
	}
	for _, prefix := range []string{
		ChannelProviderFeaturedPrefix,
		ChannelProviderSubscriptionPrefix,
		ChannelProviderUterClaudePrefix,
		ChannelProviderUterGPTPrefix,
		ChannelProviderUterBailianPrefix,
	} {
		marker := prefix + ".slot_"
		if !strings.HasPrefix(key, marker) || !strings.HasSuffix(key, "_api_key") {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(key, marker), "_api_key")
		expected, valid := ChannelProviderSlotAPIKeyOption(prefix, id)
		if valid && key == expected {
			return true
		}
	}
	return false
}

// ChannelProviderCredentials is one provider's saved connection settings.
// Password and API key are plain here because callers are server-side flows;
// the browser only ever receives masked values unless a proof was approved.
type ChannelProviderCredentials struct {
	// LoginURL is ONLY the operator's console sign-in page for WorkBuddy's
	// secondary cross-check. It is never used to discover models or prices.
	LoginURL string
	Username string
	Password string
	APIKey   string
	// APIURL is the independent endpoint used to fetch the model catalogue and
	// prices. It is stored per provider as `<prefix>.api_url` and never falls
	// back to LoginURL: a console login page is not an API endpoint.
	APIURL string
	// AccessKeyID/AccessKeySecret are Bailian-only Model Studio OpenAPI
	// credentials. AccessKeySecret is the decrypted plaintext on the server;
	// the stored option remains an encrypted envelope.
	AccessKeyID     string
	AccessKeySecret string
	Slots           []ChannelProviderCredentialSlot
}

// SlotForGroup returns the saved slot whose upstream group/key kind matches the
// channel being created. A single saved slot also acts as the default because
// providers without a group catalogue still need one usable credential.
// System Settings may store either the upstream group key or the operator-facing
// group name in Group/Label, so both fields are identities, not display-only data.
func (c ChannelProviderCredentials) SlotForGroup(group string) (ChannelProviderCredentialSlot, bool) {
	group = strings.TrimSpace(group)
	for _, slot := range c.Slots {
		if group == "" || group == "default" {
			continue
		}
		if strings.TrimSpace(slot.Group) == group || strings.TrimSpace(slot.Label) == group {
			return slot, true
		}
	}
	// A provider without a group catalogue (Uter Route / Bailian) has no
	// meaningful upstream group. Its single saved row is the default credential.
	if (group == "" || group == "default") && len(c.Slots) == 1 {
		return c.Slots[0], true
	}
	return ChannelProviderCredentialSlot{}, false
}

// ResolveUterRouteSlotForGroup resolves the 优特-Router saved credential.
// Router has one feed slot and no billing-group catalogue; it must never read
// another channel's group directory.
func ResolveUterRouteSlotForGroup(credentials ChannelProviderCredentials, group string) (ChannelProviderCredentialSlot, bool) {
	return credentials.SlotForGroup(strings.TrimSpace(group))
}

// ResolveUterBailianSlotForGroup resolves the 优特-Bailian saved credential.
// Bailian has its own Model Studio settings and no xxapi.ai group catalogue.
func ResolveUterBailianSlotForGroup(credentials ChannelProviderCredentials, group string) (ChannelProviderCredentialSlot, bool) {
	return credentials.SlotForGroup(strings.TrimSpace(group))
}

// ResolveUterAPISlotForGroup resolves 优特-API saved credentials only through
// the 优特-API group catalogue. The wizard submits a group key while System
// Settings may store the display name; both identities are accepted, but only
// from this channel's own catalogue.
func ResolveUterAPISlotForGroup(
	ctx context.Context,
	credentials ChannelProviderCredentials,
	group string,
) (ChannelProviderCredentialSlot, bool) {
	group = strings.TrimSpace(group)
	if group == "" || group == "default" {
		return credentials.SlotForGroup(group)
	}
	if slot, ok := credentials.SlotForGroup(group); ok {
		return slot, true
	}
	if ctx == nil {
		ctx = context.Background()
	}
	groups, err := FetchUterAPIGroups(ctx)
	if err != nil {
		return ChannelProviderCredentialSlot{}, false
	}
	for _, candidate := range groups {
		key, name := strings.TrimSpace(candidate.Key), strings.TrimSpace(candidate.Name)
		if key != group && name != group {
			continue
		}
		for _, alias := range []string{key, name} {
			if alias != "" {
				if slot, ok := credentials.SlotForGroup(alias); ok {
					return slot, true
				}
			}
		}
	}
	return ChannelProviderCredentialSlot{}, false
}

// ResolveUterClaudeSlotForGroup resolves 优特-Claude saved credentials only
// through the 优特-Claude group catalogue. It must never consult 优特-API or
// 优特-GPT groups, even when their display names look similar.
func ResolveUterClaudeSlotForGroup(
	ctx context.Context,
	credentials ChannelProviderCredentials,
	group string,
) (ChannelProviderCredentialSlot, bool) {
	group = strings.TrimSpace(group)
	if group == "" || group == "default" {
		return credentials.SlotForGroup(group)
	}
	if slot, ok := credentials.SlotForGroup(group); ok {
		return slot, true
	}
	if ctx == nil {
		ctx = context.Background()
	}
	groups, err := FetchUterClaudeGroups(ctx)
	if err != nil {
		return ChannelProviderCredentialSlot{}, false
	}
	for _, candidate := range groups {
		key, name := strings.TrimSpace(candidate.Key), strings.TrimSpace(candidate.Name)
		if key != group && name != group {
			continue
		}
		for _, alias := range []string{key, name} {
			if alias != "" {
				if slot, ok := credentials.SlotForGroup(alias); ok {
					return slot, true
				}
			}
		}
	}
	return ChannelProviderCredentialSlot{}, false
}

// ResolveUterGPTSlotForGroup resolves 优特-GPT saved credentials only through
// the 优特-GPT group catalogue.
func ResolveUterGPTSlotForGroup(
	ctx context.Context,
	credentials ChannelProviderCredentials,
	group string,
) (ChannelProviderCredentialSlot, bool) {
	group = strings.TrimSpace(group)
	if group == "" || group == "default" {
		return credentials.SlotForGroup(group)
	}
	if slot, ok := credentials.SlotForGroup(group); ok {
		return slot, true
	}
	if ctx == nil {
		ctx = context.Background()
	}
	groups, err := FetchUterGPTGroups(ctx)
	if err != nil {
		return ChannelProviderCredentialSlot{}, false
	}
	for _, candidate := range groups {
		key, name := strings.TrimSpace(candidate.Key), strings.TrimSpace(candidate.Name)
		if key != group && name != group {
			continue
		}
		for _, alias := range []string{key, name} {
			if alias != "" {
				if slot, ok := credentials.SlotForGroup(alias); ok {
					return slot, true
				}
			}
		}
	}
	return ChannelProviderCredentialSlot{}, false
}

// ChannelProviderCredentialSlotMetadata reads the non-secret slot metadata for
// a provider. Malformed or oversized metadata is ignored rather than pruning
// saved keys: an operator must never lose credentials because of a bad edit.
func ChannelProviderCredentialSlotMetadata(prefix string) []ChannelProviderCredentialSlot {
	return ParseChannelProviderCredentialSlotMetadata(
		common.GetOption(ChannelProviderCredentialSlotsOptionKey(prefix)),
	)
}

// ParseChannelProviderCredentialSlotMetadata parses slot metadata from an
// option value. Callers that already hold OptionMapRWMutex (for example the
// derived mask view in GetOptions) must use this function instead of the
// locking helper above to avoid a self-deadlock.
func ParseChannelProviderCredentialSlotMetadata(rawValue string) []ChannelProviderCredentialSlot {
	raw := strings.TrimSpace(rawValue)
	if raw == "" || raw == "[]" || raw == "null" {
		return nil
	}
	var slots []ChannelProviderCredentialSlot
	if err := json.Unmarshal([]byte(raw), &slots); err != nil {
		return nil
	}
	if len(slots) == 0 {
		return nil
	}
	if len(slots) > ChannelProviderMaxCredentialSlots {
		slots = slots[:ChannelProviderMaxCredentialSlots]
	}
	seen := make(map[string]bool, len(slots))
	out := make([]ChannelProviderCredentialSlot, 0, len(slots))
	for _, slot := range slots {
		if !channelProviderSlotIDPattern.MatchString(slot.ID) || seen[slot.ID] {
			continue
		}
		seen[slot.ID] = true
		slot.Mode = normalizeChannelProviderSlotMode(slot.Mode)
		slot.Strategy = normalizeChannelProviderSlotStrategy(slot.Strategy)
		if slot.Mode != "multi_to_single" {
			slot.Strategy = ""
		}
		out = append(out, slot)
	}
	return out
}

// decryptStoredChannelProviderSecret reads a secret option that is stored as
// an encryption envelope. A corrupt envelope or rotated key fails closed: no
// plaintext is returned and no error text reaches the caller.
// DecryptStoredChannelProviderSecret is the controller-facing form of the
// fail-closed envelope reader used by the derived mask view and reveal APIs.
func DecryptStoredChannelProviderSecret(raw string) string {
	return decryptStoredChannelProviderSecret(raw)
}

func decryptStoredChannelProviderSecret(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !common.IsSecretEnvelope(raw) {
		return raw
	}
	plain, err := common.DecryptSecret(raw)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(plain)
}

// GetChannelProviderCredentials reads one provider group from options.
func GetChannelProviderCredentials(prefix string) ChannelProviderCredentials {
	credentials := ChannelProviderCredentials{
		LoginURL: strings.TrimSpace(common.GetOption(prefix + ".login_url")),
		Username: strings.TrimSpace(common.GetOption(prefix + ".username")),
		Password: strings.TrimSpace(common.GetOption(prefix + ".password")),
		APIKey:   strings.TrimSpace(common.GetOption(prefix + ".api_key")),
		APIURL:   strings.TrimSpace(common.GetOption(prefix + ".api_url")),
	}
	if prefix == ChannelProviderUterBailianPrefix {
		credentials.AccessKeyID = strings.TrimSpace(common.GetOption(prefix + ".access_key_id"))
		credentials.AccessKeySecret = decryptStoredChannelProviderSecret(
			common.GetOption(prefix + ".access_key_secret"),
		)
	}
	for _, slot := range ChannelProviderCredentialSlotMetadata(prefix) {
		optionKey, valid := ChannelProviderSlotAPIKeyOption(prefix, slot.ID)
		if !valid {
			continue
		}
		keys := make([]string, 0)
		for _, rawKey := range strings.Split(common.GetOption(optionKey), "\n") {
			key := strings.TrimSpace(rawKey)
			if key != "" {
				keys = append(keys, key)
			}
		}
		slot.Keys = keys
		credentials.Slots = append(credentials.Slots, slot)
	}
	return credentials
}

// FeaturedChannelProviderCredentials returns the Uter Route / Dreamrouter
// connection settings used when creating a channel from inside Uter.
func FeaturedChannelProviderCredentials() ChannelProviderCredentials {
	return GetChannelProviderCredentials(ChannelProviderFeaturedPrefix)
}

// UterBailianChannelProviderCredentials returns the independent Uter-Bailian
// connection settings used by brand type 68. It reads its own credential group
// and never falls back to the legacy bailian group.
func UterBailianChannelProviderCredentials() ChannelProviderCredentials {
	return GetChannelProviderCredentials(ChannelProviderUterBailianPrefix)
}

// SubscriptionChannelProviderCredentials returns the Uter-API connection
// settings. It follows the same create-time fill contract as Uter Select.
func SubscriptionChannelProviderCredentials() ChannelProviderCredentials {
	return GetChannelProviderCredentials(ChannelProviderSubscriptionPrefix)
}

// UterClaudeChannelProviderCredentials returns the independent Uter-Claude
// connection settings used by brand type 66.
func UterClaudeChannelProviderCredentials() ChannelProviderCredentials {
	return GetChannelProviderCredentials(ChannelProviderUterClaudePrefix)
}

// UterGPTChannelProviderCredentials returns the independent Uter-GPT
// connection settings used by brand type 67.
func UterGPTChannelProviderCredentials() ChannelProviderCredentials {
	return GetChannelProviderCredentials(ChannelProviderUterGPTPrefix)
}

// UterAPIChannelProviderCredentials returns only 优特-API credentials.
// 优特-API keeps the legacy subscription option group; no other channel may
// read or write it.
func UterAPIChannelProviderCredentials() ChannelProviderCredentials {
	return SubscriptionChannelProviderCredentials()
}
