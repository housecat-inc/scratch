package elicit

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testSettings struct {
	Enabled  bool           `json:"enabled"`
	Mappings map[string]any `json:"mappings"`
}

func TestNewBuildsControlsFromTypedSettings(t *testing.T) {
	form, err := New(testSettings{Mappings: map[string]any{}}, json.RawMessage(`{"enabled":true}`), Control{Key: "enabled", Label: "Enabled", Type: "checkbox"}, Control{Key: "*", Label: "Settings JSON", Type: "json"})
	require.NoError(t, err)
	assert.Equal(t, FormData{
		Checkboxes:   []CheckboxData{{Checked: true, Key: "enabled", Label: "Enabled"}},
		HasJSON:      true,
		JSONLabel:    "Settings JSON",
		SettingsJSON: "{\n  \"mappings\": {}\n}",
	}, form)
}

func TestNewSupportsArbitraryCheckboxKeys(t *testing.T) {
	data, err := New(map[string]any{"notifications": true}, nil, Control{Key: "notifications", Label: "Notifications", Type: "checkbox"})
	require.NoError(t, err)
	assert.Equal(t, []CheckboxData{{Checked: true, Key: "notifications", Label: "Notifications"}}, data.Checkboxes)
}

func TestFieldsRenderCheckboxAndJSONEditor(t *testing.T) {
	data, err := New(testSettings{Enabled: true, Mappings: map[string]any{"company": "companies"}}, nil, Control{Key: "enabled", Type: "checkbox"}, Control{Key: "*", Type: "json"})
	require.NoError(t, err)
	var rendered bytes.Buffer
	require.NoError(t, Fields(data).Render(context.Background(), &rendered))
	html := rendered.String()
	assert.Contains(t, html, `name="setting_type.enabled" value="bool"`)
	assert.Contains(t, html, `name="setting.enabled" value="true" checked`)
	assert.Contains(t, html, `name="settings_json"`)
	assert.Contains(t, html, `&#34;company&#34;: &#34;companies&#34;`)
	assert.NotContains(t, html, `<form`, "the caller holds the fields in its form")
}

func TestFieldsRenderErrorsUnderTheirInputs(t *testing.T) {
	data, err := New(testSettings{Enabled: true}, nil, Control{Key: "enabled", Type: "checkbox"}, Control{Key: "*", Type: "json"})
	require.NoError(t, err)
	data.Errors = map[string]string{"setting.enabled": "Enabled must be on", "settings_json": "Settings must be a JSON object"}
	var rendered bytes.Buffer
	require.NoError(t, Fields(data).Render(context.Background(), &rendered))
	html := rendered.String()
	assert.Contains(t, html, `id="setting-enabled-error" data-slot="field-error"`)
	assert.Contains(t, html, `id="settings-json-error" data-slot="field-error"`)
	assert.Contains(t, html, "Settings must be a JSON object")
}
