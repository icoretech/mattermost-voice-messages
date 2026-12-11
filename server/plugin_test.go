package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/require"
)

func TestOnActivateInitializesRouter(t *testing.T) {
	p := &Plugin{}
	p.SetAPI(&plugintest.API{})
	p.setConfiguration(&configuration{})

	require.NoError(t, p.OnActivate())
	require.NotNil(t, p.router)
}

func TestOnActivateRejectsUnavailableInitialConfiguration(t *testing.T) {
	p := &Plugin{}
	api := &plugintest.API{}
	p.SetAPI(api)
	api.On("GetConfig").Return((*model.Config)(nil)).Once()

	// Mattermost still calls OnActivate after the first configuration hook fails.
	require.Error(t, p.OnConfigurationChange())
	require.Error(t, p.OnActivate())
	require.Nil(t, p.router)
	api.AssertExpectations(t)
}
