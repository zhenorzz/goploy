package docker

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"gopkg.in/yaml.v3"
)

type trackingReadCloser struct {
	data    []byte
	offset  int
	closed  bool
	drained bool
}

func newTrackingReadCloser(s string) *trackingReadCloser {
	return &trackingReadCloser{data: []byte(s)}
}

func (r *trackingReadCloser) Read(p []byte) (int, error) {
	if r.offset >= len(r.data) {
		r.drained = true
		return 0, io.EOF
	}
	n := copy(p, r.data[r.offset:])
	r.offset += n
	if r.offset >= len(r.data) {
		r.drained = true
	}
	return n, nil
}

func (r *trackingReadCloser) Close() error {
	r.closed = true
	return nil
}

type fakeDockerClient struct {
	client.APIClient

	inspectErr    error
	inspectCalls  int
	pullCalls     int
	pullStream    *trackingReadCloser
	pullErr       error
	createCalls   int
	createdCfg    *container.Config
	createdHost   *container.HostConfig
	createdName   string
	waitStatus    container.WaitResponse
	waitErr       error
	stdout        string
	stderr        string
	killedNames   []string
	removedNames  []string
	closed        bool
	pullBeforeRun bool
}

func (f *fakeDockerClient) ImageInspectWithRaw(ctx context.Context, imageID string) (types.ImageInspect, []byte, error) {
	f.inspectCalls++
	if f.inspectErr != nil {
		return types.ImageInspect{}, nil, f.inspectErr
	}
	return types.ImageInspect{ID: "sha256:local"}, nil, nil
}

func (f *fakeDockerClient) ImagePull(ctx context.Context, refStr string, options types.ImagePullOptions) (io.ReadCloser, error) {
	f.pullCalls++
	if f.pullErr != nil {
		return nil, f.pullErr
	}
	if f.pullStream == nil {
		f.pullStream = newTrackingReadCloser(`{"status":"Pull complete"}` + "\n")
	}
	return f.pullStream, nil
}

func (f *fakeDockerClient) ContainerCreate(ctx context.Context, cfg *container.Config, hostCfg *container.HostConfig, networkingCfg *network.NetworkingConfig, platform *ocispec.Platform, containerName string) (container.CreateResponse, error) {
	f.createCalls++
	if f.pullStream != nil && f.pullStream.drained {
		f.pullBeforeRun = true
	}
	f.createdCfg = cfg
	f.createdHost = hostCfg
	f.createdName = containerName
	return container.CreateResponse{ID: containerName}, nil
}

func (f *fakeDockerClient) ContainerStart(ctx context.Context, containerID string, options container.StartOptions) error {
	return nil
}

func (f *fakeDockerClient) ContainerWait(ctx context.Context, containerID string, condition container.WaitCondition) (<-chan container.WaitResponse, <-chan error) {
	statusCh := make(chan container.WaitResponse, 1)
	errCh := make(chan error, 1)
	if f.waitErr != nil {
		errCh <- f.waitErr
	} else {
		statusCh <- f.waitStatus
	}
	return statusCh, errCh
}

func (f *fakeDockerClient) ContainerLogs(ctx context.Context, containerID string, options container.LogsOptions) (io.ReadCloser, error) {
	var buf bytes.Buffer
	if f.stdout != "" {
		w := stdcopy.NewStdWriter(&buf, stdcopy.Stdout)
		_, _ = w.Write([]byte(f.stdout))
	}
	if f.stderr != "" {
		w := stdcopy.NewStdWriter(&buf, stdcopy.Stderr)
		_, _ = w.Write([]byte(f.stderr))
	}
	return io.NopCloser(&buf), nil
}

func (f *fakeDockerClient) ContainerKill(ctx context.Context, containerID, signal string) error {
	f.killedNames = append(f.killedNames, containerID)
	return nil
}

func (f *fakeDockerClient) ContainerRemove(ctx context.Context, containerID string, options container.RemoveOptions) error {
	f.removedNames = append(f.removedNames, containerID)
	return nil
}

