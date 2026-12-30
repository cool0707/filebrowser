package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
	"github.com/gtsteffaniak/go-logger/logger"
)

const configCheckTimeout = 30 * time.Second

var (
	restartRequested = make(chan struct{}, 1)
	serverStarted    = time.Now().UnixNano()
	// Replaced in tests
	checkConfig = runConfigCheck
)

// RestartRequested receives when an admin asked for a restart of the server.
func RestartRequested() <-chan struct{} {
	return restartRequested
}

type configFileResponse struct {
	*settings.ConfigFile
	// Differs after a restart
	Instance string `json:"instance"`
}

func renderConfigFile(w http.ResponseWriter, r *http.Request) (int, error) {
	descriptions, err := readEmbeddedConfigYaml()
	if err != nil {
		return http.StatusInternalServerError, err
	}
	file, err := settings.ReadConfigFile(descriptions)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return RenderJSON(w, r, configFileResponse{ConfigFile: file, Instance: strconv.FormatInt(serverStarted, 36)})
}

// settingsConfigFileGetHandler returns the settings of the config file.
// @Summary Get the settings of the config file
// @Description Returns the settings that the config file can have, with their descriptions, defaults and current values. Secrets are replaced.
// @Tags Settings
// @Produce json
// @Success 200 {object} configFileResponse "Settings of the config file"
// @Failure 403 {object} map[string]string "Forbidden"
// @Router /api/settings/config-file [get]
func settingsConfigFileGetHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	return renderConfigFile(w, r)
}

// settingsConfigFilePatchHandler changes the config file.
// @Summary Change the config file
// @Description Merges the given settings into the config file. null removes a setting, lists are replaced. Nothing is saved when the server could not start with the result.
// @Tags Settings
// @Accept json
// @Produce json
// @Param body body object true "Changed settings, nested like the config file"
// @Success 200 {object} configFileResponse "Settings of the config file"
// @Failure 400 {object} map[string]string "The server could not start with these settings"
// @Failure 403 {object} map[string]string "Forbidden"
// @Router /api/settings/config-file [patch]
func settingsConfigFilePatchHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	body, err := readSettingsPatchBody(w, r)
	if err != nil {
		return http.StatusBadRequest, err
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var patch map[string]any
	if err = decoder.Decode(&patch); err != nil {
		return http.StatusBadRequest, fmt.Errorf("invalid settings: %w", err)
	}
	if len(patch) == 0 {
		return http.StatusBadRequest, errors.New("no settings to change")
	}
	if err = checkGuestPatch(patch); err != nil {
		return http.StatusBadRequest, err
	}
	descriptions, err := readEmbeddedConfigYaml()
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if err = settings.ChangeConfigFile(descriptions, patch, checkConfig); err != nil {
		return http.StatusBadRequest, err
	}
	logger.Infof("config file changed by %s", d.User.Username)
	initGuestUser() // guest mode may be on now
	return renderConfigFile(w, r)
}

// settingsRestartHandler restarts the server.
// @Summary Restart the server
// @Description Shuts the server down gracefully and starts it again with the current config file. Refused when it could not start with it.
// @Tags Settings
// @Success 202 "The restart begins"
// @Failure 400 {object} map[string]string "The server could not start with the config file"
// @Failure 403 {object} map[string]string "Forbidden"
// @Router /api/settings/restart [post]
func settingsRestartHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	path, content, err := settings.ConfigFileContent()
	if err == nil {
		err = checkConfig(path, content)
	} else if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if err != nil {
		return http.StatusBadRequest, err
	}
	logger.Infof("restart requested by %s", d.User.Username)
	w.WriteHeader(http.StatusAccepted)
	// The answer has to be out before the server stops
	time.AfterFunc(300*time.Millisecond, func() {
		select {
		case restartRequested <- struct{}{}:
		default:
		}
	})
	return 0, nil
}

// runConfigCheck tries the config in another process, because loading it changes global state
// and ends the process on some errors.
func runConfigCheck(path string, content []byte) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), configCheckTimeout)
	defer cancel()
	// #nosec G204 -- runs this program itself
	command := exec.CommandContext(ctx, executable, "check-config", "--config", path)
	command.Env = append(os.Environ(), settings.RunningPortEnv+"="+strconv.Itoa(settings.Config.Http.Port))
	command.Stdin = bytes.NewReader(content)
	output, err := command.CombinedOutput()
	if ctx.Err() != nil {
		return errors.New("the check of the settings took too long")
	}
	if err != nil {
		return fmt.Errorf("the server could not start with these settings: %s", checkFailure(string(output)))
	}
	return nil
}

var (
	colorCode = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	logPrefix = regexp.MustCompile(`^\d\S* \S+\s*\[[A-Z ]+\]\s*(\S+\.go:\d+:\s*)?`)
)

// checkFailure returns the reason from the output of a failed check: the returned error, or
// the last line of the log when the server code itself ended the process.
func checkFailure(output string) string {
	output = strings.TrimSpace(colorCode.ReplaceAllString(output, ""))
	if _, message, ok := strings.Cut(output, "filebrowser: error: "); ok {
		first, _, _ := strings.Cut(message, "\n")
		return first
	}
	lines := strings.Split(output, "\n")
	return logPrefix.ReplaceAllString(lines[len(lines)-1], "")
}
