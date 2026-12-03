package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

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
	window  context.Context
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

func (d *Desktop) SetProviderCredential(id, key string) error {
	return d.call("providers.credential", core.ProviderCredential{ID: id, Key: key}, &struct{}{})
}
func (d *Desktop) DiscoverProvider(p core.DiscoveryParams) (core.ProviderCheck, error) {
	var result core.ProviderCheck
	err := d.call("providers.discover", p, &result)
	return result, err
}
func (d *Desktop) StartChat(p core.ChatParams) (core.ChatState, error) {
	var result core.ChatState
	err := d.call("chat.start", p, &result)
	return result, err
}
func (d *Desktop) ChatStatus(id string) (core.ChatState, error) {
	var result core.ChatState
	err := d.call("chat.status", id, &result)
	return result, err
}
func (d *Desktop) CancelChat(id string) error { return d.call("chat.cancel", id, &struct{}{}) }

func (d *Desktop) ChooseProjectFolder() (string, error) {
	if d.window == nil {
		return "", errors.New("window unavailable")
	}
	return wailsruntime.OpenDirectoryDialog(d.window, wailsruntime.OpenDialogOptions{Title: "Select existing project folder"})
}
func (d *Desktop) RunHistory() ([]core.RunSummary, error) {
	var result []core.RunSummary
	err := d.call("team.history", nil, &result)
	return result, err
}
func (d *Desktop) GetTeamRun(id string) (core.TeamRun, error) {
	var result core.TeamRun
	err := d.call("team.get", id, &result)
	return result, err
}
func (d *Desktop) GetProposal(id string) (core.Proposal, error) {
	var result core.Proposal
	err := d.call("team.proposal", id, &result)
	return result, err
}
func (d *Desktop) ExportProposal(id string) (string, error) {
	if d.window == nil {
		return "", errors.New("window unavailable")
	}
	path, err := wailsruntime.SaveFileDialog(d.window, wailsruntime.SaveDialogOptions{Title: "Export unverified source proposal", DefaultFilename: "Nyra-proposal.zip", Filters: []wailsruntime.FileFilter{{DisplayName: "ZIP archive", Pattern: "*.zip"}}})
	if err != nil || path == "" {
		return path, err
	}
	if filepath.Ext(path) == "" {
		path += ".zip"
	}
	err = d.call("team.export", core.ExportParams{RunID: id, Destination: path}, &struct{}{})
	return path, err
}
func (d *Desktop) SystemSample() (core.SystemSample, error) {
	var result core.SystemSample
	err := d.call("system.sample", nil, &result)
	return result, err
}
func (d *Desktop) CreateProject(name, root string) (core.Project, error) {
	var result core.Project
	err := d.call("projects.create", core.RegisterParams{Name: name, Root: root}, &result)
	return result, err
}
func (d *Desktop) GetTeam(id string) (core.TeamSpec, error) {
	var result core.TeamSpec
	err := d.call("teams.get", id, &result)
	return result, err
}
func (d *Desktop) Teams() ([]core.TeamSummary, error) {
	var result []core.TeamSummary
	err := d.call("teams.list", nil, &result)
	return result, err
}
func (d *Desktop) SaveTeam(p core.TeamSpec) (core.TeamSpec, error) {
	var result core.TeamSpec
	err := d.call("teams.save", p, &result)
	return result, err
}
func (d *Desktop) RemoveTeam(id string) error { return d.call("teams.remove", id, &struct{}{}) }
func (d *Desktop) StartTeam(p core.TeamRunParams) (core.TeamRun, error) {
	var result core.TeamRun
	err := d.call("team.start", p, &result)
	return result, err
}
func (d *Desktop) TeamStatus() (core.TeamRun, error) {
	var result core.TeamRun
	err := d.call("team.status", nil, &result)
	return result, err
}
func (d *Desktop) ResumeInfo(id string) (core.ResumeInfo, error) {
	var result core.ResumeInfo
	err := d.call("team.resumeInfo", id, &result)
	return result, err
}
func (d *Desktop) ResumeTeam(p core.ResumeRequest) (core.TeamRun, error) {
	var result core.TeamRun
	err := d.call("team.resume", p, &result)
	return result, err
}
func (d *Desktop) CancelTeam() error { return d.call("team.cancel", nil, &struct{}{}) }

