package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// An archived repository takes no change to its settings: an update whose body holds what the
// repository has already is skipped rather than refused.
func TestUnchanged(t *testing.T) {
	object := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"description": tftypes.String, "stars": tftypes.Number, "purge_on_destroy": tftypes.Bool}}
	state := tftypes.NewValue(object, map[string]tftypes.Value{
		"description":      tftypes.NewValue(tftypes.String, "API"),
		"stars":            tftypes.NewValue(tftypes.Number, 3),
		"purge_on_destroy": tftypes.NewValue(tftypes.Bool, nil),
	})
	call := &apiCall{state: state, Body: map[string]any{"description": "API", "stars": json.Number("3")}}
	if !unchanged(call) {
		t.Errorf("the body holds what the state does: want unchanged")
	}
	call.Body["description"] = "Payments API"
	if unchanged(call) {
		t.Errorf("a new description: want changed")
	}
	call.Body = map[string]any{"purge_on_destroy": true}
	if unchanged(call) {
		t.Errorf("a field the state has no value for: want changed")
	}
}

// A chat subscription's paused is read from its state, and an update sends it.
func TestChatSubscriptionPaused(t *testing.T) {
	for state, want := range map[string]bool{"paused": true, "active": false} {
		object := map[string]any{"state": state}
		if err := chatSubscriptionOverride.Response(nil, "read", object); err != nil || object["paused"] != want {
			t.Errorf("state %s: paused %v, want %v", state, object["paused"], want)
		}
	}
	typ := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"paused": tftypes.Bool}}
	call := &apiCall{Operation: "update", Body: map[string]any{}, plan: tftypes.NewValue(typ, map[string]tftypes.Value{"paused": tftypes.NewValue(tftypes.Bool, true)})}
	if err := chatSubscriptionOverride.Request(nil, call); err != nil || call.Body["paused"] != true {
		t.Errorf("update body %v, want paused true", call.Body)
	}
}

// Changing the outbound policy answers with the policy inside what the change would refuse.
func TestOutboundPolicyUnwrapsChanges(t *testing.T) {
	object := map[string]any{"policy": map[string]any{"version": json.Number("4"), "platform_registries": true}, "would_refuse": []any{}}
	if err := outboundPolicyOverride.Response(nil, "update", object); err != nil {
		t.Fatal(err)
	}
	if object["version"] != json.Number("4") || object["would_refuse"] != nil {
		t.Errorf("got %v, want the policy alone", object)
	}
}

// Scanning settings are set as values and read back inside settings, each with where it came from:
// each switch's value is read into the attribute that sets it. What a group enforces, and the
// analyzers' lists, stay as the configuration has them.
func TestScanningReadsEachSetting(t *testing.T) {
	object := map[string]any{
		"offered": true,
		"settings": map[string]any{
			"enabled": map[string]any{"value": true, "from": "acme", "enforced": true, "enforced_by": []any{"acme"}},
			"code":    map[string]any{"value": false, "from": "repository", "enforced": false},
			"analyzer_settings": map[string]any{
				"code": map[string]any{"exclude": map[string]any{"value": []any{"testdata/**"}, "from": "repository"}},
			},
		},
	}
	if err := scanningOverride.Response(nil, "read", object); err != nil {
		t.Fatal(err)
	}
	if object["enabled"] != true || object["code"] != false {
		t.Errorf("enabled %v, code %v: want each setting's value", object["enabled"], object["code"])
	}
	for _, field := range []string{"enabled_enforced", "code_enforced", "analyzer_settings"} {
		if got, set := object[field]; set {
			t.Errorf("%s: set to %v, want it left as the configuration has it", field, got)
		}
	}
}
