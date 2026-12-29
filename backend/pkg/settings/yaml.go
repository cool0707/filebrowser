package settings

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// combineYAMLFiles combines multiple YAML files from a directory into a single YAML document
// This allows YAML anchors defined in one file to be referenced in another
//
// Pattern matching: If main config is "config.yaml", only files matching "*-config.yaml" are merged
// Examples:
//   - config.yaml + server-config.yaml + auth-config.yaml
//   - test.yaml + database-test.yaml + frontend-test.yaml
//   - myapp.yml + server-myapp.yml
func combineYAMLFiles(configFilePath string) ([]byte, error) {
	auxiliary, main, err := readYAMLFiles(configFilePath)
	if err != nil {
		return nil, err
	}
	if configContentOverride != nil {
		main = configContentOverride
	}
	return combineYAML(auxiliary, main), nil
}

type yamlFile struct {
	path    string
	content []byte
}

func readYAMLFiles(configFilePath string) (auxiliary []yamlFile, main []byte, err error) {
	absPath, err := AbsPath(configFilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to resolve config file path: %v", err)
	}

	configDir := filepath.Dir(absPath)
	configFileName := filepath.Base(absPath)

	// Extract base name pattern for matching related config files
	// e.g., "config.yaml" -> match "*-config.yaml"
	//       "test.yml" -> match "*-test.yml"
	ext := filepath.Ext(configFileName)
	baseName := strings.TrimSuffix(configFileName, ext)
	pattern := "-" + baseName + ext

	// Find all YAML files in the directory that match the pattern
	entries, err := os.ReadDir(configDir)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read config directory: %v", err)
	}

	var yamlFiles []string
	var mainConfigContent []byte

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		// Skip hidden files (dotfiles like .goreleaser.yaml)
		if strings.HasPrefix(name, ".") {
			continue
		}

		fileExt := strings.ToLower(filepath.Ext(name))

		// Only process .yaml and .yml files
		if fileExt != ".yaml" && fileExt != ".yml" {
			continue
		}

		fullPath := filepath.Join(configDir, name)

		// Keep track of the main config file to process it last
		if name == configFileName {
			content, err := os.ReadFile(fullPath)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to read main config file: %v", err)
			}
			mainConfigContent = content
		} else if strings.HasSuffix(name, pattern) {
			// Only include files that match the pattern (e.g., *-config.yaml)
			yamlFiles = append(yamlFiles, fullPath)
		}
	}

	// Sort the auxiliary files for consistent ordering
	sort.Strings(yamlFiles)

	for _, file := range yamlFiles {
		content, err := os.ReadFile(file)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read YAML file %s: %v", file, err)
		}
		auxiliary = append(auxiliary, yamlFile{path: file, content: content})
	}
	return auxiliary, mainConfigContent, nil
}

// combineYAML joins the files as raw text into a single document.
// There are no `---` separators because anchors don't work across document boundaries.
// The auxiliary files (typically anchor definitions) come before the main one that refers to them.
func combineYAML(auxiliary []yamlFile, main []byte) []byte {
	var combined bytes.Buffer
	for _, file := range auxiliary {
		combined.Write(file.content)
		combined.WriteString("\n")
	}
	combined.Write(main)
	return combined.Bytes()
}
