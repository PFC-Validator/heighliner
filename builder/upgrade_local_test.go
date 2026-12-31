package builder

import (
	"testing"

	"github.com/strangelove-ventures/heighliner/dockerfile"
	"github.com/stretchr/testify/require"
)

func TestUpgradeNativeLocalSource(t *testing.T) {
	for _, typ := range []DockerfileType{DockerfileTypeCargo, DockerfileTypeAvalanche} {
		got := string(rawDockerfile(typ, false, true))
		require.Contains(t, got, "COPY . ${GITHUB_REPO}/")
		require.NotContains(t, got, "RUN git clone")
		require.Contains(t, got, "ARG PRE_BUILD")
		require.Contains(t, got, "ARG BUILD_ENV")
		require.Contains(t, got, "ARG BUILD_TARGET")
	}
	require.Equal(t, dockerfile.CosmosLocal, rawDockerfile(DockerfileTypeCosmos, false, true))
	require.Contains(t, string(dockerfile.CosmosLocal), "ARG VERSION\n")
}
