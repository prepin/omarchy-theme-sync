package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/prepin/omarchy-theme-sync/internal/integrations"
	deltaintegration "github.com/prepin/omarchy-theme-sync/internal/integrations/delta"
	lazygitintegration "github.com/prepin/omarchy-theme-sync/internal/integrations/lazygit"
	zedintegration "github.com/prepin/omarchy-theme-sync/internal/integrations/zed"
)

func TestInterfaceConformance(t *testing.T) {
	var delta integrations.Integration = deltaintegration.New()
	var lazygit integrations.Integration = lazygitintegration.New()
	var zed integrations.Integration = zedintegration.New()

	require.NotNil(t, delta)
	require.NotNil(t, lazygit)
	require.NotNil(t, zed)
}
