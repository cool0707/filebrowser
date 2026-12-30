package settings

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	goyaml "github.com/goccy/go-yaml"
	"github.com/gtsteffaniak/go-logger/logger"
	"gopkg.in/yaml.v3"
)

// This file changes the config file for the settings page. The file stays the only place for
// these settings: comments, environment references and what the page does not know are kept.

var (
	// configContentOverride replaces the content of the main config file while a changed
	// version of it is checked.
	configContentOverride []byte

	configFileMu   sync.Mutex
	configFilePath string
	// loadedConfig is the content of the config files that the running server works with.
	loadedConfig map[string]any
)

var ErrConfigChange = errors.New("the config file cannot be changed this way")

// A config file is optional. Once there is one, it has to name the sources.
const newConfigFile = "server:\n  sources:\n    - path: \".\"\n"

// Set in the environment, these win over the config file.
var configEnvOverrides = map[string]string{
	"server.indexSqlConfig.walMode":          "FILEBROWSER_SQL_WAL",
	"auth.key":                               "FILEBROWSER_JWT_TOKEN_SECRET",
	"auth.totpSecret":                        "FILEBROWSER_TOTP_SECRET",
	"auth.methods.password.adminPassword":    "FILEBROWSER_ADMIN_PASSWORD",
	"auth.methods.password.recaptcha.secret": "FILEBROWSER_RECAPTCHA_SECRET",
	"auth.methods.oidc.clientId":             "FILEBROWSER_OIDC_CLIENT_ID",
	"auth.methods.oidc.clientSecret":         "FILEBROWSER_OIDC_CLIENT_SECRET",
	"auth.methods.ldap.userPassword":         "FILEBROWSER_LDAP_USER_PASSWORD",
	"integrations.office.secret":             "FILEBROWSER_ONLYOFFICE_SECRET",
	"integrations.media.ffmpegPath":          "FILEBROWSER_FFMPEG_PATH",
}

// Read from Config on every use, so a change applies without a restart. Only numbers and
// switches: requests read them while they change.
var liveConfigPaths = []string{
	"server.searchResultsLimit",
	"server.minSearchLength",
	"server.disablePreviews",
	"server.disablePreviewResize",
	"server.disableTypeDetectionByHeader",
	"server.maxArchiveSize",
	"auth.tokenExpirationHours",
	"auth.methods.password.minLength",
	"auth.methods.password.signup",
	"auth.methods.password.enforcedOtp",
	"auth.methods.guest.enabled",
	"http.disableRateLimit",
	"frontend.disableNavButtons",
	"frontend.styling.disableEventThemes",
}

// Not on the page: other pages set them, or they have no effect.
var hiddenConfigPaths = []string{
	"userDefaults",
	"shareDefaults",
	"server.sources.config.defaultPermissions",
	"server.indexSqlConfig.fts5",
	"frontend.disableUsedPercentage",
	"frontend.disablePWAInstall",
}

const (
	configKindBool    = "bool"
	configKindInt     = "int"
	configKindString  = "string"
	configKindSection = "section"
	configKindList    = "list"  // of texts
	configKindInts    = "ints"  // list of numbers
	configKindItems   = "items" // list of objects
	configKindMap     = "map"   // objects by name
)

// ConfigField describes a setting of the config file.
type ConfigField struct {
	Key         string   `json:"key"`
	Kind        string   `json:"kind"`
	Description string   `json:"description,omitempty"`
	Default     any      `json:"default,omitempty"`
	Options     []string `json:"options,omitempty"`
	// The options are combined with "|"
	Multiple bool `json:"multiple,omitempty"`
	Secret   bool `json:"secret,omitempty"`
	// Changes apply without a restart
	Live bool `json:"live,omitempty"`
	// Environment variable that sets it in place of the file
	Env string `json:"env,omitempty"`
	// Other config file that has the section
	File   string        `json:"file,omitempty"`
	Fields []ConfigField `json:"fields,omitempty"`
}

