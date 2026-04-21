//go:build !integration

package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveStatusWorkflowsDir_FromParentDirectory(t *testing.T) {
	repoRoot := t.TempDir()
	workflowsDir := filepath.Join(repoRoot, ".github", "workflows")
	require.NoError(t, os.MkdirAll(workflowsDir, 0o755), "Should create workflows directory")

	nestedDir := filepath.Join(repoRoot, "nested", "deeper")
	require.NoError(t, os.MkdirAll(nestedDir, 0o755), "Should create nested directory")

	originalDir, err := os.Getwd()
	require.NoError(t, err, "Should get current working directory")
	defer func() { _ = os.Chdir(originalDir) }()

	require.NoError(t, os.Chdir(nestedDir), "Should change to nested directory")
	t.Setenv("GITHUB_WORKSPACE", "")

	resolvedDir := resolveStatusWorkflowsDir()
	assert.Equal(
		t,
		filepath.Join(repoRoot, ".github", "workflows"),
		resolvedDir,
		"Should resolve workflows directory from parent repository path",
	)
}

func TestResolveStatusWorkflowsDir_FromGitHubWorkspace(t *testing.T) {
	workspace := t.TempDir()
	workflowsDir := filepath.Join(workspace, ".github", "workflows")
	require.NoError(t, os.MkdirAll(workflowsDir, 0o755), "Should create workflows directory in workspace")

	workingDir := t.TempDir()
	originalDir, err := os.Getwd()
	require.NoError(t, err, "Should get current working directory")
	defer func() { _ = os.Chdir(originalDir) }()

	require.NoError(t, os.Chdir(workingDir), "Should change to directory without workflows")
	t.Setenv("GITHUB_WORKSPACE", workspace)

	resolvedDir := resolveStatusWorkflowsDir()
	assert.Equal(
		t,
		filepath.Join(workspace, ".github", "workflows"),
		resolvedDir,
		"Should resolve workflows directory from GITHUB_WORKSPACE",
	)
}