func (d *Desktop) CredentialStatus(id string) (core.CredentialStatus, error) {
	var v core.CredentialStatus
	e := d.call("providers.credentialStatus", id, &v)
	return v, e
}
func (d *Desktop) ConfigureCredential(id, key string, remember bool) error {
	return d.call("providers.configureCredential", core.CredentialSettings{ID: id, Key: key, Remember: remember}, &struct{}{})
}
func (d *Desktop) FolderProject(name, root string, create bool) (core.Project, error) {
	var v core.Project
	e := d.call("projects.folder", map[string]any{"name": name, "root": root, "create": create}, &v)
	return v, e
}
func (d *Desktop) SourceCatalog(id string) (core.SourceCatalog, error) {
	var result core.SourceCatalog
	err := d.call("projects.catalog", id, &result)
	return result, err
}
func (d *Desktop) ProviderStatuses(ids []string) ([]core.ProviderStatus, error) {
	var result []core.ProviderStatus
	err := d.call("providers.statuses", ids, &result)
	return result, err
}

func (d *Desktop) DebugEntries() ([]core.DebugEntry, error) {
	var v []core.DebugEntry
	e := d.call("debug.list", nil, &v)
	return v, e
}
func (d *Desktop) ExportDebug() (string, error) {
	if d.window == nil {
		return "", errors.New("desktop window unavailable")
	}
	v, e := d.DebugEntries()
	if e != nil {
		return "", e
	}
	revision := "unavailable"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				revision = setting.Value
			}
		}
	}
	report := struct {
		Format         string            `json:"format"`
		ExportedAt     string            `json:"exportedAt"`
		Platform       string            `json:"platform"`
		GoVersion      string            `json:"goVersion"`
		Revision       string            `json:"revision"`
		RegistrySchema int               `json:"registrySchema"`
		Entries        []core.DebugEntry `json:"entries"`
	}{"nyra.debug.v2", time.Now().UTC().Format(time.RFC3339), runtime.GOOS + "/" + runtime.GOARCH, runtime.Version(), revision, core.SchemaVersion, v}
	data, e := json.MarshalIndent(report, "", "  ")
	if e != nil {
		return "", e
	}
	path, e := wailsruntime.SaveFileDialog(d.window, wailsruntime.SaveDialogOptions{Title: "Export metadata-only debug report", DefaultFilename: "Nyra-debug.json", Filters: []wailsruntime.FileFilter{{DisplayName: "JSON report", Pattern: "*.json"}}})
	if e != nil || path == "" {
		return "", e
	}
	replace := false
	if _, e := os.Lstat(path); e == nil {
		answer, err := wailsruntime.MessageDialog(d.window, wailsruntime.MessageDialogOptions{Type: wailsruntime.QuestionDialog, Title: "Replace debug report?", Message: "Replace the selected existing debug report with the current one?", Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No"})
		if err != nil || answer != "Yes" {
			return "", err
		}
		replace = true
	} else if !os.IsNotExist(e) {
		return "", e
	}
	if e := core.WriteDebugReport(path, data, replace); e != nil {
		return "", e
	}
	return path, nil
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
		OnStartup:   func(ctx context.Context) { desktop.window = ctx },
		Bind:        []interface{}{desktop},
	}
	if runtime.GOOS == "windows" {
		var window context.Context
		ready := make(chan struct{})
		app.OnStartup = func(ctx context.Context) { window = ctx; desktop.window = ctx; close(ready) }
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
