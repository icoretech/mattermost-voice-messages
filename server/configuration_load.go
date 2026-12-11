package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
)

// Mattermost's native settings editor writes lowercase keys. LoadPluginConfiguration
// folds stored keys in map iteration order, so conflicting aliases can yield different
// settings on different nodes. None of the voice settings requires unsanitized config.
func readVoiceConfiguration(host *model.Config) (*configuration, error) {
	if host == nil {
		return nil, fmt.Errorf("server configuration unavailable")
	}
	stored := host.PluginSettings.Plugins[manifest.Id]
	aliases := make(map[string]any, len(stored))
	for _, key := range slices.Sorted(maps.Keys(stored)) {
		aliases[strings.ToLower(key)] = stored[key]
	}

	settings := make(map[string]any, len(manifest.SettingsSchema.Settings))
	for _, setting := range manifest.SettingsSchema.Settings {
		key := strings.ToLower(setting.Key)
		value, ok := stored[key]
		if !ok {
			value, ok = stored[setting.Key]
		}
		if !ok {
			value, ok = aliases[key]
		}
		if !ok {
			value = setting.Default
		}
		settings[key] = value
	}
	data, err := json.Marshal(settings)
	if err != nil {
		return nil, err
	}

	var cfg configuration
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (p *Plugin) OnConfigurationChange() error {
	configuration, err := readVoiceConfiguration(p.API.GetConfig())
	if err != nil {
		return fmt.Errorf("failed to load plugin configuration: %w", err)
	}

	if err := configuration.Validate(); err != nil {
		return fmt.Errorf("invalid plugin configuration: %w", err)
	}

	// browser-whisper v2 removed large-v3. Keep saved v1 settings loadable,
	// but do not rewrite invalid values or persist from the configuration callback.
	if strings.TrimSpace(configuration.ClientTranscriptionModel) == "whisper-large-v3" {
		configuration.ClientTranscriptionModel = "whisper-large-v3-turbo"
		configuration.ClientTranscriptionQuantization = configuration.clientTranscriptionQuantization()
		switch configuration.ClientTranscriptionQuantization {
		case "hybrid", "fp32":
			configuration.ClientTranscriptionQuantization = "q4"
		}
		previous := p.getConfiguration()
		if previous.ClientTranscriptionModel != configuration.ClientTranscriptionModel || previous.ClientTranscriptionQuantization != configuration.ClientTranscriptionQuantization {
			p.API.LogInfo("migrated retired whisper-large-v3 client transcription settings; save the replacement in System Console", "model", configuration.ClientTranscriptionModel, "quantization", configuration.ClientTranscriptionQuantization)
		}
	}

	p.setConfiguration(configuration)
	return nil
}
