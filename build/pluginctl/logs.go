package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
)

const (
	logsPerPage     = 100 // logsPerPage is the number of log entries to fetch per API call
	timeStampFormat = "2006-01-02 15:04:05.000 Z07:00"
)

// logs fetches the latest 500 log entries from Mattermost,
// and prints only the ones related to the plugin to stdout.
func logs(ctx context.Context, client *model.Client4, pluginID string) error {
	err := checkJSONLogsSetting(ctx, client)
	if err != nil {
		return err
	}

	logs, err := fetchLogs(ctx, client, 0, 500, pluginID, time.Unix(0, 0))
	if err != nil {
		return fmt.Errorf("failed to fetch log entries: %w", err)
	}

	err = printLogEntries(logs)
	if err != nil {
		return fmt.Errorf("failed to print logs entries: %w", err)
	}

	return nil
}

// watchLogs fetches log entries from Mattermost and print them to stdout.
// It will return without an error when ctx is canceled.
func watchLogs(ctx context.Context, client *model.Client4, pluginID string) error {
	err := checkJSONLogsSetting(ctx, client)
	if err != nil {
		return err
	}

	since := time.Now()
	// The API returns the newest page first, ordered oldest to newest inside
	// each page. Fetch until the previous poll's raw boundary before filtering.
	cursor := make(map[string]string)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			lines, err := pollLogPages(ctx, client, cursor, since)
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
			entries, err := filterLogEntries(lines, pluginID, since)
			if err != nil {
				return err
			}
			if err := printLogEntries(entries); err != nil {
				return err
			}
		}
	}
}

// Server cluster output from GET /logs includes a framing banner and a raw
// hostname. Keep genuine malformed log lines visible as errors.
func splitLogNodes(lines []string) map[string][]string {
	const divider = "-----------------------------------------------------------------------------------------------------------"
	groups := make(map[string][]string)
	node := ""
	for i := 0; i < len(lines); i++ {
		if i+4 < len(lines) && lines[i] == divider && lines[i+1] == divider &&
			lines[i+3] == divider && lines[i+4] == divider {
			node = lines[i+2]
			i += 4
			continue
		}
		if line := strings.TrimSpace(lines[i]); line != "" {
			groups[node] = append(groups[node], line)
		}
	}
	return groups
}

func pollLogPages(ctx context.Context, client *model.Client4, cursor map[string]string, since time.Time) ([]string, error) {
	var result []string
	newest := make(map[string]string)
	done := make(map[string]bool)
	for page := 0; ; page++ {
		raw, _, err := client.GetLogs(ctx, page, logsPerPage)
		if err != nil {
			return nil, fmt.Errorf("fetching log page %d: %w", page, err)
		}
		more := false
		var pageLines []string
		for node, lines := range splitLogNodes(raw) {
			if done[node] || len(lines) == 0 {
				continue
			}
			if page == 0 {
				newest[node] = lines[len(lines)-1]
			}
			// Search from the newest end so an unchanged last entry repeated
			// verbatim earlier in the file isn't emitted again on every poll.
			start := len(lines)
			for start > 0 && lines[start-1] != cursor[node] {
				start--
			}
			pageLines = append(pageLines, lines[start:]...)
			done[node] = start > 0 || len(lines) < logsPerPage
			if !done[node] {
				// Stop the initial or post-rotation scan at the watch start time.
				var oldest struct {
					Timestamp string `json:"timestamp"`
				}
				if json.Unmarshal([]byte(lines[0]), &oldest) == nil {
					at, err := time.Parse(timeStampFormat, oldest.Timestamp)
					done[node] = err == nil && at.Before(since)
				}
			}
			more = more || !done[node]
		}
		result = append(pageLines, result...)
		if !more {
			break
		}
	}
	maps.Copy(cursor, newest)
	return result, nil
}

// fetchLogs fetches log entries from Mattermost
// and filters them based on pluginID and timestamp.
func fetchLogs(ctx context.Context, client *model.Client4, page, perPage int, pluginID string, since time.Time) ([]string, error) {
	logs, _, err := client.GetLogs(ctx, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("failed to get logs from Mattermost: %w", err)
	}

	var entries []string
	for _, group := range splitLogNodes(logs) {
		entries = append(entries, group...)
	}
	logs, err = filterLogEntries(entries, pluginID, since)
	if err != nil {
		return nil, fmt.Errorf("failed to filter log entries: %w", err)
	}

	return logs, nil
}

// filterLogEntries filters a given slice of log entries by pluginID.
// It also filters out any entries which timestamps are older then since.
func filterLogEntries(logs []string, pluginID string, since time.Time) ([]string, error) {
	type logEntry struct {
		PluginID  string `json:"plugin_id"`
		Timestamp string `json:"timestamp"`
	}

	var ret []string

	for _, e := range logs {
		var le logEntry
		err := json.Unmarshal([]byte(e), &le)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal log entry into JSON: %w", err)
		}
		if le.PluginID != pluginID {
			continue
		}

		let, err := time.Parse(timeStampFormat, le.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("unknown timestamp format: %w", err)
		}
		if let.Before(since) {
			continue
		}

		// Log entries returned by the API have a newline a prefix.
		// Remove that to make printing consistent.
		e = strings.TrimPrefix(e, "\n")

		ret = append(ret, e)
	}

	return ret, nil
}

// printLogEntries prints a slice of log entries to stdout.
func printLogEntries(entries []string) error {
	for _, e := range entries {
		_, err := io.WriteString(os.Stdout, e+"\n")
		if err != nil {
			return fmt.Errorf("failed to write log entry to stdout: %w", err)
		}
	}

	return nil
}

func checkJSONLogsSetting(ctx context.Context, client *model.Client4) error {
	cfg, _, err := client.GetConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch config: %w", err)
	}
	if cfg.LogSettings.FileJson == nil || !*cfg.LogSettings.FileJson {
		return errors.New("JSON output for file logs are disabled. Please enable LogSettings.FileJson via the configuration in Mattermost.") //nolint:staticcheck,revive
	}

	return nil
}
