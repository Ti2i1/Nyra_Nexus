package core

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Optional local Docker execution. No host mounts or host shell are used.
// A trusted pre-installed image is selected by the operator. Every command
// receives a fresh copy of the current text workspace; changes in the container
// are disposable. The installed container engine remains part of the trust base.
type workspaceExecutor interface {
	run(context.Context, map[string]string, string) (string, bool, error)
}
type dockerWorkspace struct {
	path, host, image string
	network           bool
}

var dockerImageRef = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/@-]{0,199}$`)
var dockerImageID = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

func localDockerHost() string {
	if runtime.GOOS == "windows" {
		return "npipe:////./pipe/docker_engine"
	}
	return "unix:///var/run/docker.sock"
}
func (d dockerWorkspace) command(ctx context.Context, args ...string) *exec.Cmd {
	// Explicit local engine; do not inherit DOCKER_HOST/CONTEXT or API keys.
	cmd := exec.CommandContext(ctx, d.path, append([]string{"--host", d.host}, args...)...)
	var env []string
	for _, v := range codexEnv() {
		k, _, _ := strings.Cut(v, "=")
		if strings.EqualFold(k, "CODEX_HOME") {
			continue
		}
		env = append(env, v)
	}
	cmd.Env = env
	cmd.WaitDelay = 2 * time.Second
	return cmd
}
func (d dockerWorkspace) inspect(ctx context.Context, args ...string) (string, error) {
	cmd := d.command(ctx, args...)
	out := &limitedText{max: 4096}
	cmd.Stdout = out
	cmd.Stderr = &limitedText{max: 4096}
	if e := cmd.Run(); e != nil {
		return "", e
	}
	return strings.TrimSpace(out.b.String()), nil
}
func prepareDockerWorkspace(image string, network bool) (*dockerWorkspace, error) {
	if !dockerImageRef.MatchString(image) {
		return nil, errors.New("enter a locally installed, trusted Docker image name or ID")
	}
	name := "docker"
	if runtime.GOOS == "windows" {
		name = "docker.exe"
	}
	path, e := exec.LookPath(name)
	if e != nil || !filepath.IsAbs(path) {
		return nil, errors.New("Docker executable not found; turn off optional container execution or install a compatible local Docker engine")
	}
	d := &dockerWorkspace{path: path, host: localDockerHost(), network: network}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	osType, e := d.inspect(ctx, "info", "--format", "{{.OSType}}")
	if e != nil || osType != "linux" {
		return nil, errors.New("local Docker Linux-container engine unavailable; no host fallback")
	}
	id, e := d.inspect(ctx, "image", "inspect", "--format", "{{.Id}}", image)
	if e != nil || !dockerImageID.MatchString(id) {
		return nil, errors.New("trusted Docker image is not installed locally; install it yourself or disable container tools")
	}
	d.image = id
	return d, nil
}
func (d dockerWorkspace) runArgs(name, command string) []string {
	network := "none"
	if d.network {
		network = "bridge"
	}
	return []string{"run", "--rm", "--name", name, "--pull=never", "--network", network, "--read-only", "--tmpfs", "/workspace:rw,exec,nosuid,nodev,size=256m,mode=1777", "--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=256m,mode=1777", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=128", "--memory=2g", "--cpus=2", "--user", "10000:10000", "--no-healthcheck", "--env", "HOME=/tmp", "--env", "GOCACHE=/tmp/go-cache", "--env", "GOPATH=/tmp/go", "--env", "GOTOOLCHAIN=local", "--workdir", "/workspace", "--interactive", "--entrypoint", "/bin/sh", d.image, "-c", `tar -xf - -C /workspace && cd /workspace && exec /bin/sh -c "$1"`, "nyra", command}
}
func workspaceArchive(files map[string]string) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, name := range (&projectTools{files: files}).names() {
		if !safeProposalPath(name) || !approvedSourceName(name) {
			return nil, errors.New("invalid workspace path for container copy")
		}
		content := files[name]
		if e := tw.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(content)), Typeflag: tar.TypeReg}); e != nil {
			return nil, e
		}
		if _, e := tw.Write([]byte(content)); e != nil {
			return nil, e
		}
	}
	if e := tw.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}
func (d dockerWorkspace) run(parent context.Context, files map[string]string, command string) (string, bool, error) {
	if !boundedText(strings.TrimSpace(command), 2000) || strings.ContainsRune(command, 0) {
		return "", false, errors.New("run_command requires a nonempty command of at most 2000 bytes")
	}
	data, e := workspaceArchive(files)
	if e != nil {
		return "", false, e
	}
	if !dockerImageID.MatchString(d.image) {
		return "", false, errors.New("container image was not verified locally")
	}
	ctx, cancel := context.WithTimeout(parent, 180*time.Second)
	defer cancel()
	name := "nyra-workspace-" + newID()
	// Never evaluate model text in the host shell. Docker receives the command
	// as one argument to /bin/sh INSIDE the disposable container.
	cmd := d.command(ctx, d.runArgs(name, command)...)
	cmd.Stdin = bytes.NewReader(data)
	stdout, stderr := &limitedText{max: 5000}, &limitedText{max: 2000}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	start := time.Now()
	err := cmd.Run()
	if err != nil {
		// If the Docker client was interrupted, remove only our own named container.
		cleanup, cancelCleanup := context.WithTimeout(context.Background(), 8*time.Second)
		_, _ = d.inspect(cleanup, "rm", "-f", name)
		cancelCleanup()
	}
	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	trace(parent, "workspace.command", fmt.Sprintf("exit=%d elapsed_ms=%d network=%t", code, time.Since(start).Milliseconds(), d.network))
	if ctx.Err() != nil {
		return "", false, errors.New("container command cancelled or timed out; cleanup requested")
	}
	// A process exit code is a real observation, not proof of test coverage.
	result := fmt.Sprintf("Docker run exit code: %d. Codes 125–127 may indicate container startup or command failure. Changes inside the disposable copy are NOT imported.\nSTDOUT (bounded):\n%s\nSTDERR (bounded):\n%s", code, plainOutput(stdout.b.String()), plainOutput(stderr.b.String()))
	if err != nil && cmd.ProcessState == nil {
		return "", false, errors.New("could not start container command; no host fallback")
	}
	return result, err == nil, nil
}
