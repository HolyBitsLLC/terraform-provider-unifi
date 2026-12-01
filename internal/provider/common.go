package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/dovys/terraform-provider-unifi/internal/unifi"
	"github.com/dovys/terraform-provider-unifi/internal/unifi/access"
	"github.com/dovys/terraform-provider-unifi/internal/unifi/console"
	"github.com/dovys/terraform-provider-unifi/internal/unifi/network"
	"github.com/dovys/terraform-provider-unifi/internal/unifi/protect"
)

// isNotFoundErr reports whether err is a client not-found sentinel, so Read can
// remove the resource from state (invariant 6: remove-on-404). It matches the
// console client and every substruct client (Network, Protect, Access) — each
// exposes its own distinct ErrNotFound, so all must be listed here.
func isNotFoundErr(err error) bool {
	return errors.Is(err, unifi.ErrNotFound) ||
		errors.Is(err, network.ErrNotFound) ||
		errors.Is(err, protect.ErrNotFound) ||
		errors.Is(err, access.ErrNotFound) ||
		errors.Is(err, console.ErrNotFound)
}

// requireConsoleCert adds a diagnostic when the unifi-core certificate surface
// did not respond to the Configure-time probe (older firmware without
// /api/userCertificates). The console_certificate resource calls it so an
// unsupported console surfaces as a clear plan-time message instead of a raw 4xx
// (invariant 3).
func requireConsoleCert(c unifi.Client, diags *diag.Diagnostics) {
	if caps := c.Capabilities(); caps == nil || !caps.ConsoleCertSupported {
		diags.AddError(
			"Console certificate management is not available",
			"This resource manages the UniFi OS console TLS certificate, but the console's certificate API "+
				"(/api/userCertificates) did not respond on the configured console. This usually means the UniFi OS "+
				"firmware is too old. Upgrade UniFi OS, or remove unifi_console_certificate from your configuration.",
		)
	}
}

// lowercaseModifier normalizes a configured string to lower-case during planning.
// The controller stores MAC addresses case-folded, so without this a config that
// uses upper-case would churn the plan on every refresh (config != stored value)
// and — for a mutable attribute the provider echoes back from the controller —
// trip the post-apply consistency check (planned upper-case vs applied
// lower-case). Applied to MAC attributes; a case-only edit becomes a no-op rather
// than a spurious diff or RequiresReplace.
type lowercaseModifier struct{}

func (lowercaseModifier) Description(context.Context) string {
	return "Normalizes the value to lower-case."
}

func (lowercaseModifier) MarkdownDescription(context.Context) string {
	return "Normalizes the value to lower-case."
}

func (lowercaseModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	resp.PlanValue = types.StringValue(strings.ToLower(req.ConfigValue.ValueString()))
}

// lowercase returns the lower-casing plan modifier (see lowercaseModifier).
func lowercase() planmodifier.String { return lowercaseModifier{} }

// clientFromProviderData extracts the configured unifi.Client from the value the
// provider's Configure stored. providerData is nil during early validation
// walks — callers return without error in that case.
func clientFromProviderData(providerData any, diags *diag.Diagnostics) (unifi.Client, bool) {
	if providerData == nil {
		return nil, false
	}
	c, ok := providerData.(unifi.Client)
	if !ok {
		diags.AddError(
			"Unexpected provider data type",
			fmt.Sprintf("Expected unifi.Client, got %T. This is a provider bug.", providerData),
		)
		return nil, false
	}
	return c, true
}

// requireProtect adds a diagnostic when the UniFi Protect application is not
// available on the configured console (per the Configure-time probe). Protect
// resources/data sources call it from Configure so an absent Protect surfaces
// as a clear plan-time message instead of a raw 4xx on the first call
// (invariant 3).
func requireProtect(c unifi.Client, diags *diag.Diagnostics) {
	if caps := c.Capabilities(); caps == nil || !caps.ProtectInstalled {
		diags.AddError(
			"UniFi Protect is not available",
			"This resource manages a UniFi Protect device, but the Protect application did not respond on the "+
				"configured console. Install or enable Protect on the console, or remove the Protect resources from your configuration.",
		)
	}
}

