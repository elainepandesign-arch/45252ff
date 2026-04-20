<github-mcp-tools>
The GitHub MCP server is read-only. Use GitHub MCP tools for all GitHub reads: listing and searching issues, pull requests, discussions, labels, milestones; reading workflow runs, jobs, and artifacts; accessing repository contents, code, and metadata. Do not use shell `gh` commands for GitHub API reads (`gh api`, `gh repo view`, `gh pr list`) and do not call `api.github.com` directly — these paths are blocked in Copilot workflows. Use safeoutputs tools for GitHub writes and completion signaling.
</github-mcp-tools>
