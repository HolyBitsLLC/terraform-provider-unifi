package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/dovys/terraform-provider-unifi/internal/unifi/access"
	"github.com/dovys/terraform-provider-unifi/internal/unifi/access/wire"
	"github.com/dovys/terraform-provider-unifi/internal/unifi/transport"
)

func TestAccessPolicyResourceSchema(t *testing.T) {
	var resp resource.SchemaResponse
	NewAccessPolicyResource().(*accessPolicyResource).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", resp.Diagnostics)
	}
	for _, attr := range []string{"id", "name", "schedule_id", "enabled", "resources", "user_count", "door_count"} {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Errorf("schema missing attribute %q", attr)
		}
	}
}

func TestAccessPolicyDataSourceSchema(t *testing.T) {
	var resp datasource.SchemaResponse
	NewAccessPolicyDataSource().(*accessPolicyDataSource).Schema(context.Background(), datasource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", resp.Diagnostics)
	}
}

// TestAccessPolicyParamsOmitsUnset asserts unset optional fields leave the write
// DTO's pointers nil (omitted), so a refresh doesn't clobber controller state.
func TestAccessPolicyParamsOmitsUnset(t *testing.T) {
	r := &accessPolicyResource{}
	var diags diag.Diagnostics
	m := &accessPolicyResourceModel{
		Name:       types.StringValue("Staff"),
		ScheduleID: types.StringNull(),
		Enabled:    types.BoolNull(),
		Resources:  types.SetNull(accessPolicyResourceSetType.ElemType),
	}
	p := r.params(context.Background(), m, &diags)
	if diags.HasError() {
		t.Fatalf("params: %v", diags)
	}
	if p.Name == nil || *p.Name != "Staff" {
		t.Errorf("Name = %v, want Staff", p.Name)
	}
	if p.ScheduleId != nil || p.Configs != nil || p.Resource != nil {
		t.Errorf("unset fields must stay nil: schedule=%v configs=%v resource=%v", p.ScheduleId, p.Configs, p.Resource)
	}
	body, _ := json.Marshal(p)
	for _, k := range []string{"schedule_id", "configs", "resource"} {
		if strings.Contains(string(body), k) {
			t.Errorf("unset %q must be omitted: %s", k, body)
		}
	}
}

// --- write-once managed attributes / sparse update -------------------------

// accessFakeSession is a minimal Access session: it answers every request with
// one canned envelope body, or with the next queued body when one is present.
type accessFakeSession struct {
	status int
	body   string
	queue  []string
	err    error
}

func (f *accessFakeSession) Do(_ context.Context, _, _ string, _ any) (*transport.Response, error) {
	if f.err != nil {
		return nil, f.err
	}
	st := f.status
	if st == 0 {
		st = http.StatusOK
	}
	body := f.body
	if len(f.queue) > 0 {
		body = f.queue[0]
		f.queue = f.queue[1:]
	}
	return &transport.Response{StatusCode: st, Body: []byte(body)}, nil
}

func accessEnvelope(data string) string {
	return `{"code":0,"msg":"success","data":` + data + `}`
}

// TestAccessPolicyReadDoesNotHealDrift is the core governance assertion: after a
// value is recorded in state, a read that sees a different live value must NOT
// overwrite it. Overwriting it produces a plan diff, and the diff makes the
// controller issue an Update with no change to the human-authored spec — a
// disabled policy silently re-activated, or a renamed group rewritten.
func TestAccessPolicyReadDoesNotHealDrift(t *testing.T) {
	sess := &accessFakeSession{body: accessEnvelope(`{"Policy":{"unique_id":"p1","name":"RenamedInUI","description":"d"},"active":true}`)}
	r := &accessPolicyResource{access: access.New(sess)}
	m := &accessPolicyResourceModel{
		ID:      types.StringValue("p1"),
		Name:    types.StringValue("Staff"),
		Enabled: types.BoolValue(false),
	}
	var diags diag.Diagnostics
	if gone := r.readInto(context.Background(), "p1", m, &diags); gone || diags.HasError() {
		t.Fatalf("readInto gone=%v diags=%v", gone, diags)
	}
	if got := m.Name.ValueString(); got != "Staff" {
		t.Errorf("name = %q, want the recorded value Staff (live drift must not be healed)", got)
	}
	if m.Enabled.ValueBool() {
		t.Errorf("enabled = true, want the recorded value false (live drift must not be healed)")
	}
	if got := m.Description.ValueString(); got != "d" {
		t.Errorf("description = %q, want the live computed value d", got)
	}
}

