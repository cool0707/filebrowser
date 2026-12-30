package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testConfig = `# my server
http:
  port: 8080   # behind the proxy

# --- files ---
server:
  logging:
    - levels: "info|error"
      apiFilter: 'disabled' # all requests

  sources:
    # the big disk
    - path: "/srv"
      name: ${SOURCE_NAME}
    # the backup
    - path: "/backup"
      config:
        readOnly: true
auth:
  key: "very-secret"
  totpSecret: ${TOTP}
`

func setupConfigFile(t *testing.T, files map[string]string) (path, descriptions string) {
	t.Helper()
	before, beforePath, beforeLoaded := Config, configFilePath, loadedConfig
	t.Cleanup(func() { Config, configFilePath, loadedConfig = before, beforePath, beforeLoaded })
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	generated, err := os.ReadFile("../../../frontend/public/config.generated.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(dir, "config.yaml")
	Config = SetDefaults(false)
	rememberLoadedConfig(path)
	return path, string(generated)
}

func accept(string, []byte) error { return nil }

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func findField(t *testing.T, fields []ConfigField, path string) ConfigField {
	t.Helper()
	key, rest, more := strings.Cut(path, ".")
	for _, field := range fields {
		if field.Key == key {
			if more {
				return findField(t, field.Fields, rest)
			}
			return field
		}
	}
	t.Fatalf("no field %s", path)
	return ConfigField{}
}

func TestReadConfigFile(t *testing.T) {
	t.Setenv("FILEBROWSER_ONLYOFFICE_SECRET", "x")
	_, descriptions := setupConfigFile(t, map[string]string{"config.yaml": testConfig})
	file, err := ReadConfigFile(descriptions)
	if err != nil {
		t.Fatal(err)
	}
	if !file.Writable || file.RestartRequired {
		t.Fatalf("writable %v, restart %v", file.Writable, file.RestartRequired)
	}
	for path, kind := range map[string]string{
		"http.port": "int", "http.trustedProxies": "list", "http.unixSocketTrustedUIDs": "ints", "server.logging": "items",
		"server.sources.config.rules": "items", "frontend.styling.customThemes": "map", "auth.methods.oidc.userGroups": "list",
		"auth.methods.ldap.enabled": "bool", "integrations.media.ffmpegPath": "string", "server.database": "section",
	} {
		if field := findField(t, file.Fields, path); field.Kind != kind {
			t.Errorf("%s: %s", path, field.Kind)
		}
	}
	if field := findField(t, file.Fields, "http.port"); field.Default != 80 || field.Description != "port to listen on" || field.Live {
		t.Errorf("port: %+v", field)
	}
	if field := findField(t, file.Fields, "server.searchResultsLimit"); !field.Live || strings.Contains(field.Description, "validate") {
		t.Errorf("limit: %+v", field)
	}
	if field := findField(t, file.Fields, "integrations.office.product"); len(field.Options) != 2 {
		t.Errorf("product: %+v", field)
	}
	if field := findField(t, file.Fields, "integrations.office.secret"); field.Env == "" || !field.Secret {
		t.Errorf("office secret: %+v", field)
	}
	for _, field := range file.Fields {
		if field.Key == "userDefaults" || field.Key == "shareDefaults" {
			t.Errorf("%s is on another page", field.Key)
		}
	}
	auth, _ := file.Values["auth"].(map[string]any)
	if auth["key"] != redactPlaceholder || auth["totpSecret"] != "${TOTP}" {
		t.Errorf("secrets: %v", auth)
	}
}

func TestChangeConfigFile(t *testing.T) {
	path, descriptions := setupConfigFile(t, map[string]string{"config.yaml": testConfig})
	patch := map[string]any{
		"http": map[string]any{"port": 9090, "disableWebDAV": true},
		"server": map[string]any{
			"searchResultsLimit": 50,
			"logging":            []any{map[string]any{"levels": "debug", "apiFilter": "disabled", "output": "a.log"}},
			"sources":            []any{map[string]any{"path": "/backup", "config": map[string]any{"readOnly": true}}},
		},
		"auth": map[string]any{"totpSecret": nil},
	}
	if err := ChangeConfigFile(descriptions, patch, accept); err != nil {
		t.Fatal(err)
	}
	want := `# my server
http:
  port: 9090 # behind the proxy
  disableWebDAV: true

# --- files ---
server:
  logging:
    - levels: "debug"
      apiFilter: 'disabled' # all requests
      output: "a.log"

  sources:
    # the backup
    - path: "/backup"
      config:
        readOnly: true
  searchResultsLimit: 50
auth:
  key: "very-secret"
`
	if got := readFile(t, path); got != want {
		t.Errorf("got:\n%s", got)
	}
	if readFile(t, path+".previous") != testConfig {
		t.Error("the previous version is not kept")
	}
	if Config.Server.SearchResultsLimit != 50 {
		t.Error("the limit applies without a restart")
	}
	file, err := ReadConfigFile(descriptions)
	if err != nil || !file.RestartRequired {
		t.Fatalf("restart %v, %v", file.RestartRequired, err)
	}
}

func TestChangeConfigFile_liveSettingsNeedNoRestart(t *testing.T) {
	_, descriptions := setupConfigFile(t, map[string]string{"config.yaml": testConfig})
	for _, value := range []any{true, nil} {
		patch := map[string]any{"server": map[string]any{"disablePreviews": value}}
		if err := ChangeConfigFile(descriptions, patch, accept); err != nil {
			t.Fatal(err)
		}
		file, err := ReadConfigFile(descriptions)
		if err != nil || file.RestartRequired || Config.Server.DisablePreviews != (value == true) {
			t.Fatalf("%v: %+v, %v", value, file, err)
		}
	}
}

func TestChangeConfigFile_refused(t *testing.T) {
	files := map[string]string{
		"config.yaml":      "frontend: *look\nhttp: &h\n  port: 80\nintegrations:\n  office: *h\n",
		"auth-config.yaml": "look: &look\n  name: a\nauth:\n  tokenExpirationHours: 3\n",
	}
	path, descriptions := setupConfigFile(t, files)
	refuse := errors.New("does not start")
	for name, test := range map[string]struct {
		patch map[string]any
		check error
	}{
		"unknown setting": {patch: map[string]any{"server": map[string]any{"nothing": 1}}},
		"other page":      {patch: map[string]any{"userDefaults": map[string]any{}}},
		"other file":      {patch: map[string]any{"auth": map[string]any{"tokenExpirationHours": 4}}},
		"placeholder":     {patch: map[string]any{"integrations": map[string]any{"office": map[string]any{"secret": redactPlaceholder}}}},
		"shared anchor":   {patch: map[string]any{"http": map[string]any{"port": 81}}},
		"check":           {patch: map[string]any{"server": map[string]any{"cacheDir": "x"}}, check: refuse},
	} {
		err := ChangeConfigFile(descriptions, test.patch, func(string, []byte) error { return test.check })
		if err == nil || test.check != nil && !errors.Is(err, test.check) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if readFile(t, path) != files["config.yaml"] {
		t.Error("a refused change was written")
	}
}

func TestChangeConfigFile_createsFile(t *testing.T) {
	path, descriptions := setupConfigFile(t, nil)
	if err := ChangeConfigFile(descriptions, map[string]any{"http": map[string]any{"port": 81}}, accept); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, path); got != newConfigFile+"http:\n  port: 81\n" {
		t.Errorf("got:\n%s", got)
	}
}

func TestChangeConfigFile_keepsTextBlocks(t *testing.T) {
	config := "auth:\n  key: |\n    line 1\n\n    line 2\nhttp:\n  port: 80\n"
	path, descriptions := setupConfigFile(t, map[string]string{"config.yaml": config})
	if err := ChangeConfigFile(descriptions, map[string]any{"http": map[string]any{"port": 81}}, accept); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, path); got != strings.Replace(config, "80", "81", 1) {
		t.Errorf("got:\n%s", got)
	}
}

func TestChangeConfigFile_guestMode(t *testing.T) {
	_, descriptions := setupConfigFile(t, map[string]string{"config.yaml": testConfig})
	patch := func(enabled bool) map[string]any {
		return map[string]any{"auth": map[string]any{"methods": map[string]any{"guest": map[string]any{"enabled": enabled}}}}
	}
	for _, enabled := range []bool{true, false} {
		if err := ChangeConfigFile(descriptions, patch(enabled), accept); err != nil {
			t.Fatal(err)
		}
		file, err := ReadConfigFile(descriptions)
		if err != nil || file.RestartRequired || Config.Auth.Methods.GuestAuth.Enabled != enabled {
			t.Fatalf("%v: %+v, %v", enabled, file, err)
		}
	}
	Config.Auth.Methods.NoAuth = true
	if err := ChangeConfigFile(descriptions, patch(true), accept); err != nil {
		t.Fatal(err)
	}
	if Config.Auth.Methods.GuestAuth.Enabled {
		t.Error("guest mode is on without authentication")
	}
}
