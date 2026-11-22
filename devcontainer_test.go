/*
 * This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at https://mozilla.org/MPL/2.0/.
 */

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func readWorkspaceFile(t *testing.T, name string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(".", name))
	require.NoError(t, err)

	return string(content)
}

func TestDevcontainerGolangCILintVersionIsAligned(t *testing.T) {
	t.Parallel()

	makefile := readWorkspaceFile(t, "Makefile")
	dockerfile := readWorkspaceFile(t, ".devcontainer/Dockerfile")
	workflow := readWorkspaceFile(t, ".github/workflows/golangci-lint.yml")

	makefileVersion := regexp.MustCompile(`GOLANGCI_LINT_VERSION=(2\.[0-9]+\.[0-9]+)`).FindStringSubmatch(makefile)
	require.Len(t, makefileVersion, 2)

	dockerfileVersion := regexp.MustCompile(`ARG GOLANGCI_LINT_VERSION=(2\.[0-9]+\.[0-9]+)`).FindStringSubmatch(dockerfile)
	require.Len(t, dockerfileVersion, 2)
	require.Equal(t, makefileVersion[1], dockerfileVersion[1])

	workflowVersion := regexp.MustCompile(`version:\s*v(2\.[0-9]+\.[0-9]+)`).FindStringSubmatch(workflow)
	require.Len(t, workflowVersion, 2)
	require.Equal(t, makefileVersion[1], workflowVersion[1])
}

func TestDevcontainerDockerImageUsesDigest(t *testing.T) {
	t.Parallel()

	dockerfile := readWorkspaceFile(t, ".devcontainer/Dockerfile")

	require.Regexp(t, `FROM golang:[^\s]+@sha256:[0-9a-f]{64}`, dockerfile)
}

func TestDevcontainerProviderOverridesAreConfigured(t *testing.T) {
	t.Parallel()

	postAttach := readWorkspaceFile(t, ".devcontainer/post-attach.sh")

	require.Contains(t, postAttach, `dev_overrides`)
	require.Contains(t, postAttach, `"bpg/proxmox"`)
	require.Contains(t, postAttach, `.terraformrc`)
	require.Contains(t, postAttach, `.tofurc`)
}

func TestDevcontainerStartupCommandsAreConfigured(t *testing.T) {
	t.Parallel()

	config := readWorkspaceFile(t, ".devcontainer/devcontainer.json")

	require.Contains(t, config, `postCreateCommand`)
	require.Contains(t, config, `postAttachCommand`)
	require.Contains(t, config, `go install .`)
	require.Contains(t, config, `./.devcontainer/post-attach.sh`)
}
