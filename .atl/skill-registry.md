# Skill Registry

**Delegator use only.** Any agent that launches sub-agents reads this registry to resolve compact rules, then injects them directly into sub-agent prompts. Sub-agents do NOT read this registry or individual SKILL.md files.

See `_shared/skill-resolver.md` for the full resolution protocol.

## User Skills

| Trigger | Skill | Path |
|---------|-------|------|
| When writing Go tests, using teatest, or adding test coverage. | go-testing | /home/karel/.config/opencode/skills/go-testing/SKILL.md |
| When creating a pull request, opening a PR, or preparing changes for review. | branch-pr | /home/karel/.config/opencode/skills/branch-pr/SKILL.md |
| When creating a GitHub issue, reporting a bug, or requesting a feature. | issue-creation | /home/karel/.config/opencode/skills/issue-creation/SKILL.md |
| When user says "judgment day", "judgment-day", "review adversarial", "dual review", "doble review", "juzgar", "que lo juzguen". | judgment-day | /home/karel/.config/opencode/skills/judgment-day/SKILL.md |

## Compact Rules

Pre-digested rules per skill. Delegators copy matching blocks into sub-agent prompts as `## Project Standards (auto-resolved)`.

### go-testing
- Use table-driven tests for multiple cases: `tests := []struct{ name, input, expected string; wantErr bool }{}`
- Test Bubbletea state changes directly via `m.Update(tea.KeyMsg{...})`, then assert on model fields
- Use `teatest.NewTestModel(t, m)` for full interactive flows; `tm.Send(...)` keys, then `tm.WaitFinished(t, ...)`
- Use golden file testing for view output: compare `m.View()` against `testdata/TestName.golden`; update with `-update` flag
- Mock system/exec by injecting interfaces; use `t.TempDir()` for file operations
- Run: `go test ./...`, `go test -cover ./...`, `go test -run TestName`

### branch-pr
- Follow issue-first enforcement: every PR must reference an issue
- Use conventional commit format for PR titles
- Include rollback plan for risky changes
- Identify affected modules/packages in description

### issue-creation
- Use issue templates when available
- Include reproduction steps for bugs
- Label appropriately (bug, feature, enhancement)
- Reference related issues/PRs

### judgment-day
- Launch two independent blind judge sub-agents simultaneously
- Synthesize findings from both judges
- Apply fixes and re-judge until both pass or escalate after 2 iterations

## Project Conventions

| File | Path | Notes |
|------|------|-------|
| AGENTS.md | /home/karel/Projects/session-manager/AGENTS.md | Index — references files below |

Read the convention files listed above for project-specific patterns and rules. All referenced paths have been extracted — no need to read index files to discover more.
