package provider

import "context"

// scanningOverride serves group and repository scanning settings. The API takes each setting as
// its value, but returns every setting inside settings, with where it came from:
// {"settings": {"code": {"value": true, "from": "acme", "enforced": false}}}. The value is what
// applies here, which is the scope's own whenever the scope sets one: a scope can't switch off what
// a group above enforces. It's read into the attribute the configuration sets.
//
// A group's <setting>_enforced stays as the configuration sets it: the API says whether a setting
// is enforced here, by this group or one above, not whether this group enforces it. So does
// analyzer_settings, which the API returns list by list, each with where it came from.
var scanningOverride = resourceOverride{
	Response: func(ctx context.Context, operation string, object map[string]any) error {
		settings, _ := object["settings"].(map[string]any)
		for name, field := range settings {
			setting, ok := field.(map[string]any)
			if !ok {
				continue
			}
			if value, ok := setting["value"].(bool); ok {
				object[name] = value
			}
		}
		return nil
	},
}
