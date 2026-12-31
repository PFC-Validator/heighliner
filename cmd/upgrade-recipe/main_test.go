package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCatalog(t *testing.T) {
	for _, tc := range []struct{ selector, name, repo, binary string }{
		{"gaia", "gaia", "cosmos/gaia", "/bin/gaiad"},
		{"osmosis", "osmosis", "osmosis-labs/osmosis", "/bin/osmosisd"},
		{"orai", "oraichain", "oraichain/wasmd", "/bin/oraid"},
		{"oraichain", "oraichain", "oraichain/wasmd", "/bin/oraid"},
		{"provenance", "provenance", "provenance-io/provenance", "/bin/provenanced"},
		{"terra", "terra", "phoenix-directive/core", "/bin/terrad"},
		{"terra-classic", "terra-classic", "classic-terra/core", "/bin/terrad"},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			got, err := resolve("../../chains", tc.selector)
			require.NoError(t, err)
			require.Equal(t, tc.name, got.Name)
			require.Equal(t, tc.repo, got.Repository)
			require.Equal(t, tc.binary, got.Binary)
		})
	}
	for _, selector := range []string{"../gaia", "missing-chain", "secretnetwork", "gaia;echo"} {
		_, err := resolve("../../chains", selector)
		require.Error(t, err, selector)
	}
}

func TestAmbiguousAndRenamedBinary(t *testing.T) {
	dir := t.TempDir()
	entry := "- name: example\n  github-organization: owner\n  github-repo: repo\n  dockerfile: cosmos\n  binaries: [/go/bin/node:/usr/bin/renamed]\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "example.yaml"), []byte(entry), 0600))
	got, err := resolve(dir, "example")
	require.NoError(t, err)
	require.Equal(t, "/usr/bin/renamed", got.Binary)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "duplicate.yaml"), []byte(entry), 0600))
	_, err = resolve(dir, "example")
	require.ErrorContains(t, err, "exactly one")
}
