package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
)

var containerPattern = regexp.MustCompile(`^([a-z][a-z0-9_]*)/([a-zA-Z0-9][a-zA-Z0-9_.-]*)$`)

// Only the operator can choose sockets and origins. Monitor writers supply a
// host alias and one path segment for Docker or Podman's inspect endpoint.
func containerTarget(target string) (endpoint, socket string, err error) {
	parts := containerPattern.FindStringSubmatch(target)
	if parts == nil {
		return "", "", errors.New("use host/name or host/id, for example local/web")
	}
	key := "UPPIES_CONTAINER_HOST_" + strings.ToUpper(parts[1])
	host := os.Getenv(key)
	if host == "" {
		return "", "", fmt.Errorf("configure the container host with %s", key)
	}
	invalid := fmt.Errorf("invalid container host in %s", key)
	u, err := url.Parse(host)
	if err != nil || u.User != nil || strings.ContainsAny(host, "?#") {
		return "", "", invalid
	}
	var origin string
	switch u.Scheme {
	case "unix":
		if u.Host != "" || !strings.HasPrefix(u.Path, "/") || u.Path == "/" {
			return "", "", invalid
		}
		socket = u.Path
		origin = "http://localhost"
	case "tcp", "http", "https":
		if u.Hostname() == "" || strings.HasSuffix(u.Host, ":") || (u.Path != "" && u.Path != "/") {
			return "", "", invalid
		}
		if u.Scheme == "tcp" || u.Port() != "" {
			if _, _, err := numericHostPort(u.Host); err != nil {
				return "", "", invalid
			}
		}
		if u.Scheme == "tcp" {
			u.Scheme = "http"
		}
		origin = u.Scheme + "://" + u.Host
	default:
		return "", "", invalid
	}
	return origin + "/v1.44/containers/" + parts[2] + "/json", socket, nil
}

func checkContainer(ctx context.Context, target string) error {
	endpoint, socket, err := containerTarget(target)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return errors.New("invalid container endpoint")
	}
	// RoundTrip sends just the inspect request, without redirects or environment proxies.
	transport := &http.Transport{DisableKeepAlives: true}
	if socket != "" {
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		}
	}
	resp, err := transport.RoundTrip(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("cannot reach the container engine")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return errors.New("container not found")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("container inspection returned HTTP %d", resp.StatusCode)
	}

	// Never copy engine output into alerts. It may contain secrets or health logs.
	var inspect struct {
		State struct {
			Status                            string
			Running, Paused, Restarting, Dead bool
			Health                            *struct{ Status string }
		}
	}
	const limit = 4 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil || len(body) > limit || json.Unmarshal(body, &inspect) != nil || inspect.State.Status == "" {
		return errors.New("invalid container inspection response")
	}
	state := inspect.State
	switch {
	case state.Paused || state.Status == "paused":
		return errors.New("container is paused")
	case state.Restarting || state.Status == "restarting":
		return errors.New("container is restarting")
	case !state.Running || state.Dead || state.Status != "running":
		return errors.New("container is not running")
	case state.Health == nil:
		return nil
	}
	switch state.Health.Status {
	case "healthy", "none":
		return nil
	case "starting":
		return errors.New("container health check is starting")
	case "unhealthy":
		return errors.New("container is unhealthy")
	default:
		return errors.New("unknown container health")
	}
}
