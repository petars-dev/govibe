package kernel

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/petars-dev/govibe/config"
)

func loadConfig(app App, inspect bool) (config.Config, error) {
	if app.Config != nil {
		if app.Settings != nil || app.ConfigFile != "" {
			return config.Config{}, errors.New("remove legacy App.Config before using Settings or --config")
		}
		return config.Load(app.Config)
	}
	path := app.ConfigFile
	if path == "" {
		exe, err := os.Executable()
		if err != nil {
			return config.Config{}, err
		}
		path = filepath.Join(filepath.Dir(exe), config.File)
	}
	f, err := os.Open(path)
	if app.ConfigFile == "" && errors.Is(err, os.ErrNotExist) && mountDev != nil {
		path = filepath.Join(FindRoot(os.Getenv("GOVIBE_ROOT")), config.File)
		f, err = os.Open(path)
	}
	var reader io.Reader
	if err == nil {
		defer f.Close()
		reader = f
	} else if app.ConfigFile != "" || !errors.Is(err, os.ErrNotExist) {
		return config.Config{}, err
	}
	resolve := app.Settings.Resolve
	if inspect {
		resolve = app.Settings.Describe
	}
	cfg, err := resolve(reader)
	if err != nil {
		return config.Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}
