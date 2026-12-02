package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"nyra-nexus/desktop/internal/core"
	"nyra-nexus/desktop/internal/peer"
)

//go:embed all:frontend/dist
var frontend embed.FS

type Desktop struct {
	mu      sync.Mutex
	dataDir string
	client  *peer.Client
}

func (d *Desktop) Reconnect() (core.Health, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.client != nil {
		d.client.Close()
		d.client = nil
	}
	executable, err := os.Executable()
	if err != nil {
		return core.Health{}, err
	}
	command := exec.Command(executable, "--core", "--data-dir", d.dataDir)
	command.Stderr = os.Stderr
	client, health, err := peer.Start(command)
	if err != nil {
		return core.Health{}, err
	}
	d.client = client
	return health, nil
}

func (d *Desktop) call(method string, params, result any) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.client == nil {
		return errors.New("connect to the local core first")
	}
	return d.client.Call(method, params, result)
}

func (d *Desktop) Projects(after string) ([]core.Project, error) {
	var projects []core.Project
	err := d.call("projects.list", core.ProjectCursor{After: after}, &projects)
	return projects, err
}

func (d *Desktop) RegisterProject(name, root string) (core.Project, error) {
	var project core.Project
	err := d.call("projects.register", core.RegisterParams{Name: name, Root: root}, &project)
	return project, err
}

func (d *Desktop) Events(after int64) ([]core.Event, error) {
	var events []core.Event
	err := d.call("events.replay", core.EventCursor{After: after}, &events)
	return events, err
}

func (d *Desktop) Providers(after string) ([]core.Provider, error) {
	var items []core.Provider
	err := d.call("providers.list", core.ProjectCursor{After: after}, &items)
	return items, err
}

func (d *Desktop) SaveProvider(item core.Provider) (core.Provider, error) {
	var saved core.Provider
	err := d.call("providers.save", item, &saved)
	return saved, err
}

func (d *Desktop) RemoveProvider(id string) error {
	return d.call("providers.remove", id, &struct{}{})
}

func (d *Desktop) CheckProvider(endpoint string) (core.ProviderCheck, error) {
	var result core.ProviderCheck
	err := d.call("providers.check", endpoint, &result)
	return result, err
}

func (d *Desktop) shutdown(context.Context) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.client != nil {
		d.client.Close()
		d.client = nil
	}
}

func defaultDataDir() (string, error) {
	if runtime.GOOS == "windows" {
		dir := os.Getenv("LOCALAPPDATA")
		if !filepath.IsAbs(dir) {
			return "", errors.New("LOCALAPPDATA must specify an absolute path")
		}
		return filepath.Join(dir, "Nyra_Nexus", "desktop-v1"), nil
	}
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, "nyra-nexus", "desktop-v1"), nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "nyra-nexus", "desktop-v1"), err
}

func run() error {
	internal := flag.Bool("core", false, "start the internal pipe service")
	dataDir := flag.String("data-dir", "", "use a dedicated registry directory")
	flag.Parse()
	if flag.NArg() != 0 {
		return errors.New("unexpected command-line argument")
	}
	if *dataDir == "" {
		var err error
		*dataDir, err = defaultDataDir()
		if err != nil {
			return err
		}
	}
	if !filepath.IsAbs(*dataDir) {
		return errors.New("data directory must be absolute")
	}
	if *internal {
		store, err := core.Open(*dataDir)
		if err != nil {
			return err
		}
		defer store.Close()
		return core.Serve(store, os.Stdin, os.Stdout)
	}
	assets, err := fs.Sub(frontend, "frontend/dist")
	if err != nil {
		return err
	}
	desktop := &Desktop{dataDir: *dataDir}
	app := &options.App{
		Title: "Nyra_Nexus", Width: 1440, Height: 900, MinWidth: 800, MinHeight: 540,
		AssetServer: &assetserver.Options{Assets: assets},
		OnShutdown:  desktop.shutdown,
		Bind:        []interface{}{desktop},
	}
	if runtime.GOOS == "windows" {
		var window context.Context
		ready := make(chan struct{})
		app.OnStartup = func(ctx context.Context) { window = ctx; close(ready) }
		key := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(*dataDir))))
		app.SingleInstanceLock = &options.SingleInstanceLock{
			UniqueId: fmt.Sprintf("nyra-nexus-%x", key[:16]),
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				select {
				case <-ready:
					wailsruntime.WindowUnminimise(window)
					wailsruntime.WindowShow(window)
				default:
				}
			},
		}
	}
	return wails.Run(app)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
