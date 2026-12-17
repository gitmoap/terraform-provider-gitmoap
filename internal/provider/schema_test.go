package provider

import (
	"context"
	"slices"
	"testing"

	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/gitmoap/terraform-provider-gitmoap/internal/provider/datasource_group"
	"github.com/gitmoap/terraform-provider-gitmoap/internal/provider/datasource_group_by_path"
	"github.com/gitmoap/terraform-provider-gitmoap/internal/provider/datasource_repository"
	"github.com/gitmoap/terraform-provider-gitmoap/internal/provider/datasource_repository_by_path"
	"github.com/gitmoap/terraform-provider-gitmoap/internal/provider/resource_group"
	"github.com/gitmoap/terraform-provider-gitmoap/internal/provider/resource_group_service_account"
	"github.com/gitmoap/terraform-provider-gitmoap/internal/provider/resource_repository"
	"github.com/gitmoap/terraform-provider-gitmoap/internal/provider/resource_repository_service_account"
)

// resourceSchema is the schema Terraform gets for a resource: the generated one, with the shared
// implementation's and the override's changes.
func resourceSchema(t *testing.T, name string, generated func(context.Context) schema.Schema) schema.Schema {
	t.Helper()
	r := newRestResource(name, generated)()
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("%s: %v", name, resp.Diagnostics)
	}
	return resp.Schema
}

// objectOf is a value of the schema's type: the attributes given, and every other one null.
func objectOf(t *testing.T, s schema.Schema, set map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	typ, ok := s.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatal("the schema isn't an object")
	}
	attributes := map[string]tftypes.Value{}
	for name, attributeType := range typ.AttributeTypes {
		attributes[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range set {
		if _, ok := attributes[name]; !ok {
			t.Fatalf("the schema has no %s", name)
		}
		attributes[name] = value
	}
	return tftypes.NewValue(typ, attributes)
}

// A repository is made a template, and stops being one, in place: template is only an update's,
// so the provider sets it with an update right after creating, and an update sends it only when the
// configuration sets it.
func TestRepositoryTemplate(t *testing.T) {
	s := resourceSchema(t, "repository", resource_repository.RepositoryResourceSchema)
	attribute, ok := s.Attributes["template"].(schema.BoolAttribute)
	if !ok {
		t.Fatalf("template: got %T, want a bool", s.Attributes["template"])
	}
	if !attribute.Optional || !attribute.Computed || attribute.Required {
		t.Errorf("template: optional %v, computed %v, required %v; want optional and computed, so the API's false fills it in", attribute.Optional, attribute.Computed, attribute.Required)
	}
	if len(attribute.PlanModifiers) > 0 || attribute.Default != nil {
		t.Errorf("template: plan modifiers %v, default %v; want neither: it changes in place, and left out it keeps what the API has", attribute.PlanModifiers, attribute.Default)
	}

	api := resourceAPIs["repository"]
	if _, created := api.Create.Body["template"]; created {
		t.Error("template: creating a repository doesn't take it")
	}
	if api.Update == nil || api.Update.Body["template"] != "template" {
		t.Error("template: the update has to send it")
	}
	if !slices.Contains(api.UpdateOnly, "template") || slices.Contains(api.Replace, "template") {
		t.Errorf("template: update-only %v, replace %v; want it updated in place", api.UpdateOnly, api.Replace)
	}

	r := &restResource{name: "repository", api: api, override: resourceOverrides["repository"]}
	id := tftypes.NewValue(tftypes.String, "0193b2a4-6f10-7c3e-9a51-6b2f8c0d1e4a")
	planned := objectOf(t, s, map[string]tftypes.Value{"repository_id": id, "template": tftypes.NewValue(tftypes.Bool, true)})
	if !r.setsUpdateOnly(planned) {
		t.Error("template = true: want an update right after creating")
	}
	call, err := r.newCall("update", *api.Update, planned, planned)
	if err != nil {
		t.Fatal(err)
	}
	if call.Method != "PUT" || call.Body["template"] != true {
		t.Errorf("template = true: %s with body %v, want PUT with template true", call.Method, call.Body)
	}

	// Left out of the configuration: no update after creating for it, and an update to something
	// else doesn't send it back.
	unknown := objectOf(t, s, map[string]tftypes.Value{"repository_id": id, "template": tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)})
	if r.setsUpdateOnly(unknown) {
		t.Error("template left out: want no update after creating")
	}
	state := objectOf(t, s, map[string]tftypes.Value{"repository_id": id, "template": tftypes.NewValue(tftypes.Bool, true)})
	call, err = r.newCall("update", *api.Update, state, unknown)
	if err != nil {
		t.Fatal(err)
	}
	if got, sent := call.Body["template"]; sent {
		t.Errorf("template left out: sent as %v, want left out", got)
	}
}

