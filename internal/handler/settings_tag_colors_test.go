package handler

// Tests for the per-user label colors (GET/PUT /api/v1/settings, field tag_colors).

import (
	"net/http"
	"reflect"
	"testing"

	"go-cubemail/internal/model"
)

func TestSettingsTagColorsDefaultEmpty(t *testing.T) {
	env := newSettingsEnv(t)
	got := settingsBody(t, env.getSettings(davTestUser)).TagColors
	if got == nil || len(got) != 0 {
		t.Errorf("tag_colors of a user who never chose colors = %#v, want empty map", got)
	}
	assertContains(t, env.getSettings(davTestUser).Body.String(), `"tag_colors":{}`, "tag_colors key is always present")
}

func TestSettingsSaveTagColors(t *testing.T) {
	env := newSettingsEnv(t)
	want := map[string]string{"label1": "#00aa00", "label3": "#AA00ff"}

	got := settingsBody(t, env.putSettings(davTestUser, `{"tag_colors":{"label1":"#00aa00","label3":"#AA00ff"}}`)).TagColors
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PUT response tag_colors = %#v, want %#v", got, want)
	}
	if got := settingsBody(t, env.getSettings(davTestUser)).TagColors; !reflect.DeepEqual(got, want) {
		t.Errorf("GET tag_colors after save = %#v, want %#v", got, want)
	}

	// A partial map replaces the stored colors; the other labels fall back to the theme defaults.
	got = settingsBody(t, env.putSettings(davTestUser, `{"tag_colors":{"label2":"#123456"}}`)).TagColors
	if !reflect.DeepEqual(got, map[string]string{"label2": "#123456"}) {
		t.Errorf("PUT response tag_colors after replace = %#v, want only label2", got)
	}
}

func TestSettingsClearTagColors(t *testing.T) {
	env := newSettingsEnv(t)
	settingsBody(t, env.putSettings(davTestUser, `{"tag_colors":{"label1":"#00aa00"}}`))

	got := settingsBody(t, env.putSettings(davTestUser, `{"tag_colors":{}}`)).TagColors
	if len(got) != 0 {
		t.Errorf("PUT response tag_colors after clearing = %#v, want empty", got)
	}
	var s model.UserSettings
	if err := env.db.First(&s, "user_id = ?", env.userID).Error; err != nil {
		t.Fatalf("load settings row: %v", err)
	}
	if s.TagColors != "" {
		t.Errorf("stored tag_colors after clearing = %q, want empty", s.TagColors)
	}
	if got := settingsBody(t, env.getSettings(davTestUser)).TagColors; len(got) != 0 {
		t.Errorf("GET tag_colors after clearing = %#v, want empty", got)
	}
}

func TestSettingsInvalidTagColorChangesNothing(t *testing.T) {
	env := newSettingsEnv(t)
	settingsBody(t, env.putSettings(davTestUser, `{"tag_colors":{"label1":"#00aa00"},"timezone":"Europe/Lisbon"}`))

	for _, body := range []string{
		`{"tag_colors":{"label9":"#00aa00"},"timezone":"Asia/Tokyo"}`,
		`{"tag_colors":{"label1":"red"},"timezone":"Asia/Tokyo"}`,
		`{"tag_colors":{"label1":"#00aa00ff"},"timezone":"Asia/Tokyo"}`,
	} {
		rec := env.putSettings(davTestUser, body)
		assertStatus(t, rec, http.StatusBadRequest)
	}

	got := settingsBody(t, env.getSettings(davTestUser))
	if got.Timezone != "Europe/Lisbon" || !reflect.DeepEqual(got.TagColors, map[string]string{"label1": "#00aa00"}) {
		t.Errorf("settings after rejected requests = timezone %q, tag_colors %#v; want unchanged",
			got.Timezone, got.TagColors)
	}
}

func TestSettingsInvalidTagColorCreatesNoRow(t *testing.T) {
	env := newSettingsEnv(t)
	if n := env.settingsRowCount(); n != 0 {
		t.Fatalf("settings rows before the request = %d, want 0", n)
	}
	rec := env.putSettings("newcomer@example.com", `{"tag_colors":{"label1":"nope"}}`)
	assertStatus(t, rec, http.StatusBadRequest)
	if n := env.settingsRowCount(); n != 0 {
		t.Errorf("settings rows after rejected request = %d, want 0", n)
	}
}

func TestSettingsTagColorsArePerUser(t *testing.T) {
	env := newSettingsEnv(t)
	const other = "other@example.com"

	settingsBody(t, env.putSettings(davTestUser, `{"tag_colors":{"label1":"#00aa00"}}`))
	if got := settingsBody(t, env.getSettings(other)).TagColors; len(got) != 0 {
		t.Errorf("other user's tag_colors = %#v, want empty", got)
	}
	settingsBody(t, env.putSettings(other, `{"tag_colors":{"label1":"#0000cc"}}`))
	if got := settingsBody(t, env.getSettings(davTestUser)).TagColors; !reflect.DeepEqual(got, map[string]string{"label1": "#00aa00"}) {
		t.Errorf("first user's tag_colors = %#v, want #00aa00", got)
	}
}