// ConfigFile is the config file as the settings page shows it.
type ConfigFile struct {
	Path     string        `json:"path"`
	Writable bool          `json:"writable"`
	Fields   []ConfigField `json:"fields"`
	// What the files set, with secrets replaced
	Values map[string]any `json:"values"`
	// The files differ from what the server runs with
	RestartRequired bool `json:"restartRequired"`
}

type configFiles struct {
	auxiliary []yamlFile
	main      []byte
	values    map[string]any
}

func rememberLoadedConfig(path string) {
	configFileMu.Lock()
	defer configFileMu.Unlock()
	configFilePath = path
	loadedConfig = nil
	if files, err := readConfigFiles(); err == nil {
		loadedConfig = files.values
	}
}

func readConfigFiles() (*configFiles, error) {
	files := &configFiles{values: map[string]any{}}
	if _, err := os.Stat(configFilePath); errors.Is(err, os.ErrNotExist) {
		return files, nil
	}
	var err error
	if files.auxiliary, files.main, err = readYAMLFiles(configFilePath); err != nil {
		return nil, err
	}
	files.values, err = decodeConfig(combineYAML(files.auxiliary, files.main))
	return files, err
}

func decodeConfig(content []byte) (map[string]any, error) {
	values := map[string]any{}
	if err := goyaml.Unmarshal(content, &values); err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}
	return values, nil
}

// ReadConfigFile returns the settings of the config file. descriptions is the content of
// config.generated.yaml.
func ReadConfigFile(descriptions string) (*ConfigFile, error) {
	configFileMu.Lock()
	defer configFileMu.Unlock()
	files, err := readConfigFiles()
	if err != nil {
		return nil, err
	}
	fields, err := configFields(descriptions, files)
	if err != nil {
		return nil, err
	}
	return &ConfigFile{
		Path:            configFilePath,
		Writable:        configFileWritable(),
		Fields:          fields,
		Values:          maskSecrets(fields, files.values),
		RestartRequired: !sameConfig(files.values, loadedConfig),
	}, nil
}

func configFileWritable() bool {
	file, err := os.OpenFile(configFilePath, os.O_WRONLY, 0)
	if err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	file.Close()
	return true
}

// ConfigFileContent returns the content of the main config file, for a check before a restart.
func ConfigFileContent() (path string, content []byte, err error) {
	configFileMu.Lock()
	defer configFileMu.Unlock()
	content, err = os.ReadFile(configFilePath)
	return configFilePath, content, err
}

// ChangeConfigFile applies a patch to the config file: null removes a setting, lists are
// replaced as a whole. check decides whether the server could start with the new content.
func ChangeConfigFile(descriptions string, patch map[string]any, check func(path string, content []byte) error) error {
	configFileMu.Lock()
	defer configFileMu.Unlock()
	files, err := readConfigFiles()
	if err != nil {
		return err
	}
	fields, err := configFields(descriptions, files)
	if err != nil {
		return err
	}
	root := ConfigField{Kind: configKindSection, Fields: fields}
	if err = validateConfigPatch(root, patch, ""); err != nil {
		return err
	}
	if files.main == nil {
		files.main = []byte(newConfigFile)
		if files.values, err = decodeConfig(files.main); err != nil {
			return err
		}
	}
	expected := mergeConfigPatch(files.values, patch)
	content, err := patchConfigContent(files, patch, expected)
	if err != nil {
		return err
	}
	if err = check(configFilePath, content); err != nil {
		return err
	}
	if err = writeConfigFile(content); err != nil {
		return err
	}
	applyLiveConfig(expected)
	return nil
}

