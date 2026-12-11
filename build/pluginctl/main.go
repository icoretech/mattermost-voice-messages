// main handles deployment of the plugin to a development server using the Client4 API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
)

const commandTimeout = 120 * time.Second

const helpText = `
Usage:
    pluginctl deploy <plugin id> <bundle path>
    pluginctl disable <plugin id>
    pluginctl enable <plugin id>
    pluginctl reset <plugin id>
`

func main() {
	err := pluginctl()
	if err != nil {
		fmt.Printf("Failed: %s\n", err.Error())
		fmt.Print(helpText)
		os.Exit(1)
	}
}

func pluginctl() (err error) {
	if len(os.Args) < 3 {
		return errors.New("invalid number of arguments")
	}

	commandCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(commandCtx, commandTimeout)
	defer cancel()

	client, err := getClient(ctx)
	if err != nil {
		return err
	}

	// Password login creates a new session on the target server. Revoke
	// only that session, including after a failed or interrupted command.
	if client.AuthToken != "" && os.Getenv("MM_ADMIN_TOKEN") == "" {
		defer func() {
			logoutCtx, cancel := context.WithTimeout(context.Background(), commandTimeout)
			defer cancel()
			if _, logoutErr := client.Logout(logoutCtx); logoutErr != nil {
				err = errors.Join(err, fmt.Errorf("failed to log out: %w", logoutErr))
			}
		}()
	}

	switch os.Args[1] {
	case "deploy":
		if len(os.Args) < 4 {
			return errors.New("invalid number of arguments")
		}
		return deploy(ctx, client, os.Args[2], os.Args[3])
	case "disable":
		return disablePlugin(ctx, client, os.Args[2])
	case "enable":
		return enablePlugin(ctx, client, os.Args[2], "")
	case "reset":
		return resetPlugin(ctx, client, os.Args[2])
	case "logs":
		return logs(ctx, client, os.Args[2])
	case "logs-watch":
		return watchLogs(commandCtx, client, os.Args[2])
	default:
		return errors.New("invalid second argument")
	}
}

func getClient(ctx context.Context) (*model.Client4, error) {
	socketPath := os.Getenv("MM_LOCALSOCKETPATH")
	siteURL := os.Getenv("MM_SERVICESETTINGS_SITEURL")
	if socketPath != "" && siteURL != "" {
		return nil, errors.New("set only one deployment target: MM_LOCALSOCKETPATH or MM_SERVICESETTINGS_SITEURL")
	}
	if siteURL == "" {
		if socketPath == "" {
			socketPath = model.LocalModeSocketPath
		}
		client, err := getUnixClient(ctx, socketPath)
		if err != nil {
			return nil, fmt.Errorf("cannot connect to local socket %s (set MM_SERVICESETTINGS_SITEURL for HTTP): %w", socketPath, err)
		}
		log.Printf("Connecting using local mode over %s", socketPath)
		return client, nil
	}

	adminToken := os.Getenv("MM_ADMIN_TOKEN")
	adminUsername := os.Getenv("MM_ADMIN_USERNAME")
	adminPassword := os.Getenv("MM_ADMIN_PASSWORD")

	client := model.NewAPIv4Client(siteURL)

	if adminToken != "" {
		log.Printf("Authenticating using token against %s.", siteURL)
		client.SetToken(adminToken)
		return client, nil
	}

	if adminUsername != "" && adminPassword != "" {
		log.Printf("Authenticating as %s against %s.", adminUsername, siteURL)
		_, _, err := client.Login(ctx, adminUsername, adminPassword)
		if err != nil {
			return nil, fmt.Errorf("failed to login as %s: %w", adminUsername, err)
		}

		return client, nil
	}

	return nil, errors.New("one of MM_ADMIN_TOKEN or MM_ADMIN_USERNAME/MM_ADMIN_PASSWORD must be defined")
}

func getUnixClient(ctx context.Context, socketPath string) (*model.Client4, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", socketPath)
	if err != nil {
		return nil, err
	}
	if err := conn.Close(); err != nil {
		return nil, err
	}
	return model.NewAPIv4SocketClient(socketPath), nil
}

// deploy attempts to upload and enable a plugin via the Client4 API.
// It will fail if plugin uploads are disabled.
func deploy(ctx context.Context, client *model.Client4, pluginID, bundlePath string) error {
	pluginBundle, err := os.Open(bundlePath) //nolint:gosec
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", bundlePath, err)
	}
	defer func() { _ = pluginBundle.Close() }()

	log.Print("Uploading plugin via API.")
	uploaded, _, err := client.UploadPluginForced(ctx, pluginBundle)
	if err != nil {
		return fmt.Errorf("failed to upload plugin bundle: %s", err.Error())
	}

	if uploaded == nil || uploaded.Id != pluginID {
		return fmt.Errorf("uploaded bundle does not match expected plugin %q; skipping enable", pluginID)
	}

	return enablePlugin(ctx, client, pluginID, uploaded.Version)
}

// disablePlugin attempts to disable the plugin via the Client4 API.
func disablePlugin(ctx context.Context, client *model.Client4, pluginID string) error {
	log.Print("Disabling plugin.")
	_, err := client.DisablePlugin(ctx, pluginID)
	if err != nil {
		return fmt.Errorf("failed to disable plugin: %w", err)
	}

	return nil
}

// enablePlugin attempts to enable the plugin via the Client4 API.
func enablePlugin(ctx context.Context, client *model.Client4, pluginID, version string) error {
	log.Print("Enabling plugin.")
	_, err := client.EnablePlugin(ctx, pluginID)
	if err != nil {
		return fmt.Errorf("failed to enable plugin: %w", err)
	}

	// Enable updates configuration. Activation on each server is asynchronous.
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		statuses, _, err := client.GetPluginStatuses(ctx)
		if err != nil {
			return fmt.Errorf("failed to read plugin activation status: %w", err)
		}
		running := false
		for _, status := range statuses {
			if status == nil || status.PluginId != pluginID {
				continue
			}
			if version != "" && status.Version != version {
				running = false
				break
			}
			if status.State == model.PluginStateFailedToStart || status.State == model.PluginStateFailedToStayRunning {
				return fmt.Errorf("plugin %s failed on server %q (state %d): %s", pluginID, status.ClusterId, status.State, status.Error)
			}
			running = status.State == model.PluginStateRunning
			if !running {
				break
			}
		}
		if running {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for plugin %s activation: %w", pluginID, ctx.Err())
		case <-ticker.C:
		}
	}
}

// resetPlugin attempts to reset the plugin via the Client4 API.
func resetPlugin(ctx context.Context, client *model.Client4, pluginID string) error {
	err := disablePlugin(ctx, client, pluginID)
	if err != nil {
		return err
	}

	err = enablePlugin(ctx, client, pluginID, "")
	if err != nil {
		return err
	}

	return nil
}
