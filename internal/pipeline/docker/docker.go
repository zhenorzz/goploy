package docker

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/registry"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/archive"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/google/uuid"
	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/pkg"
)

type Script struct {
	Steps []Step `yaml:"steps"`
}

type Step struct {
	Name         string   `yaml:"name"`
	Commands     []string `yaml:"commands"`
	Image        string   `yaml:"image"`
	Env          []string `yaml:"env"`
	Volumes      []string `yaml:"volumes"`
	ImageOptions struct {
		Registry   string `yaml:"registry"`
		Username   string `yaml:"username"`
		Password   string `yaml:"password"`
		Dockerfile string `yaml:"dockerfile"`
		PullAlways bool   `yaml:"pullAlways"`
	} `yaml:"imageOptions"`
	ScriptName    string
	ContainerName string
}

type Config struct {
	ProjectID   int64
	ProjectPath string
	Server      model.Server
	Client      client.APIClient
}

func GetDockerProjectPath(projectID int64) string {
	return fmt.Sprintf("/data/www/repository/project_%d", projectID)
}

func GetDockerProjectScriptPath(projectID int64, scriptName string) string {
	return path.Join(GetDockerProjectPath(projectID), scriptName)
}

// BuildStepScript joins YAML step commands into a POSIX sh script that exits
// immediately on the first non-zero status and normalizes CRLF line endings.
// If cleanupPath is non-empty, a trap removes it on exit without masking the
// command exit code.
func BuildStepScript(commands []string, cleanupPath string) string {
	var b strings.Builder
	b.WriteString("set -e\n")
	if cleanupPath != "" {
		quoted := "'" + strings.ReplaceAll(cleanupPath, "'", `'\''`) + "'"
		b.WriteString(fmt.Sprintf("_goploy_cleanup=%s\ntrap 'rm -f \"$_goploy_cleanup\"' EXIT\n", quoted))
	}
	for _, cmd := range commands {
		normalized := strings.ReplaceAll(cmd, "\r\n", "\n")
		normalized = strings.ReplaceAll(normalized, "\r", "\n")
		b.WriteString(normalized)
		b.WriteByte('\n')
	}
	return b.String()
}

// ResolveHostProjectPath maps a container-side project path to the host path
// expected by the Docker daemon in Docker-out-of-Docker (DooD) deployments when
// DOCKER_HOST_REPOSITORY_PATH is set.
func ResolveHostProjectPath(projectPath, containerRepoRoot, hostRepoRoot string) string {
	hostRepoRoot = strings.TrimSpace(hostRepoRoot)
	if hostRepoRoot == "" {
		return projectPath
	}
	cleanProject := filepath.Clean(projectPath)
	cleanContainer := filepath.Clean(containerRepoRoot)
	rel, err := filepath.Rel(cleanContainer, cleanProject)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return projectPath
	}
	relSlash := filepath.ToSlash(rel)
	hostRoot := strings.TrimRight(hostRepoRoot, "/")
	if relSlash == "." {
		return hostRoot
	}
	return hostRoot + "/" + relSlash
}

var validVolumeName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// ParseVolumeMount parses a Docker named volume spec ("name:target" or
// "name:target:ro|rw") into a mount.Mount. Host bind mounts are rejected to
// prevent build containers from escaping to the host filesystem.
func ParseVolumeMount(spec string) (mount.Mount, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return mount.Mount{}, fmt.Errorf("empty volume spec")
	}
	parts := strings.Split(spec, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return mount.Mount{}, fmt.Errorf("invalid volume spec %q: expected name:target[:ro|rw]", spec)
	}
	source := strings.TrimSpace(parts[0])
	target := strings.TrimSpace(parts[1])
	readOnly := false
	if len(parts) == 3 {
		switch strings.TrimSpace(parts[2]) {
		case "ro":
			readOnly = true
		case "rw", "":
			readOnly = false
		default:
			return mount.Mount{}, fmt.Errorf("invalid volume mode %q in %q: expected ro or rw", parts[2], spec)
		}
	}
	if source == "" || target == "" {
		return mount.Mount{}, fmt.Errorf("invalid volume spec %q: source and target are required", spec)
	}
	if !validVolumeName.MatchString(source) {
		return mount.Mount{}, fmt.Errorf("invalid volume source %q: only named Docker volumes are allowed", source)
	}
	if !strings.HasPrefix(target, "/") {
		return mount.Mount{}, fmt.Errorf("invalid volume target %q: must be an absolute path", target)
	}

	return mount.Mount{
		Type:     mount.TypeVolume,
		Source:   source,
		Target:   target,
		ReadOnly: readOnly,
	}, nil
}