// A service account may hold any access level at its home, Owner included.
func TestServiceAccountsMayBeOwners(t *testing.T) {
	for name, generated := range map[string]func(context.Context) schema.Schema{
		"group_service_account":      resource_group_service_account.GroupServiceAccountResourceSchema,
		"repository_service_account": resource_repository_service_account.RepositoryServiceAccountResourceSchema,
	} {
		attribute, ok := resourceSchema(t, name, generated).Attributes["access_level"].(schema.StringAttribute)
		if !ok || !attribute.Required {
			t.Fatalf("%s: access_level has to be a required string", name)
		}
		for level, valid := range map[string]bool{"guest": true, "reporter": true, "developer": true, "maintainer": true, "owner": true, "admin": false} {
			var errors bool
			for _, check := range attribute.Validators {
				resp := &validator.StringResponse{}
				check.ValidateString(context.Background(), validator.StringRequest{ConfigValue: types.StringValue(level)}, resp)
				errors = errors || resp.Diagnostics.HasError()
			}
			if errors == valid {
				t.Errorf("%s: access_level %q refused %v, want refused %v", name, level, errors, !valid)
			}
		}
	}
}

// Who created a repository or a group is a person or a service account: created_by holds the ID
// the API gives, whichever it is.
func TestCreatedByIsAnyPrincipal(t *testing.T) {
	for name, generated := range map[string]func(context.Context) schema.Schema{
		"group":      resource_group.GroupResourceSchema,
		"repository": resource_repository.RepositoryResourceSchema,
	} {
		s := resourceSchema(t, name, generated)
		attribute, ok := s.Attributes["created_by"].(schema.StringAttribute)
		if !ok || !attribute.Computed || attribute.Optional || attribute.Required || len(attribute.Validators) > 0 {
			t.Errorf("resource %s: created_by has to be a computed string the API fills in, unchecked", name)
		}

		// Read back as the API answers, created by a service account.
		const serviceAccount = "5b1d2e3f-4a5b-4c6d-8e7f-9a0b1c2d3e4f"
		state := objectOf(t, s, nil)
		read, err := fromJSON(state.Type(), map[string]any{"created_by": serviceAccount}, state, "", fields{})
		if err != nil {
			t.Fatalf("resource %s: %v", name, err)
		}
		if got, _ := attributeAt(read, "created_by"); !got.Equal(tftypes.NewValue(tftypes.String, serviceAccount)) {
			t.Errorf("resource %s: created_by read as %v", name, got)
		}
	}
	for name, generated := range map[string]func(context.Context) dsschema.Schema{
		"group":              datasource_group.GroupDataSourceSchema,
		"group_by_path":      datasource_group_by_path.GroupByPathDataSourceSchema,
		"repository":         datasource_repository.RepositoryDataSourceSchema,
		"repository_by_path": datasource_repository_by_path.RepositoryByPathDataSourceSchema,
	} {
		attribute, ok := generated(context.Background()).Attributes["created_by"].(dsschema.StringAttribute)
		if !ok || !attribute.Computed || len(attribute.Validators) > 0 {
			t.Errorf("data source %s: created_by has to be a computed string, unchecked", name)
		}
	}
}
