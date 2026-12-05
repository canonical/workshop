# Work Items

Read this guidance before running the delivery planning skill.

A work item represents a goal and holds the durable context and artefacts
accumulated while pursuing it. It is independent of any particular skill,
agent, or conversation. Several skills and repeated sessions can
contribute to the same work item.

## Storage

Each work item has one authoritative storage location. Use dedicated
work-item tooling when available and appropriate; otherwise, represent
the work item as a directory.

Do not move or duplicate an existing work item merely because another
storage mechanism becomes available.

## Selecting or Creating a Work Item

- Reuse the current work item or one explicitly identified by the user,
  including a supplied directory. Inspect existing information before
  writing; do not reinitialise an existing work item.
- When filesystem storage is needed and no work item has been selected or
  supplied, the agent may create `work-item-<goal-slug>` in the current
  working directory, within its existing filesystem permissions.
- The goal slug must be a short, lowercase, hyphen-separated description of
  the goal, not the skill, agent, or session. For example:
  `work-item-team-invitations`.
- Before creating it, check for a clearly matching work item in the current
  working directory. Reuse a clear match; ask the user when ambiguous.
- Do not overwrite an existing directory or automatically create a suffixed
  duplicate to avoid a collision.
- Retain the selected location across skills and sessions, even if the
  current working directory changes.

## Filesystem Structure

### Goal

When creating a work-item directory, create `goal.md` at its root. Read
this file first when determining whether an existing work item is relevant.

Keep `goal.md` small: only a broad-strokes description of the goal,
normally one to three sentences. Do not include research, requirements,
plans, progress, decisions, or history. Those belong in records or their
linked artefacts.

Agents contributing to the work item may refine the description as
understanding improves, but must keep it brief and preserve the identity
of the goal. Updating the description does not rename the directory.

### Index

Create `workflow.log` beside `goal.md` if it does not exist. Despite its
name, this is a Markdown index of the work item's records and documents,
not a chronological event log. Preserve existing entries.

Each skill that works on a work item keeps one record there, named
`<skill-name>.md` after the `name` in the skill's frontmatter and stored
at the work-item root. This skill's record is `delivery-planning.md`.
Repeated sessions reuse the same file.

Each index entry identifies a skill by its name and links to its record
relative to the work-item directory. For example:

```markdown
# Workflows

- [delivery-planning](delivery-planning.md)
```

The linked file is the skill's record for this work item, not the skill
itself. Before creating a record, check the index for an entry with the
same name. Reuse that record across sessions; do not register a new entry
for each one.

If no entry exists, create a record and add its link to the index. The
skill defines the record's contents, including its progress, and may link
to further artefacts. If an existing entry's record is missing, report it
rather than silently replacing lost context.

### Released Documents

A skill may place a finished document at the work-item root under a
fixed name it states, such as `delivery-plan.md`. A released document is
a copy of a working file. It is replaced when a later version is
released, and the working files keep every version.

List released documents in `workflow.log` under a `Documents` heading,
each with a relative link and the name of the skill that released it.
For example:

```markdown
# Documents

- [delivery-plan.md](delivery-plan.md) - delivery-planning
```

Read this list to find a work item's finished documents. The releasing
skill's record identifies the version each came from. Do not edit a
released document; change it through the skill that released it.

## Steps

A step is a named activity within a skill with a specific purpose and an
expected outcome. It may involve collaboration, delegated assignments,
and multiple context windows.

Steps are not inherently ordered. The coordinating agent selects and
revisits them as the work requires, using available context and outputs
from other steps. The skill states any required ordering or
prerequisites.

A step may contain multiple assignments. Use the step's stable name as the
`step` component of working filenames. For example, `work-breakdown` is a
step and `work-breakdown-invitation-expiry-001` identifies an assignment
within it.

Step definitions stay in the skill. Record their state and progress in
the skill's record.

When delegating an assignment, tell the subagent which project
instructions, skills, and reference files the assignment uses, and
require it to read them. It does not inherit the coordinating agent's
loaded guidance. The assignment defines its scope.

## Working Files

A skill may create `<skill-name>/` at the work-item root for working
material, using the `name` in its frontmatter. This skill's directory is
`delivery-planning/`. It persists across context windows and repeated
sessions; it is not disposable storage.

Name working files `<step>-<topic>-<attempt>.md`:

- `step` identifies the step, such as `plan-drafting`.
- `topic` is a short, lowercase, hyphen-separated description.
- `attempt` is a sequence starting at `001` for each step and topic.

For example: `plan-drafting-team-invitations-001.md`.

The coordinating agent allocates filenames before delegation, checking
existing files and assignments recorded in the skill's record. Use the
next unused attempt number for a repeated assignment; do not overwrite
earlier findings.

Before delegation, establish whether the subagent can write its assigned
working file. If it can, assign that destination; otherwise, arrange for
it to return the result and for the coordinating agent to persist it to
the assigned file. The coordinating agent verifies that results are
persisted, maintains the record, and links to the working files.

## Recording Progress

The coordinating agent records meaningful progress in the skill's record
as it occurs, rather than reconstructing it at the end.

Organise the record into a separate section for each step, using the
step's stable name as the heading. Reuse that section when revisiting
the step.

Each step owns its section. Record its actions, inputs, outputs, and
progress there. A step may read other steps' sections and consume their
outputs, but must not maintain its state in their sections.

Link to the prepared material the step consumes and the working files it
produces. Record enough information to distinguish material already acted
on from newly available inputs when the step resumes.

A producing step records what it prepared, not whether another step has
processed it. The consuming step records that processing in its own
section.

Within each step's section, record:

- **Step started:** which step is underway.
- **Work identified:** the areas or assignments selected.
- **Work delegated:** the assignment name, subagent identifier if available,
  skill used, and a relative link to the expected findings file.
- **Result received:** whether the assignment completed, was blocked, or
  failed, with a brief outcome. Confirm whether findings were produced;
  an expected destination alone does not establish that results exist.
- **Next action:** what should happen next, including any user input needed.

Keep entries factual and concise: actions, outcomes, and outstanding work.
Do not record internal reasoning, every tool call, or copies of findings.
Link to working files for detail. Preserve enough context for a fresh agent
to distinguish completed work from outstanding assignments.

## Durable Context

Store information needed to continue the work in the work item, rather
than relying on conversation history. A fresh agent must be able to
understand the goal and find the relevant context. Preserve existing
information when resuming work.
