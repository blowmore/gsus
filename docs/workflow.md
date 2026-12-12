# Development workflow

## Single-agent work

- A single agent works in the existing checkout and branch by default.
- Use a separate task branch or worktree when work needs isolation, when tasks
  run concurrently, or when the user requests one.
- Preserve unrelated changes already present in the checkout.

## Concurrent work and integration

- Each concurrent task uses its own branch and Git worktree. Developers on
  separate machines use their own clones; agents on one machine can use linked
  worktrees from one clone.
- Agents may commit freely on their task branches. Do not push from an agent
  worktree.
- An integration agent merges completed branches into local trunk after the
  checks in [validation guidance](validation.md) pass. Human code review is not
  a routine prerequisite.
- Unresolved inbox items do not block integration or human pushes.
- A human controls pushes to the remote.

When a separate worktree is needed, use Git's native support rather than
adding custom orchestration until the workflow demonstrates a need for it.
