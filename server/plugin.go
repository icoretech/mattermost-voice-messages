package main

import (
	"errors"
	"sync"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/plugin"
)

// Plugin implements the interface expected by the Mattermost server to communicate between the server and plugin processes.
type Plugin struct {
	plugin.MattermostPlugin

	router *mux.Router

	configurationLock sync.RWMutex
	configuration     *configuration
}

func (p *Plugin) OnActivate() error {
	// The SDK logs an initial OnConfigurationChange error but still calls OnActivate.
	p.configurationLock.RLock()
	ready := p.configuration != nil
	p.configurationLock.RUnlock()
	if !ready {
		return errors.New("voice message configuration has not been loaded successfully")
	}
	p.router = p.initRouter()
	return nil
}
