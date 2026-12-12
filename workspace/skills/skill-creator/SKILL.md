---
name: skill-creator
description: Create, update, or review Gioclaw skills. Use when writing a new skill, modifying an existing SKILL.md, turning a repeated workflow into a reusable skill, or organizing scripts, references, and assets.
---

# Skill Creator

Build lean, modular skills under `/root/.picoclaw/workspace/skills/<skill-name>/`.

## Anatomy
```text
<skill-name>/
├── SKILL.md        # Required: YAML frontmatter + concise imperative instructions
├── scripts/        # Optional: deterministic scripts (Python/Bash)
├── references/     # Optional: domain docs/schemas loaded on demand (1 level deep)
└── assets/         # Optional: templates/files copied into outputs
```
Do not create `README.md`, `CHANGELOG.md`, or setup guides inside skill folders.

## Rules
- **Naming:** Lowercase letters, digits, and hyphens only (<64 chars); folder name must match `name`.
- **Frontmatter:** Only `name` and `description`. Put all trigger conditions ("Use when...") inside `description`—never in the body.
- **Brevity:** Assume the model is smart. Include only non-obvious procedures, exact commands, and local paths. Keep `SKILL.md` under 500 lines; split large details into `references/`.
- **Style:** Use imperative/infinitive form. Provide concrete examples over abstract explanations.

## Workflow & Verification
1. Clarify concrete usage examples and identify reusable scripts/references/assets.
2. Create `/root/.picoclaw/workspace/skills/<skill-name>/SKILL.md` and only needed subdirectories.
3. Test any added scripts with a real task; remove unused placeholders.
4. Verify: valid YAML frontmatter (`name` + `description` only), matching folder name, and all referenced files exist.