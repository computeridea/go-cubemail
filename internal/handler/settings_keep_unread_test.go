package handler

// Tests for the per-user keep_unread_on_open setting (GET/PUT /api/v1/settings).

import (
	"testing"

	"go-cubemail/internal/model"
)

func (env *testEnv) storedKeepUnread(userID uint) bool {
	env.t.Helper()
	var s model.UserSettings
	if err := env.db.First(&s, "user_id = ?", userID).Error; err != nil {
		env.t.Fatalf("load settings row: %v", err)
	}
	return s.KeepUnreadOnOpen
}

func TestSettingsKeepUnreadDefaultsFalse(t *testing.T) {
	env := newSettingsEnv(t)
	if got := settingsBody(t, env.getSettings(davTestUser)).KeepUnreadOnOpen; got {
		t.Errorf("keep_unread_on_open of a user who never chose it = %v, want false", got)
	}
	assertContains(t, env.getSettings(davTestUser).Body.String(), `"keep_unread_on_open":false`, "key is always present")
}

func TestSettingsSaveKeepUnread(t *testing.T) {
	env := newSettingsEnv(t)
	if got := settingsBody(t, env.putSettings(davTestUser, `{"keep_unread_on_open":true}`)).KeepUnreadOnOpen; !got {
		t.Errorf("PUT response keep_unread_on_open = %v, want true", got)
	}
	if got := env.storedKeepUnread(env.userID); !got {
		t.Errorf("stored keep_unread_on_open = %v, want true", got)
	}
	if got := settingsBody(t, env.getSettings(davTestUser)).KeepUnreadOnOpen; !got {
		t.Errorf("GET keep_unread_on_open = %v, want true", got)
	}
	// A request without the field keeps it.
	if got := settingsBody(t, env.putSettings(davTestUser, `{"timezone":"Europe/Rome"}`)).KeepUnreadOnOpen; !got {
		t.Errorf("keep_unread_on_open after unrelated save = %v, want true", got)
	}
	// Turning it off must survive the upsert.
	if got := settingsBody(t, env.putSettings(davTestUser, `{"keep_unread_on_open":false}`)).KeepUnreadOnOpen; got {
		t.Errorf("PUT response keep_unread_on_open after clearing = %v, want false", got)
	}
	if got := env.storedKeepUnread(env.userID); got {
		t.Errorf("stored keep_unread_on_open after clearing = %v, want false", got)
	}
}

func TestSettingsKeepUnreadIsPerUser(t *testing.T) {
	env := newSettingsEnv(t)
	const other = "other@example.com"
	settingsBody(t, env.putSettings(davTestUser, `{"keep_unread_on_open":true}`))
	if got := settingsBody(t, env.getSettings(other)).KeepUnreadOnOpen; got {
		t.Errorf("other user's keep_unread_on_open = %v, want false", got)
	}
}
