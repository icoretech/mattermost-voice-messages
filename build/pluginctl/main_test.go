package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

func TestClientRefusesConflictingTargets(t *testing.T) {
	t.Setenv("MM_LOCALSOCKETPATH", filepath.Join(t.TempDir(), "local.sock"))
	t.Setenv("MM_SERVICESETTINGS_SITEURL", "https://example.com")
	t.Setenv("MM_ADMIN_TOKEN", "test-token")
	_, err := getClient(t.Context())
	require.ErrorContains(t, err, "set only one deployment target")
}

func TestUnixClientReleasesProbeConnection(t *testing.T) {
	// macOS has a short sockaddr_un limit. Put the socket outside the long test name directory.
	dir, err := os.MkdirTemp("", "sock")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "mm")
	listener, err := net.Listen("unix", path)
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()

	_, err = getUnixClient(t.Context(), path)
	require.NoError(t, err)
	conn, err := listener.Accept()
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(2*time.Second)))
	var b [1]byte
	_, err = conn.Read(b[:])
	require.ErrorIs(t, err, io.EOF)
}

func TestPluginctlRevokesOnlyItsOwnLogin(t *testing.T) {
	for _, pat := range []bool{false, true} {
		name := "password"
		if pat {
			name = "personal access token"
		}
		t.Run(name, func(t *testing.T) {
			var paths []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				paths = append(paths, r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/api/v4/users/login" {
					w.Header().Set("Token", "temporary-login")
				}
				if r.URL.Path == "/api/v4/plugins/example.test/enable" {
					w.WriteHeader(http.StatusBadRequest)
				}
				_, _ = io.WriteString(w, "{}")
			}))
			defer srv.Close()
			t.Setenv("MM_SERVICESETTINGS_SITEURL", srv.URL)
			t.Setenv("MM_LOCALSOCKETPATH", "")
			t.Setenv("MM_ADMIN_USERNAME", "admin@example.com")
			t.Setenv("MM_ADMIN_PASSWORD", "sample-password")
			token := ""
			if pat {
				token = "sample-token"
			}
			t.Setenv("MM_ADMIN_TOKEN", token)
			args := os.Args
			t.Cleanup(func() { os.Args = args })
			os.Args = []string{"pluginctl", "enable", "example.test"}
			require.Error(t, pluginctl())
			if pat {
				require.Equal(t, []string{"/api/v4/plugins/example.test/enable"}, paths)
			} else {
				require.Equal(t, []string{"/api/v4/users/login", "/api/v4/plugins/example.test/enable", "/api/v4/users/logout"}, paths)
			}
		})
	}
}

func TestDeployReportsFailedActivationDespiteSuccessfulEnable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v4/plugins":
			_, _ = io.WriteString(w, `{"id":"example.test","version":"1.0.0"}`)
		case "/api/v4/plugins/example.test/enable":
			_, _ = io.WriteString(w, "{}")
		case "/api/v4/plugins/statuses":
			_, _ = io.WriteString(w, `[{"plugin_id":"example.test","cluster_id":"one","version":"1.0.0","state":2},{"plugin_id":"example.test","cluster_id":"two","version":"1.0.0","state":3,"error":"executable missing"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "plugin.tar.gz")
	require.NoError(t, os.WriteFile(path, []byte("bundle fixture"), 0600))
	err := deploy(t.Context(), model.NewAPIv4Client(srv.URL), "example.test", path)
	require.ErrorContains(t, err, "executable missing")
}