// TestAccessPolicyReadFillsUnsetManagedFields asserts the one-time record: an
// imported resource (name/enabled still null) is populated from the live view,
// so a subsequent plan has something to compare and no perpetual unknown.
func TestAccessPolicyReadFillsUnsetManagedFields(t *testing.T) {
	sess := &accessFakeSession{body: accessEnvelope(`{"Policy":{"unique_id":"p1","name":"Live"},"active":false}`)}
	r := &accessPolicyResource{access: access.New(sess)}
	m := &accessPolicyResourceModel{
		ID:      types.StringValue("p1"),
		Name:    types.StringNull(),
		Enabled: types.BoolNull(),
	}
	var diags diag.Diagnostics
	if gone := r.readInto(context.Background(), "p1", m, &diags); gone || diags.HasError() {
		t.Fatalf("readInto gone=%v diags=%v", gone, diags)
	}
	if m.Name.ValueString() != "Live" {
		t.Errorf("name = %v, want Live", m.Name)
	}
	if m.Enabled.IsNull() || m.Enabled.ValueBool() {
		t.Errorf("enabled = %v, want false recorded", m.Enabled)
	}
}

// TestAccessPolicyDropUnchangedConfigs asserts the update body omits `configs`
// when the desired is_active already matches live. The Access endpoint replaces
// a nested object wholesale, so re-sending configs on an unrelated rename would
// drop the seven flags the provider does not model (is_leave_unlock, …).
func TestAccessPolicyDropUnchangedConfigs(t *testing.T) {
	live := `{"Policy":{"unique_id":"p1","name":"Staff"},"active":true}`
	r := &accessPolicyResource{access: access.New(&accessFakeSession{body: accessEnvelope(live)})}

	unchanged := wire.AccessPolicyBoAccessPolicyBo{
		Name:    strPtrOrNil(types.StringValue("StaffRenamed")),
		Configs: &wire.AccessPolicyPoConfigs{IsActive: boolPtr(types.BoolValue(true))},
	}
	var diags diag.Diagnostics
	r.dropUnchangedFields(context.Background(), "p1", &unchanged, &diags)
	if unchanged.Configs != nil {
		t.Errorf("Configs = %+v, want nil (unchanged is_active must not be re-sent)", unchanged.Configs)
	}
	if unchanged.Name == nil || *unchanged.Name != "StaffRenamed" {
		t.Errorf("Name = %v, want the renamed value preserved", unchanged.Name)
	}

	changed := wire.AccessPolicyBoAccessPolicyBo{
		Configs: &wire.AccessPolicyPoConfigs{IsActive: boolPtr(types.BoolValue(false))},
	}
	r.dropUnchangedFields(context.Background(), "p1", &changed, &diags)
	if changed.Configs == nil || changed.Configs.IsActive == nil || *changed.Configs.IsActive {
		t.Errorf("Configs = %+v, want is_active=false sent (a real change must reach the controller)", changed.Configs)
	}
}

// TestAccessPolicyDropUnchangedConfigsKeepsOnReadError asserts that when the
// live read fails we send what the plan asked for: the update was already
// requested by a spec change, so suppressing it would be a silent no-op.
func TestAccessPolicyDropUnchangedConfigsKeepsOnReadError(t *testing.T) {
	r := &accessPolicyResource{access: access.New(&accessFakeSession{err: &transport.APIError{StatusCode: http.StatusInternalServerError}})}
	p := wire.AccessPolicyBoAccessPolicyBo{Configs: &wire.AccessPolicyPoConfigs{IsActive: boolPtr(types.BoolValue(true))}}
	var diags diag.Diagnostics
	r.dropUnchangedFields(context.Background(), "p1", &p, &diags)
	if p.Configs == nil {
		t.Error("Configs = nil, want it preserved when the live read fails")
	}
}

// TestAccessPolicyParamsSendsConfigured asserts configured fields — including the
// enabled→is_active mapping and the {type,id} resource grants — land on the DTO.
func TestAccessPolicyParamsSendsConfigured(t *testing.T) {
	r := &accessPolicyResource{}
	var diags diag.Diagnostics
	resSet, d := types.SetValueFrom(context.Background(), accessPolicyResourceSetType.ElemType, []accessPolicyResourceObjectModel{
		{Type: types.StringValue("door"), ID: types.StringValue("d1")},
		{Type: types.StringValue("door_group"), ID: types.StringValue("g1")},
	})
	diags.Append(d...)
	m := &accessPolicyResourceModel{
		Name:       types.StringValue("Staff"),
		ScheduleID: types.StringValue("sch1"),
		Enabled:    types.BoolValue(true),
		Resources:  resSet,
	}
	p := r.params(context.Background(), m, &diags)
	if diags.HasError() {
		t.Fatalf("params: %v", diags)
	}
	if p.ScheduleId == nil || *p.ScheduleId != "sch1" {
		t.Errorf("ScheduleId = %v, want sch1", p.ScheduleId)
	}
	if p.Configs == nil || p.Configs.IsActive == nil || !*p.Configs.IsActive {
		t.Errorf("Configs.IsActive = %v, want true", p.Configs)
	}
	if p.Resource == nil || len(*p.Resource) != 2 {
		t.Fatalf("Resource = %v, want 2 grants", p.Resource)
	}
	body, _ := json.Marshal(p)
	if !strings.Contains(string(body), `"type":"door"`) || !strings.Contains(string(body), `"id":"d1"`) {
		t.Errorf("body missing resource grant: %s", body)
	}
}