// configFields builds the description of the settings from the generated config: it has all
// of them in a sensible order, with their comments and default values.
func configFields(descriptions string, files *configFiles) ([]ConfigField, error) {
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(descriptions), &document); err != nil {
		return nil, fmt.Errorf("read setting descriptions: %w", err)
	}
	if len(document.Content) == 0 {
		return nil, errors.New("the setting descriptions are missing")
	}
	fields := describeFields(document.Content[0], reflect.TypeFor[Settings](), "", false)
	inMain := map[string]any{}
	// The main file alone can refer to anchors of the others, so only its keys are read
	var main yaml.Node
	if yaml.Unmarshal(files.main, &main) == nil && len(main.Content) > 0 {
		for i := 0; i+1 < len(main.Content[0].Content); i += 2 {
			inMain[main.Content[0].Content[i].Value] = true
		}
	}
	topLevel := regexp.MustCompile(`(?m)^([A-Za-z]+)\s*:`)
	for i := range fields {
		if inMain[fields[i].Key] != nil {
			continue
		}
		for _, file := range files.auxiliary {
			for _, match := range topLevel.FindAllSubmatch(file.content, -1) {
				if string(match[1]) == fields[i].Key {
					fields[i].File = file.path
				}
			}
		}
	}
	return fields, nil
}

func describeFields(node *yaml.Node, t reflect.Type, path string, inItem bool) []ConfigField {
	var fields []ConfigField
	if node.Kind != yaml.MappingNode {
		return fields
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		fieldPath := strings.TrimPrefix(path+"."+key.Value, ".")
		structField, ok := fieldByJSONName(t, key.Value)
		if !ok || slices.Contains(hiddenConfigPaths, fieldPath) {
			continue
		}
		field := ConfigField{
			Key:     key.Value,
			Live:    slices.Contains(liveConfigPaths, fieldPath),
			Options: validateOptions(structField.Tag.Get("validate")),
		}
		field.Description, field.Secret = describeComment(cmp.Or(value.LineComment, key.LineComment))
		if name := configEnvOverrides[fieldPath]; os.Getenv(name) != "" {
			field.Env = name
		}
		if fieldPath == "server.logging.levels" || fieldPath == "server.logging.apiLevels" {
			// The most detailed first: the logger goes by the first one
			field.Options, field.Multiple = []string{"debug", "info", "warning", "error", "disabled"}, true
		}

		fieldType := structField.Type
		for fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}
		switch fieldType.Kind() {
		case reflect.Bool:
			field.Kind = configKindBool
		case reflect.Int, reflect.Int64:
			field.Kind = configKindInt
		case reflect.String:
			field.Kind = configKindString
		case reflect.Struct:
			field.Kind = configKindSection
			field.Fields = describeFields(value, fieldType, fieldPath, inItem)
		case reflect.Map:
			field.Kind = configKindMap
			if len(value.Content) > 1 {
				field.Fields = describeFields(value.Content[1], elementType(fieldType), fieldPath, true)
			}
		case reflect.Slice:
			switch elementType(fieldType).Kind() {
			case reflect.Struct:
				field.Kind = configKindItems
				if len(value.Content) > 0 {
					field.Fields = describeFields(value.Content[0], elementType(fieldType), fieldPath, true)
				}
			case reflect.Int:
				field.Kind = configKindInts
			default:
				field.Kind = configKindList
			}
		default:
			continue
		}
		if field.Kind == configKindSection && len(field.Fields) == 0 {
			continue
		}
		// The values within lists are examples
		if value.Kind == yaml.ScalarNode && !inItem && !field.Secret {
			_ = value.Decode(&field.Default)
		}
		fields = append(fields, field)
	}
	return fields
}