func (c *Config) Setup() (err error) {
	if c.Server.IP != "" {
		if certPath := strings.TrimSpace(os.Getenv("DOCKER_CERT_PATH")); certPath != "" {
			c.Client, err = client.NewClientWithOpts(
				client.WithHost(fmt.Sprintf("tcp://%s:2376", c.Server.IP)),
				client.WithTLSClientConfig(
					filepath.Join(certPath, "ca.pem"),
					filepath.Join(certPath, "cert.pem"),
					filepath.Join(certPath, "key.pem"),
				),
				client.WithAPIVersionNegotiation(),
			)
		} else {
			c.Client, err = client.NewClientWithOpts(client.WithHost(fmt.Sprintf("tcp://%s:2375", c.Server.IP)), client.WithAPIVersionNegotiation())
		}
	} else {
		c.Client, err = client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	}
	if err != nil {
		return fmt.Errorf("connect docker err: %s", err)
	}

	return nil
}

func (c *Config) Close() error {
	if c.Client == nil {
		return nil
	}
	return c.Client.Close()
}

func (c *Config) pullImage(ctx context.Context, imageName string, pullOptions types.ImagePullOptions) error {
	reader, err := c.Client.ImagePull(ctx, imageName, pullOptions)
	if err != nil {
		return fmt.Errorf("pull docker image err: %w", err)
	}
	defer reader.Close()

	dec := json.NewDecoder(reader)
	for {
		var msg struct {
			Error       string `json:"error"`
			ErrorDetail struct {
				Message string `json:"message"`
			} `json:"errorDetail"`
		}
		if err := dec.Decode(&msg); err != nil {
			if err == io.EOF {
				break
			}
			// Drain remaining stream in case of non-JSON chunk
			_, _ = io.Copy(io.Discard, reader)
			break
		}
		if msg.Error != "" {
			return fmt.Errorf("pull docker image err: %s", msg.Error)
		}
		if msg.ErrorDetail.Message != "" {
			return fmt.Errorf("pull docker image err: %s", msg.ErrorDetail.Message)
		}
	}
	return nil
}

