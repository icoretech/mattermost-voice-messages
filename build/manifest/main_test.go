package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

func TestGeneratedManifestsPreserveLiteralText(t *testing.T) {
	source, err := os.ReadFile("testdata/escaped.json")
	require.NoError(t, err)
	var m model.Manifest
	require.NoError(t, json.Unmarshal(source, &m))
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	dir := t.TempDir()
	t.Chdir(dir)
	const clientFile = "webapp/src/plugin/manifest.ts"
	require.NoError(t, os.MkdirAll(filepath.Dir(clientFile), 0700))
	require.NoError(t, os.Mkdir("server", 0700))
	require.NoError(t, applyManifest(&m))
	expected, err := json.Marshal(m)
	require.NoError(t, err)

	t.Run("Go", func(t *testing.T) {
		const main = `package main
import ("encoding/json"; "os")
func main() { if err:=json.NewEncoder(os.Stdout).Encode(manifest); err!=nil { panic(err) } }`
		driver := filepath.Join(dir, "server", "driver.go")
		require.NoError(t, os.WriteFile(driver, []byte(main), 0600))
		cmd := exec.CommandContext(t.Context(), "go", "run", filepath.Join(dir, "server", "manifest.go"), driver)
		cmd.Dir = root // Resolve the same Mattermost SDK as the plugin build.
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		require.JSONEq(t, string(expected), string(out))
	})
	t.Run("webapp", func(t *testing.T) {
		node, err := exec.LookPath("node")
		if err != nil {
			t.Skip("Node is needed to run the generated webapp module")
		}
		// .mts makes the ESM export explicit, independent of the test directory.
		module := filepath.Join(dir, "manifest.mts")
		require.NoError(t, os.Rename(clientFile, module))
		cmd := exec.CommandContext(t.Context(), node, "--no-warnings", "--input-type=module", "-e",
			"import {pathToFileURL} from 'node:url'; const {default:m}=await import(pathToFileURL(process.argv[1])); console.log(JSON.stringify(m))", module)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		require.JSONEq(t, string(expected), string(out))
	})
}
