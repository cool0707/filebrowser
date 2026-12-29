package settings

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"

	"github.com/gtsteffaniak/go-logger/logger"
)

// RunningPortEnv tells the check which port the running server itself uses.
const RunningPortEnv = "FILEBROWSER_CHECK_RUNNING_PORT"

// CheckConfig finds out whether the server would start with this content of the config file.
// It fills Config and can end the process, so run it in a process of its own.
func CheckConfig(configFile string, content []byte) error {
	Env.IsCLIMode = true
	configContentOverride = content
	if err := loadConfigWithDefaults(configFile, false); err != nil {
		return err
	}
	if err := ValidateConfig(Config); err != nil {
		return err
	}
	for i := range Config.Server.Logging {
		cfg := &Config.Server.Logging[i]
		if _, err := logger.NewLogger(loggerConfig(cfg, cfg.Levels, cfg.ApiFilter)); err != nil {
			return fmt.Errorf("server.logging: %w", err)
		}
	}
	if Config.Server.NumImageProcessors < 1 {
		return errors.New("server.numImageProcessors must be at least 1")
	}
	if err := checkDirectories(); err != nil {
		return err
	}
	setupHttp()
	setupAuth(false)
	setupSources(false)
	if len(Config.Server.SourceMap) == 0 {
		return errors.New("server.sources: at least one source has to be enabled")
	}
	return checkListen()
}

func checkDirectories() error {
	if err := os.MkdirAll(Config.Server.CacheDir, 0o755); err != nil {
		return fmt.Errorf("server.cacheDir: %w", err)
	}
	file, err := os.CreateTemp(Config.Server.CacheDir, "config_check_*.tmp")
	if err != nil {
		return fmt.Errorf("server.cacheDir: %w", err)
	}
	file.Close()
	os.Remove(file.Name())
	info, err := os.Stat(filepath.Dir(Config.Server.DatabaseV2.Path))
	if err != nil {
		return fmt.Errorf("server.database.path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("server.database.path: %s is not a directory", filepath.Dir(Config.Server.DatabaseV2.Path))
	}
	return nil
}

func checkListen() error {
	if Config.Http.Socket != "" {
		if _, err := os.Stat(filepath.Dir(Config.Http.Socket)); err != nil {
			return fmt.Errorf("http.socket: %w", err)
		}
		return nil
	}
	if Config.Http.TLSCert != "" && Config.Http.TLSKey != "" {
		if _, err := tls.LoadX509KeyPair(Config.Http.TLSCert, Config.Http.TLSKey); err != nil {
			return fmt.Errorf("http.tlsCert, http.tlsKey: %w", err)
		}
	}
	if os.Getenv(RunningPortEnv) == fmt.Sprint(Config.Http.Port) {
		return nil
	}
	listener, err := net.Listen("tcp", HTTPListenAddr(Config.Http.ListenAddress, Config.Http.Port))
	if err != nil {
		return fmt.Errorf("http.port: %w", err)
	}
	return listener.Close()
}
