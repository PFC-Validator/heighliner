// Command upgrade-recipe resolves a reviewed chains/ entry for the upgrade builder.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/strangelove-ventures/heighliner/builder"
	"gopkg.in/yaml.v2"
)

var namePattern = regexp.MustCompile(`^[a-z0-9]+([_-][a-z0-9]+)*$`)
var repoPart = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)
var sourcePath = regexp.MustCompile(`^/?[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)*$`)
var binaryPath = regexp.MustCompile(`^(/[A-Za-z0-9_.-]+)+$`)

type recipe struct {
	Name       string `json:"name"`
	Repository string `json:"repository"`
	Binary     string `json:"binary"`
	File       string `json:"file"`
}

func resolve(dir, selector string) (recipe, error) {
	if !namePattern.MatchString(selector) {
		return recipe{}, fmt.Errorf("invalid catalog selector")
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return recipe{}, err
	}
	var matches []recipe
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return recipe{}, err
		}
		var entries []builder.ChainNodeConfig
		if err := yaml.Unmarshal(data, &entries); err != nil {
			return recipe{}, fmt.Errorf("invalid catalog file %s: %w", path, err)
		}
		for _, c := range entries {
			alias := strings.TrimSuffix(filepath.Base(path), ".yaml")
			if c.Name != selector && (alias != selector || len(entries) != 1) {
				continue
			}
			if !namePattern.MatchString(c.Name) || !repoPart.MatchString(c.GithubOrganization) || !repoPart.MatchString(c.GithubRepo) ||
				(c.RepoHost != "" && c.RepoHost != "github.com") || c.CloneKey != "" {
				return recipe{}, fmt.Errorf("entry %s requires a public GitHub source repository", selector)
			}
			switch c.Dockerfile {
			case builder.DockerfileTypeCosmos, builder.DockerfileTypeCargo, builder.DockerfileTypeAvalanche:
			default:
				return recipe{}, fmt.Errorf("entry %s has no supported source-build template: %s", selector, c.Dockerfile)
			}
			if len(c.Binaries) == 0 {
				return recipe{}, fmt.Errorf("entry %s has no binary to smoke-test", selector)
			}
			source, target, renamed := strings.Cut(c.Binaries[0], ":")
			if !sourcePath.MatchString(source) {
				return recipe{}, fmt.Errorf("entry %s needs an explicit primary binary path", selector)
			}
			binary := "/bin/" + filepath.Base(source)
			if renamed {
				if strings.HasPrefix(target, "/") {
					binary = target
				} else {
					binary = "/bin/" + target
				}
			}
			if !binaryPath.MatchString(binary) {
				return recipe{}, fmt.Errorf("invalid smoke-test binary for %s", selector)
			}
			matches = append(matches, recipe{Name: c.Name, Repository: c.GithubOrganization + "/" + c.GithubRepo, Binary: binary, File: path})
		}
	}
	if len(matches) != 1 {
		return recipe{}, fmt.Errorf("expected exactly one catalog entry for %q, found %d", selector, len(matches))
	}
	return matches[0], nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: upgrade-recipe CHAIN_DIRECTORY SELECTOR")
		os.Exit(1)
	}
	r, err := resolve(os.Args[1], os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
