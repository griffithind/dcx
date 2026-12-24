package helpers

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// SessionUID returns the UID a non-root container user is expected to have,
// given its UID in the image: the host user's on Linux, and the image's
// elsewhere, where dcx makes no UID update (Docker Desktop maps the
// ownership of bind mounts itself).
func SessionUID(imageUID int) string {
	if runtime.GOOS == "linux" {
		return strconv.Itoa(os.Getuid())
	}
	return strconv.Itoa(imageUID)
}

// tempRoot is the parent of the run's DCX_HOME ("" is the default). macOS's
// $TMPDIR is so long that dcx's control sockets would exceed the limit on
// socket paths, and dcx would not share connections.
func tempRoot() string {
	if runtime.GOOS == "darwin" {
		return "/tmp"
	}
	return ""
}

// RequireReachableHostNetwork skips the test when ports of a container with
// host networking cannot be reached from this machine: Docker Desktop's
// containers use its VM's network unless "Enable host networking" is on.
// Linux is never skipped: an unreachable port there is a failure.
func RequireReachableHostNetwork(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "linux" {
		return
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	_, port, err := net.SplitHostPort(addr)
	require.NoError(t, err)

	out, err := exec.Command("docker", "run", "-d", "--rm", "--network=host", "alpine:3.24",
		"nc", "-lk", "-p", port, "-e", "echo", "reachable").Output()
	require.NoError(t, err, "start the host network probe")
	id := strings.TrimSpace(string(out))
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", id).Run() })

	// The probe must answer inside the container first, so a broken probe
	// fails the test instead of skipping it.
	require.Eventually(t, func() bool {
		out, _ := exec.Command("docker", "exec", id, "sh", "-c",
			fmt.Sprintf("nc -w 1 127.0.0.1 %s </dev/null", port)).Output()
		return strings.TrimSpace(string(out)) == "reachable"
	}, 10*time.Second, 100*time.Millisecond, "the host network probe never listened")

	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		conn, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			continue
		}
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		reply, _ := io.ReadAll(conn)
		_ = conn.Close()
		if strings.TrimSpace(string(reply)) == "reachable" {
			return
		}
	}
	t.Skip("containers with host networking are not reachable from this machine (Docker Desktop: turn on \"Enable host networking\")")
}