func (f *fakeDockerClient) Close() error {
	f.closed = true
	return nil
}

func TestBuildStepScript(t *testing.T) {
	got := BuildStepScript([]string{"npm ci\r\n", "npm run build"}, "")
	want := "set -e\nnpm ci\n\nnpm run build\n"
	if got != want {
		t.Fatalf("BuildStepScript without cleanup:\ngot:  %q\nwant: %q", got, want)
	}

	gotCleanup := BuildStepScript([]string{"echo hi"}, "/data/www/repository/project_1/a'b.sh")
	wantCleanup := "set -e\n_goploy_cleanup='/data/www/repository/project_1/a'\\''b.sh'\ntrap 'rm -f \"$_goploy_cleanup\"' EXIT\necho hi\n"
	if gotCleanup != wantCleanup {
		t.Fatalf("BuildStepScript with cleanup:\ngot:  %q\nwant: %q", gotCleanup, wantCleanup)
	}
}

func TestResolveHostProjectPath(t *testing.T) {
	tests := []struct {
		name          string
		projectPath   string
		containerRoot string
		hostRoot      string
		want          string
	}{
		{
			name:          "empty host root keeps project path",
			projectPath:   "/opt/goploy/repository/project_3",
			containerRoot: "/opt/goploy/repository",
			hostRoot:      "",
			want:          "/opt/goploy/repository/project_3",
		},
		{
			name:          "nested project maps to host root",
			projectPath:   "/opt/goploy/repository/project_3",
			containerRoot: "/opt/goploy/repository",
			hostRoot:      "/data/goploy/repo/",
			want:          "/data/goploy/repo/project_3",
		},
		{
			name:          "exact root maps cleanly",
			projectPath:   "/opt/goploy/repository",
			containerRoot: "/opt/goploy/repository",
			hostRoot:      "/data/goploy/repo",
			want:          "/data/goploy/repo",
		},
		{
			name:          "outside path is unchanged",
			projectPath:   "/tmp/other/project_3",
			containerRoot: "/opt/goploy/repository",
			hostRoot:      "/data/goploy/repo",
			want:          "/tmp/other/project_3",
		},
		{
			name:          "similar prefix outside root is unchanged",
			projectPath:   "/opt/goploy/repository_backup/project_3",
			containerRoot: "/opt/goploy/repository",
			hostRoot:      "/data/goploy/repo",
			want:          "/opt/goploy/repository_backup/project_3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveHostProjectPath(tc.projectPath, tc.containerRoot, tc.hostRoot)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseVolumeMount(t *testing.T) {
	valid := []struct {
		spec string
		want mount.Mount
	}{
		{
			spec: "npm_cache:/root/.npm",
			want: mount.Mount{Type: mount.TypeVolume, Source: "npm_cache", Target: "/root/.npm", ReadOnly: false},
		},
		{
			spec: "go_mod_cache:/go/pkg/mod:ro",
			want: mount.Mount{Type: mount.TypeVolume, Source: "go_mod_cache", Target: "/go/pkg/mod", ReadOnly: true},
		},
		{
			spec: "build.cache:/cache:rw",
			want: mount.Mount{Type: mount.TypeVolume, Source: "build.cache", Target: "/cache", ReadOnly: false},
		},
	}
	for _, tc := range valid {
		got, err := ParseVolumeMount(tc.spec)
		if err != nil {
			t.Fatalf("ParseVolumeMount(%q) unexpected error: %v", tc.spec, err)
		}
		if got != tc.want {
			t.Fatalf("ParseVolumeMount(%q) = %+v, want %+v", tc.spec, got, tc.want)
		}
	}

	invalid := []string{
		"",
		"npm_cache",
		"npm_cache:relative/path",
		":/root/.npm",
		"npm_cache:/root/.npm:invalid",
		"a:b:ro:extra",
		"/data/cache:/cache:rw",
		"/:/host:rw",
		"/var/run/docker.sock:/var/run/docker.sock",
		"../escape:/mnt",
	}
	for _, spec := range invalid {
		if _, err := ParseVolumeMount(spec); err == nil {
			t.Fatalf("ParseVolumeMount(%q) expected error, got nil", spec)
		}
	}
}

func TestRunExitCodeZeroWithStderrSucceeds(t *testing.T) {
	fake := &fakeDockerClient{
		waitStatus: container.WaitResponse{StatusCode: 0},
		stdout:     "built dist/index.html\n",
		stderr:     "npm warn deprecated foo@1.0.0\n",
	}
	cfg := Config{
		ProjectID:   7,
		ProjectPath: "/opt/goploy/repository/project_7",
		Client:      fake,
	}

	step := Step{
		Name:       "build frontend",
		Image:      "node:22-alpine",
		Env:        []string{"NODE_ENV=production", "CI=true"},
		Volumes:    []string{"npm_cache:/root/.npm", "shared_cache:/shared:ro"},
		ScriptName: "step-0.sh",
	}

	out, err := cfg.Run(step)
	if err != nil {
		t.Fatalf("expected nil error on exit 0 with stderr warnings, got: %v", err)
	}
	if !strings.Contains(out, "built dist/index.html") || !strings.Contains(out, "npm warn deprecated") {
		t.Fatalf("expected combined stdout and stderr, got: %q", out)
	}
	if fake.inspectCalls != 1 {
		t.Fatalf("expected 1 ImageInspectWithRaw call, got %d", fake.inspectCalls)
	}
	if fake.pullCalls != 0 {
		t.Fatalf("expected 0 ImagePull calls when local image exists, got %d", fake.pullCalls)
	}
	if len(fake.createdCfg.Env) != 2 || fake.createdCfg.Env[0] != "NODE_ENV=production" {
		t.Fatalf("unexpected container env: %+v", fake.createdCfg.Env)
	}
	if len(fake.createdHost.Mounts) != 3 {
		t.Fatalf("expected 3 mounts (project + 2 volumes), got %d: %+v", len(fake.createdHost.Mounts), fake.createdHost.Mounts)
	}
	if fake.createdHost.Mounts[1].Type != mount.TypeVolume || fake.createdHost.Mounts[1].Source != "npm_cache" {
		t.Fatalf("unexpected named volume mount: %+v", fake.createdHost.Mounts[1])
	}
	if fake.createdHost.Mounts[2].Type != mount.TypeVolume || !fake.createdHost.Mounts[2].ReadOnly {
		t.Fatalf("unexpected read-only named volume mount: %+v", fake.createdHost.Mounts[2])
	}
	if len(fake.killedNames) != 1 || len(fake.removedNames) != 1 {
		t.Fatalf("expected container cleanup kill+remove, killed=%v removed=%v", fake.killedNames, fake.removedNames)
	}
	if err := cfg.Close(); err != nil || !fake.closed {
		t.Fatalf("expected Close() to close underlying client")
	}
}

func TestRunNonZeroExitCodeFails(t *testing.T) {
	fake := &fakeDockerClient{
		waitStatus: container.WaitResponse{StatusCode: 2},
		stdout:     "running tests\n",
		stderr:     "FAIL: syntax error\n",
	}
	cfg := Config{
		ProjectID:   8,
		ProjectPath: "/opt/goploy/repository/project_8",
		Client:      fake,
	}

	out, err := cfg.Run(Step{
		Image:      "golang:1.22-alpine",
		ScriptName: "step-0.sh",
	})
	if err == nil || !strings.Contains(err.Error(), "code 2") {
		t.Fatalf("expected exit code 2 error, got: %v", err)
	}
	if !strings.Contains(out, "running tests") || !strings.Contains(out, "FAIL: syntax error") {
		t.Fatalf("expected combined output even on failure, got: %q", out)
	}
}

func TestRunPullsWhenMissingAndDrainsStream(t *testing.T) {
	stream := newTrackingReadCloser(`{"status":"Pulling from library/node"}` + "\n" + `{"status":"Download complete"}` + "\n")
	fake := &fakeDockerClient{
		inspectErr: errors.New("No such image"),
		pullStream: stream,
		waitStatus: container.WaitResponse{StatusCode: 0},
		stdout:     "ok\n",
	}
	cfg := Config{
		ProjectID:   9,
		ProjectPath: "/opt/goploy/repository/project_9",
		Client:      fake,
	}

	if _, err := cfg.Run(Step{Image: "node:22-alpine", ScriptName: "step-0.sh"}); err != nil {
		t.Fatalf("unexpected Run error: %v", err)
	}
	if fake.pullCalls != 1 {
		t.Fatalf("expected 1 ImagePull call, got %d", fake.pullCalls)
	}
	if !stream.drained || !stream.closed || !fake.pullBeforeRun {
		t.Fatalf("expected pull stream to be fully drained and closed before ContainerCreate: drained=%v closed=%v pullBeforeRun=%v",
			stream.drained, stream.closed, fake.pullBeforeRun)
	}
}

func TestRunPullStreamError(t *testing.T) {
	stream := newTrackingReadCloser(`{"errorDetail":{"message":"manifest for node:nonexistent not found"}}` + "\n")
	fake := &fakeDockerClient{
		inspectErr: errors.New("No such image"),
		pullStream: stream,
	}
	cfg := Config{
		ProjectID:   10,
		ProjectPath: "/opt/goploy/repository/project_10",
		Client:      fake,
	}

	_, err := cfg.Run(Step{Image: "node:nonexistent", ScriptName: "step-0.sh"})
	if err == nil || !strings.Contains(err.Error(), "manifest for node:nonexistent not found") {
		t.Fatalf("expected pull stream error, got: %v", err)
	}
	if fake.createCalls != 0 {
		t.Fatalf("ContainerCreate should not be called after pull error, got %d", fake.createCalls)
	}
}

func TestRunPullAlwaysSkipsInspect(t *testing.T) {
	fake := &fakeDockerClient{
		waitStatus: container.WaitResponse{StatusCode: 0},
	}
	cfg := Config{
		ProjectID:   11,
		ProjectPath: "/opt/goploy/repository/project_11",
		Client:      fake,
	}

	step := Step{
		Image:      "node:22-alpine",
		ScriptName: "step-0.sh",
	}
	step.ImageOptions.PullAlways = true

	if _, err := cfg.Run(step); err != nil {
		t.Fatalf("unexpected Run error: %v", err)
	}
	if fake.inspectCalls != 0 {
		t.Fatalf("expected ImageInspectWithRaw to be skipped when pullAlways is true, got %d", fake.inspectCalls)
	}
	if fake.pullCalls != 1 {
		t.Fatalf("expected 1 ImagePull call, got %d", fake.pullCalls)
	}
}

func TestYAMLUnmarshalStepFields(t *testing.T) {
	raw := `
steps:
  - name: build web
    image: node:22-alpine
    env:
      - NODE_ENV=production
      - NPM_CONFIG_REGISTRY=https://registry.npmmirror.com
    volumes:
      - npm_cache:/root/.npm
    imageOptions:
      pullAlways: true
    commands:
      - npm ci
      - npm run build
`
	var script Script
	if err := yaml.Unmarshal([]byte(raw), &script); err != nil {
		t.Fatalf("yaml.Unmarshal failed: %v", err)
	}
	if len(script.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(script.Steps))
	}
	step := script.Steps[0]
	if step.Image != "node:22-alpine" || !step.ImageOptions.PullAlways {
		t.Fatalf("unexpected step image fields: %+v", step)
	}
	if len(step.Env) != 2 || len(step.Volumes) != 1 || step.Volumes[0] != "npm_cache:/root/.npm" {
		t.Fatalf("unexpected step env/volumes: env=%+v volumes=%+v", step.Env, step.Volumes)
	}
}
