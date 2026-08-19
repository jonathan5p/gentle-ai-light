#!/usr/bin/env node

import { mkdir, readFile, readdir, rm, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const check = process.argv.includes("--check");

const phaseAgents = {
  "sdd-apply": ["Implement approved SDD tasks with focused evidence.", "sdd-apply", ["read", "grep", "glob", "lsp", "edit", "write", "bash", "mem_search", "mem_get_observation", "mem_save", "mem_update"]],
  "sdd-archive": ["Archive a verified SDD change and preserve its lineage.", "sdd-archive", ["read", "grep", "glob", "edit", "write", "bash", "mem_search", "mem_get_observation", "mem_save", "mem_update"]],
  "sdd-design": ["Design an SDD change from an approved proposal.", "sdd-design", ["read", "grep", "glob", "web_search", "write", "mem_search", "mem_get_observation", "mem_save"]],
  "sdd-explore": ["Explore an SDD problem without implementation.", "sdd-explore", ["read", "grep", "glob", "web_search", "write", "mem_save"]],
  "sdd-init": ["Initialize project SDD context and testing capabilities.", "sdd-init", ["read", "grep", "glob", "write", "mem_search", "mem_save"]],
  "sdd-onboard": ["Guide one small SDD cycle without implementation.", "sdd-onboard", ["read", "grep", "glob", "write", "mem_search", "mem_get_observation", "mem_save"]],
  "sdd-proposal": ["Write an SDD proposal from exploration and user intent.", "sdd-propose", ["read", "grep", "glob", "write", "mem_search", "mem_get_observation", "mem_save"]],
  "sdd-spec": ["Write testable SDD requirements and scenarios.", "sdd-spec", ["read", "grep", "glob", "write", "mem_search", "mem_get_observation", "mem_save"]],
  "sdd-status": ["Resolve read-only SDD artifact and dependency status.", "gentle-sdd", ["read", "grep", "glob", "mem_search", "mem_get_observation"]],
  "sdd-sync": ["Merge verified SDD deltas into canonical specifications.", "gentle-sdd", ["read", "grep", "glob", "edit", "write", "mem_search", "mem_get_observation", "mem_save", "mem_update"]],
  "sdd-tasks": ["Break approved SDD design into ordered work units.", "sdd-tasks", ["read", "grep", "glob", "write", "mem_search", "mem_get_observation", "mem_save"]],
  "sdd-verify": ["Verify implementation against SDD requirements and tasks.", "sdd-verify", ["read", "grep", "glob", "lsp", "bash", "write", "mem_search", "mem_get_observation", "mem_save"]],
};

const jdAgents = {
  "jd-judge-a": ["Blind read-only Judgment Day judge A.", ["read", "grep", "glob", "lsp", "bash"]],
  "jd-judge-b": ["Blind read-only Judgment Day judge B.", ["read", "grep", "glob", "lsp", "bash"]],
  "jd-fix-agent": ["Apply only severe findings confirmed by both Judgment Day judges.", ["read", "grep", "glob", "lsp", "edit", "write", "bash"]],
};

const commandRoutes = {
  "judgment-day": ["Run explicit blind dual review for the target.", "Read skill://judgment-day and execute it for $ARGUMENTS. Preserve the complete target and ask before any correction."],
  "sdd-apply": ["Apply ready SDD tasks.", "Read skill://gentle-sdd and route exactly sdd-apply for $ARGUMENTS."],
  "sdd-archive": ["Archive a verified SDD change.", "Read skill://gentle-sdd and route exactly sdd-archive for $ARGUMENTS."],
  "sdd-continue": ["Run the next dependency-ready SDD phase.", "Read skill://gentle-sdd, resolve status, and route exactly the next ready phase for $ARGUMENTS."],
  "sdd-explore": ["Explore an SDD change without implementation.", "Read skill://gentle-sdd and route exactly sdd-explore for $ARGUMENTS."],
  "sdd-ff": ["Fast-forward SDD planning through tasks.", "Read skill://gentle-sdd and fast-forward proposal, spec, design, and tasks for $ARGUMENTS. Do not implement."],
  "sdd-init": ["Initialize SDD project context.", "Read skill://gentle-sdd and route exactly sdd-init for $ARGUMENTS."],
  "sdd-new": ["Start exploration and proposal for a new SDD change.", "Read skill://gentle-sdd and start a new change for $ARGUMENTS. Stop if the change name is missing or ambiguous."],
  "sdd-onboard": ["Walk through a small SDD cycle.", "Read skill://gentle-sdd and route exactly sdd-onboard for $ARGUMENTS."],
  "sdd-status": ["Show read-only SDD status.", "Read skill://gentle-sdd and route exactly sdd-status for $ARGUMENTS. Do not create or modify artifacts."],
  "sdd-sync": ["Sync verified deltas into canonical specs.", "Read skill://gentle-sdd and route exactly sdd-sync for $ARGUMENTS."],
  "sdd-verify": ["Verify an implemented SDD change.", "Read skill://gentle-sdd and route exactly sdd-verify for $ARGUMENTS."],
};

function frontmatter(name, description, skill, tools) {
  const toolLines = tools.map((tool) => `  - ${tool}`).join("\n");
  return `---\nname: ${name}\ndescription: ${description}\nblocking: true\nspawns: []\ntools:\n${toolLines}\n---\n\nRead skill://${skill} before work and execute that contract for the assigned change and phase.\n\nDo the phase work yourself. Do not delegate or broaden scope. Persist required artifacts before reporting them. Return one strict result object with status, executive_summary, artifacts, next_recommended, risks, and skill_resolution.\n`;
}

function judgmentAgent(name, description, tools) {
  const toolLines = tools.map((tool) => `  - ${tool}`).join("\n");
  const judge = name.startsWith("jd-judge");
  return `---\nname: ${name}\ndescription: ${description}\nblocking: true\nspawns: []\ntools:\n${toolLines}\n---\n\nRead skill://judgment-day/references/prompts-and-formats.md. ${judge ? "Inspect the complete immutable target blindly and independently. Return findings only; do not fix, coordinate, or delegate." : "Modify only severe finding IDs confirmed by both judges and explicitly authorized by the user. Run focused proof, then return the fix delta; do not delegate."}\n`;
}

const judgmentSkill = `---
name: judgment-day
description: "Trigger: judgment day, dual review, adversarial review, juzgar. Run explicit blind dual review with at most two scoped fix rounds."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract

Load only when the user explicitly requests Judgment Day for a concrete target. Judgment Day is independent from SDD and issues no receipt or delivery authority.

## Hard Rules

- Freeze one complete immutable target and give identical scope and criteria to both judges.
- Launch exactly jd-judge-a and jd-judge-b blindly and in parallel through OMP task.
- Wait for both complete results. Use zero refuters.
- Merge findings by concrete location and impact. Fix only severe findings confirmed by both judges.
- Ask before the first correction. Launch only jd-fix-agent after consent.
- Re-run both judges only against the frozen findings and fix delta. Permit at most two fix/re-judge rounds.
- WARNING and SUGGESTION findings remain informational. Contradictions or surviving severe findings escalate.

## Decision Gates

| Condition | Action |
|---|---|
| Target is unclear | Ask one scope question and stop. |
| Both judges confirm severe impact | Ask before correction. |
| Only one judge reports it | Record as suspect; do not fix. |
| Judges contradict | Escalate for human decision. |
| Severe issue remains after round two | Stop with ESCALATED. |
| No confirmed severe issue remains | Return APPROVED. |

## Execution Steps

1. Resolve matching project skills and pass the same paths to both judges and the fixer.
2. Freeze target identity and launch the two judge tasks in one parallel batch.
3. Merge and persist a findings ledger in the chosen SDD artifact store or inline when no store is active.
4. Ask before correction, run the scoped fixer, and capture its immutable delta.
5. Re-run both judges over the ledger and delta. Repeat once at most.
6. Return target identity, counts, rounds, artifact references, and exactly JUDGMENT: APPROVED or JUDGMENT: ESCALATED.

## References

- references/prompts-and-formats.md
`.replaceAll("\u0011", "`");

const judgmentReference = `# Judgment Day prompts and formats

## Judge task

Inspect the supplied immutable target completely and independently. Do not modify files, coordinate with the other judge, or assume another actor checked omitted areas. Return findings with id, location, severity, impact, evidence, and reproduction. Mark WARNING and SUGGESTION as informational.

## Fix task

Receive only severe IDs confirmed by both judges, the frozen target identity, and allowed edit roots. Apply the smallest correction, run focused proof, and return changed paths plus an immutable fix delta. Do not address unconfirmed or informational findings.

## Parent merge

A finding is confirmed only when both independent judges identify the same concrete defect and impact. Preserve single-judge findings as suspects and contradictions for human resolution. The terminal line is exactly JUDGMENT: APPROVED or JUDGMENT: ESCALATED.
`.replaceAll("\u0011", "`");

const expected = new Map();
for (const [name, [description, skill, tools]] of Object.entries(phaseAgents)) {
  expected.set(path.join("agents", `${name}.md`), frontmatter(name, description, skill, tools));
}
for (const [name, [description, tools]] of Object.entries(jdAgents)) {
  expected.set(path.join("agents", `${name}.md`), judgmentAgent(name, description, tools));
}
for (const [name, [description, body]] of Object.entries(commandRoutes)) {
  expected.set(path.join("commands", `${name}.md`), `---\ndescription: ${description}\n---\n\n${body}\n`);
}
expected.set(path.join("skills", "judgment-day", "SKILL.md"), judgmentSkill);
expected.set(path.join("skills", "judgment-day", "references", "prompts-and-formats.md"), judgmentReference);

let drift = false;
for (const [relative, content] of expected) {
  const target = path.join(root, relative);
  if (check) {
    try {
      if ((await readFile(target, "utf8")) !== content) {
        console.error(`drift: ${relative}`);
        drift = true;
      }
    } catch {
      console.error(`missing: ${relative}`);
      drift = true;
    }
  } else {
    await mkdir(path.dirname(target), { recursive: true });
    await writeFile(target, content);
  }
}

for (const dir of [path.join(root, "skills", "rdd-advisory-transport"), path.join(root, "skills", "rdd-defect-workflow")]) {
  if (check) {
    try {
      await readdir(dir);
      console.error(`forbidden: ${path.relative(root, dir)}`);
      drift = true;
    } catch {}
  } else {
    await rm(dir, { recursive: true, force: true });
  }
}

if (check && drift) process.exitCode = 1;
if (!check) console.log(`exported ${expected.size} OMP package assets`);