// --- type conversions between framework attribute values and Go pointers ---
//
// Pointer round-trips give three-state semantics: a null/unknown attribute maps
// to a nil pointer (leave the controller value), a set attribute to a non-nil
// pointer (write it, including an explicit false/0).

func boolPtr(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}

func boolToState(p *bool) types.Bool {
	if p == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*p)
}

func intPtr(v types.Int64) *int {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	i := int(v.ValueInt64())
	return &i
}

func intToState(p *int) types.Int64 {
	if p == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*p))
}

func int64PtrToState(p *int64) types.Int64 {
	if p == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*p)
}

// f64PtrToState maps a wire *float64 onto a Float64 attribute, preserving
// fractional values (used for sensor thresholds where truncation would corrupt
// e.g. a 20.5°C setting).
func f64PtrToState(p *float64) types.Float64 {
	if p == nil {
		return types.Float64Null()
	}
	return types.Float64Value(*p)
}

// float64ToState bridges the Protect wire types, which model integer-valued
// settings (mic volume, durations, brightness) as JSON numbers (*float64),
// against Int64 schema attributes. float64 is exact for integers through 2^53,
// so the round-trip is lossless for these values. The write direction uses
// mergeFloat (protect_common.go), which merges the plan over the current value.
func float64ToState(p *float64) types.Int64 {
	if p == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*p))
}

// strOrEmpty returns the string value, or "" for null/unknown (so omitempty
// drops it from the request body).
func strOrEmpty(v types.String) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return v.ValueString()
}

// configuredString reports whether the attribute carries a concrete, non-empty
// value the user set — used by cross-field config validation, where null/unknown
// must be treated as "not set" (no diagnostic on a value the framework can't see yet).
func configuredString(v types.String) bool {
	return !v.IsNull() && !v.IsUnknown() && v.ValueString() != ""
}

// strPtrIfSet returns a pointer to the string only when it is set to a non-empty
// value, else nil — so omitempty drops it. Use it for fields the controller
// rejects when sent empty (e.g. wan_ip on a non-static WAN): an unset field must
// be omitted, not sent as "".
func strPtrIfSet(v types.String) *string {
	if v.IsNull() || v.IsUnknown() || v.ValueString() == "" {
		return nil
	}
	s := v.ValueString()
	return &s
}