func (c *Config) Run(step Step) (outStr string, runErr error) {
	defer func() {
		if step.ContainerName != "" {
			c.Destroy(step)
		}
	}()

	ctx := context.Background()
	pullOptions := types.ImagePullOptions{}

	if step.ImageOptions.Registry != "" {
		step.Image = fmt.Sprintf("%s%s", step.ImageOptions.Registry, step.Image)
	}

	// build image by dockerfile
	if step.ImageOptions.Dockerfile != "" {
		localProjectPath, err := filepath.Abs(config.GetProjectPath(c.ProjectID))
		if err != nil {
			runErr = fmt.Errorf("get local repository abs path err: %s", err)
			return
		}

		if err := pkg.ValidateRelativePath(step.ImageOptions.Dockerfile); err != nil {
			runErr = fmt.Errorf("invalid dockerfile path: %s", err)
			return
		}
		dockerfilePath := filepath.Clean(filepath.FromSlash(strings.ReplaceAll(step.ImageOptions.Dockerfile, `\`, "/")))
		if !pkg.IsPathWithinBase(localProjectPath, filepath.Join(localProjectPath, dockerfilePath)) {
			runErr = fmt.Errorf("dockerfile path escapes project directory")
			return
		}
		tar, err := archive.TarWithOptions(localProjectPath, &archive.TarOptions{})
		if err != nil {
			runErr = fmt.Errorf("archive docker build context err: %s", err)
			return
		}

		buildResponse, err := c.Client.ImageBuild(ctx, tar, types.ImageBuildOptions{
			Tags:        []string{step.Image},
			Dockerfile:  filepath.ToSlash(dockerfilePath),
			Remove:      true,
			ForceRemove: true,
		})

		if err != nil {
			runErr = fmt.Errorf("build image err: %s", err)
			return
		}
		defer buildResponse.Body.Close()

		buildOutput := strings.Builder{}
		dec := json.NewDecoder(buildResponse.Body)
		for {
			var output map[string]interface{}
			if err := dec.Decode(&output); err != nil {
				break
			}
			if output["stream"] != nil {
				tmpStream, _ := output["stream"].(string)
				buildOutput.WriteString(tmpStream)
			}
			if output["error"] != nil {
				tmpError, _ := output["error"].(string)
				buildOutput.WriteString("error: " + tmpError)
			}
		}

		// build image fail, output the build details
		if !strings.Contains(buildOutput.String(), "Successfully built") {
			runErr = fmt.Errorf("build image err, details:\n%s", buildOutput.String())
			return
		}
	} else {
		if step.ImageOptions.Username != "" && step.ImageOptions.Password != "" {
			authConfig := registry.AuthConfig{
				Username: step.ImageOptions.Username,
				Password: step.ImageOptions.Password,
			}
			authConfigBytes, _ := json.Marshal(authConfig)
			authConfigEncoded := base64.URLEncoding.EncodeToString(authConfigBytes)
			pullOptions.RegistryAuth = authConfigEncoded
		}

		needPull := step.ImageOptions.PullAlways
		if !needPull {
			if _, _, err := c.Client.ImageInspectWithRaw(ctx, step.Image); err != nil {
				needPull = true
			}
		}
		if needPull {
			if err := c.pullImage(ctx, step.Image, pullOptions); err != nil {
				runErr = err
				return
			}
		}
	}

	dockerProjectPath := GetDockerProjectPath(c.ProjectID)
	projectSourcePath := c.ProjectPath
	if c.Server.IP == "" {
		if repoAbs, err := filepath.Abs(config.GetRepositoryPath()); err == nil {
			projectSourcePath = ResolveHostProjectPath(
				c.ProjectPath,
				repoAbs,
				os.Getenv("DOCKER_HOST_REPOSITORY_PATH"),
			)
		}
	}

	mounts := []mount.Mount{
		{
			Type:   mount.TypeBind,
			Source: projectSourcePath,
			Target: dockerProjectPath,
		},
	}
	for _, spec := range step.Volumes {
		m, err := ParseVolumeMount(spec)
		if err != nil {
			runErr = err
			return
		}
		mounts = append(mounts, m)
	}

	hostConfig := &container.HostConfig{
		Mounts: mounts,
	}

	step.ContainerName = uuid.New().String()
	containerCfg := &container.Config{
		Image:        step.Image,
		Cmd:          []string{GetDockerProjectScriptPath(c.ProjectID, step.ScriptName)},
		Entrypoint:   []string{"/bin/sh"},
		WorkingDir:   dockerProjectPath,
		Env:          step.Env,
		AttachStdin:  false,
		AttachStdout: true,
		AttachStderr: true,
	}

	_, err := c.Client.ContainerCreate(ctx, containerCfg, hostConfig, nil, nil, step.ContainerName)
	if client.IsErrNotFound(err) && step.ImageOptions.Dockerfile == "" {
		if pullErr := c.pullImage(ctx, step.Image, pullOptions); pullErr != nil {
			runErr = pullErr
			return
		}
		_, err = c.Client.ContainerCreate(ctx, containerCfg, hostConfig, nil, nil, step.ContainerName)
	}
	if err != nil {
		step.ContainerName = ""
		runErr = fmt.Errorf("create docker container err: %w", err)
		return
	}

	if err = c.Client.ContainerStart(ctx, step.ContainerName, container.StartOptions{}); err != nil {
		runErr = fmt.Errorf("start docker container err: %w", err)
		return
	}

	var exitCode int64
	statusCh, errCh := c.Client.ContainerWait(ctx, step.ContainerName, container.WaitConditionNotRunning)
	select {
	case err = <-errCh:
		if err != nil {
			runErr = fmt.Errorf("wait docker container err: %w", err)
			return
		}
	case status := <-statusCh:
		if status.Error != nil {
			runErr = fmt.Errorf("docker container wait err: %s", status.Error.Message)
		}
		exitCode = status.StatusCode
	}

	out, err := c.Client.ContainerLogs(ctx, step.ContainerName, container.LogsOptions{ShowStdout: true, ShowStderr: true})
	if err != nil {
		if runErr == nil {
			runErr = fmt.Errorf("logs docker container err: %w", err)
		}
		return
	}
	defer out.Close()

	var dockerOutbuf, dockerErrbuf bytes.Buffer
	_, _ = stdcopy.StdCopy(&dockerOutbuf, &dockerErrbuf, out)

	outStr = combineContainerOutput(dockerOutbuf.String(), dockerErrbuf.String())

	if runErr != nil {
		return outStr, runErr
	}
	if exitCode != 0 {
		return outStr, fmt.Errorf("docker script exited with code %d", exitCode)
	}

	return outStr, nil
}

func combineContainerOutput(stdout, stderr string) string {
	switch {
	case stdout != "" && stderr != "":
		if strings.HasSuffix(stdout, "\n") {
			return stdout + stderr
		}
		return stdout + "\n" + stderr
	case stderr != "":
		return stderr
	default:
		return stdout
	}
}

func (c *Config) Destroy(step Step) {
	if c.Client == nil || step.ContainerName == "" {
		return
	}
	ctx := context.Background()
	_ = c.Client.ContainerKill(ctx, step.ContainerName, "9")
	_ = c.Client.ContainerRemove(ctx, step.ContainerName, container.RemoveOptions{
		RemoveVolumes: true,
		RemoveLinks:   false,
		Force:         true,
	})
}
