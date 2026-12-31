package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/strangelove-ventures/heighliner/builder"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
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
	entry := "- name: example\n  github-organization: owner\n  github-repo: repo\n  dockerfile: cosmos\n  binaries: [/go/bin/node:renamed]\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "example.yaml"), []byte(entry), 0600))
	got, err := resolve(dir, "example")
	require.NoError(t, err)
	require.Equal(t, "/bin/renamed", got.Binary)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "duplicate.yaml"), []byte(entry), 0600))
	_, err = resolve(dir, "example")
	require.ErrorContains(t, err, "exactly one")
}

func TestRejectUnpackagedRenames(t *testing.T) {
	for _, spec := range []string{"/go/bin/node:/usr/bin/renamed", "node:subdir/renamed", "node:../renamed", "node:..", "node:", "node:one:two", "node, helper:/bin/helper"} {
		t.Run(spec, func(t *testing.T) {
			dir := t.TempDir()
			entry := "- name: example\n  github-organization: owner\n  github-repo: repo\n  dockerfile: cosmos\n  binaries: [" + spec + "]\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "example.yaml"), []byte(entry), 0600))
			_, err := resolve(dir, "example")
			require.ErrorContains(t, err, "plain filename")
		})
	}
}

func TestGaiaInstallMatchesArchive(t *testing.T) {
	data, err := os.ReadFile("../../chains/gaia.yaml")
	require.NoError(t, err)
	var entries []builder.ChainNodeConfig
	require.NoError(t, yaml.Unmarshal(data, &entries))
	require.Len(t, entries, 1)
	c := entries[0]
	require.Equal(t, "make install", c.BuildTarget)
	require.Contains(t, c.PreBuild, "g++")
	require.NotEmpty(t, c.Binaries)
	require.Contains(t, c.BuildEnv, "GOPATH=/go")
	require.Equal(t, "/go/bin/gaiad", c.Binaries[0])
	require.Equal(t, builder.DockerfileTypeCosmos, c.Dockerfile)
	require.Contains(t, c.BuildEnv, "BUILD_TAGS=muslc")
}
