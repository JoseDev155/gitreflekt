# AGENTS.md

GitReflekt: cross-platform Go tool (CLI/TUI + Wails desktop GUI) to manage multiple Git profiles and mirror repositories between accounts.

Full project information (purpose, stack, layout, business rules, `mirrors.json`, decisions): [.agents/context/project.md](.agents/context/project.md). Read it before changing anything.

## Key rules

- Only work on the `develop` branch. Never commit to or push `main`.
- Code in English. Comments in English and Spanish, few and only where needed.
- Idiomatic, self-documenting Go; handle every error explicitly.
- Minimal external dependencies (Cobra, Bubble Tea, Lip Gloss, Wails).
- Every `.go` file starts with the Apache 2.0 header (`// Copyright 2026 Jose Ramos`), see `project.md`.
- No CI/CD workflows for now.
- Never delete user files or folders; deleting a profile renames its config with a `-deleted` suffix.

## Layout of agent files

- `.agents/context/`: project context for any agent.
- `.agents/commands/`: commands an agent may run.
- `.claude/`: Claude-specific configuration and local skills.
