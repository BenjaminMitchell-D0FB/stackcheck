package docker

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

var containerID = regexp.MustCompile(`^[a-f0-9]{64}$`)

// Only a local Unix socket is supported. In particular, do not inherit
// remote endpoints, TLS settings or arbitrary headers from the environment.
func dockerHost() (string, error) {
	host := os.Getenv("DOCKER_HOST")
	if host == "" {
		return client.DefaultDockerHost, nil
	}
	u, err := url.Parse(host)
	if err != nil || u.Scheme != "unix" || u.Host != "" || !filepath.IsAbs(u.Path) ||
		u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" || u.User != nil || strings.ContainsAny(u.Path, "\r\n\x00") {
		return "", errors.New("DOCKER_HOST must be a local Unix socket")
	}
	return host, nil
}

// ReadContainers returns the running containers from the local Docker Engine.
func ReadContainers(ctx context.Context) ([]container.InspectResponse, error) {
	host, err := dockerHost()
	if err != nil {
		return nil, err
	}
	cli, err := client.New(client.WithHost(host))
	if err != nil {
		return nil, errors.New("cannot open Docker client")
	}
	defer cli.Close()
	list, err := cli.ContainerList(ctx, client.ContainerListOptions{})
	if err != nil {
		return nil, errors.New("cannot list running containers; check Docker and socket access")
	}
	if list.Items == nil {
		return nil, errors.New("invalid Docker container list")
	}
	result := make([]container.InspectResponse, 0, len(list.Items))
	for _, item := range list.Items {
		if !containerID.MatchString(item.ID) {
			return nil, errors.New("invalid container ID")
		}
		response, err := cli.ContainerInspect(ctx, item.ID, client.ContainerInspectOptions{})
		if err != nil {
			return nil, errors.New("container inspection failed; retry the scan")
		}
		c := response.Container
		if c.ID != item.ID || c.State == nil || !c.State.Running || c.Config == nil || c.HostConfig == nil || c.NetworkSettings == nil {
			return nil, errors.New("incomplete or changed container state; retry the scan")
		}
		result = append(result, c)
	}
	return result, nil
}