func elementType(t reflect.Type) reflect.Type {
	t = t.Elem()
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

func fieldByJSONName(t reflect.Type, name string) (reflect.StructField, bool) {
	for _, field := range reflect.VisibleFields(t) {
		if jsonName, _, _ := strings.Cut(field.Tag.Get("json"), ","); jsonName == name {
			return field, true
		}
	}
	return reflect.StructField{}, false
}

func validateOptions(tag string) []string {
	for _, rule := range strings.Split(tag, ",") {
		if options, ok := strings.CutPrefix(rule, "oneof="); ok {
			return strings.Fields(options)
		}
	}
	return nil
}

var validateNote = regexp.MustCompile(`\s*validate:\S+(\s[^:]*)?$`)

func describeComment(comment string) (description string, secret bool) {
	description = strings.TrimSpace(strings.TrimPrefix(comment, "#"))
	description = validateNote.ReplaceAllString(description, "")
	if text, ok := strings.CutPrefix(description, "secret:"); ok {
		return strings.TrimSpace(text), true
	}
	return description, false
}

func maskSecrets(fields []ConfigField, values map[string]any) map[string]any {
	masked := map[string]any{}
	for _, field := range fields {
		value, ok := values[field.Key]
		if !ok {
			continue
		}
		section, isSection := value.(map[string]any)
		text, isText := value.(string)
		switch {
		case field.Kind == configKindSection && isSection:
			value = maskSecrets(field.Fields, section)
		case field.Secret && (!isText || text != "" && !isSingleEnvReference(text)):
			value = redactPlaceholder
		}
		masked[field.Key] = value
	}
	return masked
}

func validateConfigPatch(parent ConfigField, patch map[string]any, path string) error {
	for key, value := range patch {
		fieldPath := strings.TrimPrefix(path+"."+key, ".")
		index := slices.IndexFunc(parent.Fields, func(field ConfigField) bool { return field.Key == key })
		if index < 0 {
			return fmt.Errorf("%w: unknown setting %s", ErrConfigChange, fieldPath)
		}
		field := parent.Fields[index]
		if field.File != "" {
			return fmt.Errorf("%w: %s is set in %s", ErrConfigChange, fieldPath, field.File)
		}
		if field.Kind == configKindSection {
			section, ok := value.(map[string]any)
			if !ok {
				return fmt.Errorf("%w: %s is a section", ErrConfigChange, fieldPath)
			}
			if err := validateConfigPatch(field, section, fieldPath); err != nil {
				return err
			}
		} else if value == redactPlaceholder {
			return fmt.Errorf("%w: %s has no new value", ErrConfigChange, fieldPath)
		}
	}
	return nil
}

func mergeConfigPatch(values, patch map[string]any) map[string]any {
	merged := make(map[string]any, len(values))
	for key, value := range values {
		merged[key] = value
	}
	for key, change := range patch {
		section, isSection := change.(map[string]any)
		current, isCurrentSection := merged[key].(map[string]any)
		switch {
		case change == nil:
			delete(merged, key)
		case isSection && (isCurrentSection || merged[key] == nil):
			merged[key] = mergeConfigPatch(current, section)
		default:
			merged[key] = change
		}
	}
	return merged
}

// Marks the empty lines of the file, which the YAML library would drop
const emptyLineMark = "#\u2063empty-line"

var (
	emptyLine       = regexp.MustCompile(`(?m)^[ \t]*$`)
	markedEmptyLine = regexp.MustCompile(`(?m)^[ \t]*` + emptyLineMark + `$`)
)

// patchConfigContent changes the text of the main file and makes sure that it then means
// exactly what was asked for.
func patchConfigContent(files *configFiles, patch, expected map[string]any) ([]byte, error) {
	main := bytes.ReplaceAll(files.main, []byte("\r\n"), []byte("\n"))
	attempts := [][]byte{
		emptyLine.ReplaceAll(bytes.TrimRight(main, "\n"), []byte(emptyLineMark)),
		main, // the marks do not work within texts of several lines
	}
	for _, attempt := range attempts {
		content, err := patchYAML(files.auxiliary, attempt, patch)
		if err != nil {
			continue
		}
		content = markedEmptyLine.ReplaceAll(content, nil)
		values, err := decodeConfig(combineYAML(files.auxiliary, content))
		if err == nil && sameConfig(values, expected) {
			return content, nil
		}
	}
	return nil, fmt.Errorf("%w: it is written in a way that needs an edit by hand, for example with anchors", ErrConfigChange)
}

func patchYAML(auxiliary []yamlFile, main []byte, patch map[string]any) ([]byte, error) {
	// The main file can refer to anchors of the others, so they are read together
	var others, document yaml.Node
	if err := yaml.Unmarshal(combineYAML(auxiliary, nil), &others); err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(combineYAML(auxiliary, main), &document); err != nil {
		return nil, err
	}
	if len(document.Content) == 0 {
		document = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}
	if document.Content[0].Kind != yaml.MappingNode {
		return nil, ErrConfigChange
	}
	if len(others.Content) > 0 {
		document.Content[0].Content = document.Content[0].Content[len(others.Content[0].Content):]
	}
	patchMapping(document.Content[0], patch)
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(&document); err != nil {
		return nil, err
	}
	return out.Bytes(), encoder.Close()
}

func patchMapping(mapping *yaml.Node, patch map[string]any) {
	for _, key := range sortedKeys(patch) {
		change := patch[key]
		index := mappingIndex(mapping, key)
		if change == nil {
			if index >= 0 {
				mapping.Content = slices.Delete(mapping.Content, index, index+2)
			}
			continue
		}
		if index < 0 {
			index = appendKey(mapping, key, &yaml.Node{})
		}
		value := mapping.Content[index+1]
		section, isSection := change.(map[string]any)
		if !isSection {
			mapping.Content[index+1] = replaceNode(value, change)
			continue
		}
		if value.Kind != yaml.MappingNode {
			value = &yaml.Node{Kind: yaml.MappingNode}
			mapping.Content[index+1] = value
		}
		patchMapping(value, section)
		if len(value.Content) == 0 {
			mapping.Content = slices.Delete(mapping.Content, index, index+2)
		}
	}
}

// replaceNode returns the node for a value and keeps the parts of the old one that stay.
func replaceNode(old *yaml.Node, value any) *yaml.Node {
	var oldValue any
	if old.Kind != 0 && old.Decode(&oldValue) == nil && sameConfig(oldValue, value) {
		return old
	}
	node := &yaml.Node{HeadComment: old.HeadComment, LineComment: old.LineComment, FootComment: old.FootComment}
	switch value := value.(type) {
	case map[string]any:
		node.Kind = yaml.MappingNode
		if old.Kind == yaml.MappingNode {
			node = old
			for i := len(old.Content) - 2; i >= 0; i -= 2 {
				if _, ok := value[old.Content[i].Value]; !ok {
					node.Content = slices.Delete(node.Content, i, i+2)
				}
			}
		}
		for _, key := range sortedKeys(value) {
			if index := mappingIndex(node, key); index >= 0 {
				node.Content[index+1] = replaceNode(node.Content[index+1], value[key])
			} else {
				appendKey(node, key, replaceNode(&yaml.Node{}, value[key]))
			}
		}
	case []any:
		node.Kind = yaml.SequenceNode
		var left []*yaml.Node
		if old.Kind == yaml.SequenceNode {
			left = slices.Clone(old.Content)
		}
		node.Content = make([]*yaml.Node, len(value))
		// Unchanged entries keep their own comments when others are added or removed
		for i, item := range value {
			for j, candidate := range left {
				var candidateValue any
				if candidate != nil && candidate.Decode(&candidateValue) == nil && sameConfig(candidateValue, item) {
					node.Content[i], left[j] = candidate, nil
					break
				}
			}
		}
		for i, item := range value {
			if node.Content[i] != nil {
				continue
			}
			from := &yaml.Node{}
			if i < len(left) && left[i] != nil {
				from, left[i] = left[i], nil
			}
			node.Content[i] = replaceNode(from, item)
		}
	case string:
		node.Kind, node.Tag, node.Value, node.Style = yaml.ScalarNode, "!!str", value, yaml.DoubleQuotedStyle
	case bool:
		node.Kind, node.Tag, node.Value = yaml.ScalarNode, "!!bool", strconv.FormatBool(value)
	default:
		node.Kind, node.Value = yaml.ScalarNode, fmt.Sprint(value)
	}
	return node
}

func appendKey(mapping *yaml.Node, key string, value *yaml.Node) int {
	keyNode := &yaml.Node{Kind: yaml.ScalarNode, Value: key}
	index := len(mapping.Content)
	if index > 0 {
		// What follows the last entry, such as an empty line, stays at the end
		last := mapping.Content[index-2]
		keyNode.FootComment, last.FootComment = last.FootComment, ""
	}
	mapping.Content = append(mapping.Content, keyNode, value)
	return index
}

func mappingIndex(mapping *yaml.Node, key string) int {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return i
		}
	}
	return -1
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// sameConfig compares values that may come from JSON or YAML. Empty sections mean nothing.
func sameConfig(a, b any) bool {
	left, errLeft := json.Marshal(withoutEmpty(a))
	right, errRight := json.Marshal(withoutEmpty(b))
	return errLeft == nil && errRight == nil && bytes.Equal(left, right)
}