// strToStateOptional maps an empty API string to null, so an unset optional
// attribute stays unset across reads.
func strToStateOptional(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

// --- Write-once managed attributes (Access) --------------------------------
//
// A provider that refreshes a *managed* attribute from the live API — a
// Required or Optional field the practitioner configures — creates a drift
// diff: the next plan compares the controller's current value against the
// configuration and issues an Update when they differ. Under Upjet/Crossplane
// that Update is a write the controller starts with NO change to the
// human-authored spec, which is an autonomous write. For UniFi Access that is
// forbidden (ADR-0168): an out-of-band UI change must never be "healed" by the
// provider, because healing a policy or a door group changes who can open a
// door.
//
// The Access resources therefore record a managed attribute ONCE — on import,
// or on the apply that set it — and never overwrite it from a later read. The
// value can then only change through a new apply, i.e. a human-authored spec
// change. Computed-only status fields are unaffected and still refresh on
// every read, so drift stays visible in status without ever being written back.
func keepStateString(current types.String, live string) types.String {
	if !current.IsNull() && !current.IsUnknown() {
		return current
	}
	return strToStateOptional(live)
}

func keepStateBool(current types.Bool, live *bool) types.Bool {
	if !current.IsNull() && !current.IsUnknown() {
		return current
	}
	return boolToState(live)
}

func keepStateStringSet(current types.Set, live []string) types.Set {
	if !current.IsNull() && !current.IsUnknown() {
		return current
	}
	return sliceToStringSet(live)
}

// stringListToSlice reads a framework list of strings into a Go slice, dropping
// empty entries.
func stringListToSlice(ctx context.Context, l types.List, diags *diag.Diagnostics) []string {
	if l.IsNull() || l.IsUnknown() {
		return nil
	}
	var out []string
	diags.Append(l.ElementsAs(ctx, &out, false)...)
	return out
}

// sliceToStringList builds a framework list of strings (null when empty).
func sliceToStringList(items []string) types.List {
	if len(items) == 0 {
		return types.ListNull(types.StringType)
	}
	elems := make([]attr.Value, 0, len(items))
	for _, s := range items {
		elems = append(elems, types.StringValue(s))
	}
	l, _ := types.ListValue(types.StringType, elems)
	return l
}

// stringSetToSlice reads a framework set of strings into a Go slice. Sets model
// unordered collections (MAC lists, band lists, id references) so controller
// reordering doesn't churn the plan.
func stringSetToSlice(ctx context.Context, s types.Set, diags *diag.Diagnostics) []string {
	if s.IsNull() || s.IsUnknown() {
		return nil
	}
	var out []string
	diags.Append(s.ElementsAs(ctx, &out, false)...)
	return out
}

// sliceToStringSet builds a framework set of strings. A nil slice (the field was
// absent on the wire) maps to null; a non-nil empty slice (the controller
// returned an explicit `[]`) maps to an empty set — so an attribute configured
// as `[]` reads back as `[]`, not null, and doesn't trip the post-apply
// consistency check.
func sliceToStringSet(items []string) types.Set {
	if items == nil {
		return types.SetNull(types.StringType)
	}
	elems := make([]attr.Value, 0, len(items))
	for _, s := range items {
		elems = append(elems, types.StringValue(s))
	}
	s, _ := types.SetValue(types.StringType, elems)
	return s
}

// intSetToSlice decodes a framework set of Int64 into a []int (nil for a
// null/unknown set), the int analogue of stringSetToSlice.
func intSetToSlice(ctx context.Context, s types.Set, diags *diag.Diagnostics) []int {
	if s.IsNull() || s.IsUnknown() {
		return nil
	}
	var vals []int64
	diags.Append(s.ElementsAs(ctx, &vals, false)...)
	out := make([]int, 0, len(vals))
	for _, v := range vals {
		out = append(out, int(v))
	}
	return out
}

// sliceToIntSet builds a framework set of Int64, mirroring sliceToStringSet's
// nil→null / non-nil-empty→empty-set distinction.
func sliceToIntSet(items []int) types.Set {
	if items == nil {
		return types.SetNull(types.Int64Type)
	}
	elems := make([]attr.Value, 0, len(items))
	for _, n := range items {
		elems = append(elems, types.Int64Value(int64(n)))
	}
	s, _ := types.SetValue(types.Int64Type, elems)
	return s
}

// oc* are Optional+Computed knobs. UseStateForUnknown keeps an unconfigured
// knob at its read value, so an import plans clean against an intent-only
// config (invariant 6).
func ocString(desc string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, Computed: true, MarkdownDescription: desc, Validators: v,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

func ocBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional: true, Computed: true, MarkdownDescription: desc,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
	}
}

func ocStringSet(desc string, v ...validator.String) schema.SetAttribute {
	return schema.SetAttribute{
		Optional: true, Computed: true, ElementType: types.StringType, MarkdownDescription: desc,
		Validators:    []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(v...)},
		PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
	}
}

func optString(desc string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, MarkdownDescription: desc,
		Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
	}
}

func optStringSet(desc string) schema.SetAttribute {
	return schema.SetAttribute{
		Optional: true, ElementType: types.StringType, MarkdownDescription: desc,
		Validators: []validator.Set{setvalidator.SizeAtLeast(1)},
	}
}

// falseBool is an optional flag whose omission means false, so removing it
// from the config clears it.
func falseBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional: true, Computed: true, Default: booldefault.StaticBool(false), MarkdownDescription: desc,
	}
}

// isLegacyObjectID reports a pre-migration 24-hex Mongo ObjectID. Natural-key
// re-key fallbacks only run for these, so a same-named object recreated in
// the UI after a delete isn't silently adopted.
func isLegacyObjectID(id string) bool {
	if len(id) != 24 {
		return false
	}
	for _, r := range id {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}
	return true
}