func withoutEmpty(value any) any {
	switch value := value.(type) {
	case map[string]any:
		result := map[string]any{}
		for key, entry := range value {
			if entry = withoutEmpty(entry); entry != nil {
				result[key] = entry
			}
		}
		if len(result) == 0 {
			return nil
		}
		return result
	case []any:
		result := make([]any, len(value))
		for i, entry := range value {
			result[i] = withoutEmpty(entry)
		}
		return result
	default:
		return value
	}
}

// writeConfigFile keeps the version before in a second file. It writes into the existing file,
// because a file that is mounted into a container cannot be replaced.
func writeConfigFile(content []byte) error {
	mode := os.FileMode(0o600)
	if info, err := os.Stat(configFilePath); err == nil {
		mode = info.Mode().Perm()
		if old, err := os.ReadFile(configFilePath); err == nil {
			if err := os.WriteFile(configFilePath+".previous", old, mode); err != nil {
				logger.Warningf("the previous version of the config file could not be kept: %v", err)
			}
		}
	}
	if err := os.WriteFile(configFilePath, content, mode); err != nil {
		return fmt.Errorf("write config file: %w", err)
	}
	return nil
}

func applyLiveConfig(values map[string]any) {
	defaults := SetDefaults(false)
	for _, path := range liveConfigPaths {
		keys := strings.Split(path, ".")
		target := configValueAt(reflect.ValueOf(&Config).Elem(), keys)
		value, isSet := valueAt(values, keys)
		if !isSet {
			target.Set(configValueAt(reflect.ValueOf(&defaults).Elem(), keys))
		} else if text, err := json.Marshal(expandConfigEnvValue(value)); err != nil || json.Unmarshal(text, target.Addr().Interface()) != nil {
			continue
		}
		loadedConfig = withValueAt(loadedConfig, keys, value)
	}
	if Config.Server.MinSearchLength == 0 {
		Config.Server.MinSearchLength = defaultMinSearchLength
	}
	if Config.Auth.Methods.NoAuth {
		Config.Auth.Methods.GuestAuth.Enabled = false // as in setupAuth
	}
}

func configValueAt(value reflect.Value, keys []string) reflect.Value {
	for _, key := range keys {
		if field, ok := fieldByJSONName(value.Type(), key); ok {
			value = value.FieldByIndex(field.Index)
		}
	}
	return value
}

func valueAt(values map[string]any, keys []string) (any, bool) {
	value, ok := values[keys[0]]
	if len(keys) == 1 || !ok {
		return value, ok
	}
	section, ok := value.(map[string]any)
	if !ok {
		return nil, false
	}
	return valueAt(section, keys[1:])
}

func withValueAt(values map[string]any, keys []string, value any) map[string]any {
	for _, key := range slices.Backward(keys) {
		value = map[string]any{key: value}
	}
	patch, _ := value.(map[string]any)
	return mergeConfigPatch(values, patch)
}
