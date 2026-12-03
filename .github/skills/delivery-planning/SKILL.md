---
name: delivery-planning
description: "Arranges agreed work, such as an approved specification, into a definition of done and a breakdown of epics, stories, and tasks, and can publish the plan to a planning tool. Use when planning how agreed work will be delivered, before the work is performed."
---

# Delivery Planning

## Work Items

This skill keeps its context, records, and documents in a work item, so
a plan can be resumed in a later session and revised after it is
published. Before starting, read and follow
[Work items](references/work-items.md).

## Goal

Arrange agreed work into a plan that people and agents can deliver and
track. The plan states what done means, breaks the work into small plan
items, and records how those items depend on each other and how the work
will land. The skill agrees the plan with the user, then publishes it
to their planning tool.

The skill does not perform the work, design at the level of code, or
decide behaviour.

## Approach

- Start from an agreed description of what is to be delivered. It is
  either supplied by the user, as a document or a description of the
  work, or found among the documents already released to the work
  item, such as an approved specification. Do not plan from a guess at
  what the work is.
- Use the work item that holds the input, so the plan sits beside the
  work that led to it and later agents find both together.
- Plan only as far as needed to understand the effort, doubt, and
  complexity of the work. Record what is unknown as work to be done; do
  not solve it here.
- Agree the plan with the user before changing anything in a planning
  tool. Publication is the last activity, not a way to draft.
- Expect the plan to change. Investigations finish and people edit the
  planning tool, so the skill is entered again to revise the plan.

## Plan Items

The plan is made of plan items: an epic, stories, and tasks, using only
the levels the work needs. The
[Delivery Plan Guide](references/delivery-plan-guide.md) defines them, what
each states, and the kinds of task. Read its Plan Items section before
the first step that identifies or describes one.

A plan item is not a work item; that term keeps its meaning from
[Work items](references/work-items.md).

## Grilling

Steps use the [`grilling` skill](../grilling/SKILL.md) for decision
rounds with the user. Read it when a step first needs one. Apply these
settings in every step; each step states only its subject and round
focus.

- **Fact-finding:** a lookup is a single direct check of the environment
  or work item, such as reading a file, running a command, or consulting
  a record. Perform lookups inline. Anything that needs investigation
  becomes an investigation task in the plan, not work for this skill.
- **Output and destination:** keep the step's open frontier, deferred
  questions with what they wait on, and settled decisions in its
  section's `Current position`. Record each round in the step's numbered
  `Round` entries.
- **Completion:** the user's confirmation settles decisions within the
  invoking step only. It does not agree the plan, authorise publication,
  or authorise the work.

## Records

Apply these in every step, in addition to
[Work items](references/work-items.md).

- Maintain the step's section of the skill's record with a
  `Current position` subheading and numbered `Round 001`, `Round 002`,
  and subsequent entries, continuing across executions.
- Keep the current position to: what is settled, what is open or
  deferred, the versions of the inputs and of other steps' positions it
  reflects, and the next action.
- Append a concise entry for each round with the user: what was
  discussed, their direction, changes made and why, and follow-up.
  Record outcomes, not transcripts.
- Keep detail in working files using the shared naming convention, with
  the step's name as the step component. Write revisions to new attempts
  and identify what each supersedes.
- When an input or another step's position changes, identify what it
  affects and mark that as needing reconsideration. Earlier agreement
  does not cover what changed later.

## Steps

Begin with [Plan Framing](#plan-framing). The remaining steps are
revisitable activities, not a fixed sequence, with these prerequisites:

- [Delivery Approach](#delivery-approach) informs
  [Work Breakdown](#work-breakdown), because how work lands decides how
  it can be cut.
- [Plan Drafting](#plan-drafting) composes the plan from the other steps
  and is where the user agrees it.
- [Tracker Publication](#tracker-publication) requires an agreed plan and
  the user's explicit instruction.
- [Plan Revision](#plan-revision) applies only after publication.

### Plan Framing

**Name:** `plan-framing`

**Purpose:** establish what is being planned, from which agreed inputs,
and where the plan will be published.

**Instructions:**

- Find the agreed description of the work in one of two places. Use
  what the user supplied: a document, such as a specification, or a
  description given in the conversation. Otherwise look at the released
  documents listed in the work item's `workflow.log`, such as a
  specification, and use those.
- When neither gives an input, ask the user for it. Do not infer the
  work from the repository or guess at it.
- When the input is a specification, confirm with the user that it is
  approved.
- Read the technical document that accompanies it as an input, such as
  a design document, when one was supplied or released. Otherwise ask
  whether there is one.
- Select the work item that holds the input, or create one following
  [Work items](references/work-items.md) when there is none.
- When the description was given in the conversation, write it to a
  working file as the user gave it, without adding to it, and confirm it
  with them. The plan then has an input it can name.
- Note the version of each input, or the date it was supplied where it
  has none.
- Establish which planning tool the plan will be published to, if any.
- Take a targeted look at the affected code or systems, enough to orient
  the breakdown. Do not survey the codebase.
- Settle these with the user through grilling. The subject is the work
  being planned, its inputs, and the planning tool. Round focus: the
  whole frontier.

**Outcome:** a user-confirmed statement of the work being planned, its
inputs and their versions, and the planning tool in use.

### Definition of Done

**Name:** `definition-of-done`

**Purpose:** agree what must be true for the work to be called done, at
each level of the plan.

**Instructions:**

- Agree done criteria for each level: the epic, each story, and each
  task. An epic's criteria are the outcomes wanted when the work is
  finished, stated at a high level, not a checklist of work products.
  Stories and tasks may also name work products and checks, such as
  tests, merged code, documentation, and manual checks.
- Write criteria as the guide's Plan Items section requires. Keep each
  level to what it needs; do not add criteria that make an item hard to
  finish.
- Read any definition of done the project already records and offer it as
  a starting point.
- Read the
  [done criteria suggestions](references/done-criteria-suggestions.md)
  and offer those for the level under discussion, saying which fit this
  work and why. Include nothing until the user chooses it, and reword
  each chosen criterion for the work.
- Settle done criteria with the user through grilling, with round focus
  limited to the level or item under discussion.

**Outcome:** agreed done criteria for the epic and for each story and
task as they are identified.

### Gap Identification

**Name:** `gap-identification`

**Purpose:** find what the inputs leave undecided or unknown, so each gap
becomes visible work.

**Instructions:**

- Look for technical gaps: questions about how the work will be done
  that the inputs do not answer. Start from the open technical questions
  in the technical document when there is one.
- Look for specification gaps: behaviour for people outside the
  delivering team that the specification does not state or states
  wrongly.
- Do not resolve gaps. Pass a technical gap to
  [Work Breakdown](#work-breakdown) as an investigation task, and a
  specification gap as a specification change task. Identify the tasks
  that depend on each.
- Tell the user when a specification gap is found. Do not decide the
  behaviour.

**Outcome:** a list of gaps, each with its kind, what depends on it, and
the task that will settle it.

### Delivery Approach

**Name:** `delivery-approach`

**Purpose:** agree how the work will land, such as on a feature branch,
in pieces on the main branch, or a mix, and the rules that follow for
each task.

**Instructions:**

- Look at how the project lands work today, such as its branches, recent
  history, and any convention it records.
- Propose where this work lands: on a feature branch until complete, in
  pieces on the main branch, or a mix where parts land differently. Show
  what each candidate means for the tasks.
- Settle the choice with the user through grilling, with round focus on
  the delivery approach.
- State the rules the chosen approach places on plan items. Landing in
  pieces requires every change merged to the main branch to leave it
  safe to release. A feature branch makes merging to the main branch a
  done criterion of a story or the epic, not of each task.
- Pass those rules to [Definition of Done](#definition-of-done) and
  [Work Breakdown](#work-breakdown).
- Keep this step to where work lands. It does not decide how changes are
  divided or submitted: a task may produce several changes or none, so
  do not tie plan items to commits or pull requests. Other practice,
  such as review or release expectations, belongs in done criteria.
- When the work changes no code, record that this step does not apply.

**Outcome:** an agreed delivery approach and the constraints it places
on plan items.

### Work Breakdown

**Name:** `work-breakdown`

**Purpose:** break the work into plan items the user agrees are
manageable, with an honest view of each one's effort, doubt, and
complexity.

**Instructions:**

- Break the work into plan items following [Plan Items](#plan-items).
- Include an investigation task for each technical gap and a
  specification change task for each specification gap. Mark the tasks
  that depend on them as blocked, with unknown effort where it cannot be
  judged.
- State the effort, doubt, and complexity of each task. Go only as deep
  as needed to judge them.
- Propose the breakdown to the user and revise it with them. Settle
  decisions through grilling, with round focus limited to the story
  under discussion.

**Outcome:** a breakdown of plan items the user has reviewed, each with
its kind, done criteria, assumptions, and judged effort, doubt, and
complexity.

### Dependency Mapping

**Name:** `dependency-mapping`

**Purpose:** record which plan items depend on others, and what items
that can proceed in parallel need to agree first, such as a shared
interface or code structure.

**Instructions:**

- Record a dependency where one plan item cannot start, or cannot
  finish, until another is done. State it on the dependent item as what
  it is blocked by.
- Record only real dependencies. Do not chain items in the order they
  were thought of; a dependency that is not needed hides work that could
  proceed in parallel.
- Find items that could proceed in parallel but rely on something
  shared, such as an interface, a data format, or code structure. Name
  that shared ground.
- Where the technical document already defines the shared ground, name
  the document and section on each item that relies on it. Where it does
  not, add a task to define it and mark the items that rely on it as
  blocked by that task. Do not define it in this skill.
- Check that the dependencies contain no cycles and fit the agreed
  delivery approach.
- Show the user the resulting order: what can start now, what waits on
  what, and what can proceed in parallel.

**Outcome:** recorded dependencies between plan items, and the shared
ground that parallel items rely on.

### Plan Drafting

**Name:** `plan-drafting`

**Purpose:** compose the definition of done, delivery approach,
breakdown, and dependencies into one plan document, and refine it with
the user until they agree it.

**Instructions:**

- Begin once a breakdown exists. An early draft can expose gaps; it does
  not require every step to be settled.
- Read and follow the
  [Delivery Plan Guide](references/delivery-plan-guide.md). Use its
  structure, editorial standard, and completion review.
- Compose from the current positions of the other steps. Do not add,
  remove, or resize plan items during composition. Return gaps and
  conflicts to the responsible step.
- Write each draft as a working file using the shared naming convention,
  with `plan-drafting` as the step component, such as
  `plan-drafting-team-invitations-001.md`. Write revisions to new
  attempts and identify what each supersedes.
- State the versions of the inputs the draft reflects. When an input or
  another step's position changes, mark the draft as needing revision
  until reconciled.
- Before presenting a draft, consider a cold read by a subagent given
  only the draft and its inputs. Ask it to report items it cannot act on
  without more context.
- Present drafts to the user and incorporate their feedback. Treat
  feedback that changes done criteria, the delivery approach, the
  breakdown, or dependencies as direction for the responsible step.
- Only the user declares the plan agreed. Record the agreed version.
  Agreement does not authorise publication or the work.
- Release the agreed plan to `delivery-plan.md` at the root of the work
  item, following [Work items](references/work-items.md). Release
  again when the user agrees a later draft.
- Maintain the record's `plan-drafting` section with a
  `Current position` subheading and numbered `Review` entries.

**Outcome:** a versioned plan document the user has agreed.

### Tracker Publication

**Name:** `tracker-publication`

**Purpose:** create the agreed plan items in the user's planning tool.

**Instructions:**

- Begin only when the user has agreed the plan and asks for it to be
  published. Agreeing the plan is not an instruction to publish it.
- Read the guidance for the planning tool from the list below, when
  there is one.
- Use an integration the agent already has for the tool. When there is
  none, write the plan items to a working file for entry by hand and
  record that nothing was published.
- Settle with the user how plan items map onto the tool, reusing a
  mapping the project has already settled. Record where it is kept.
- Before creating anything, show the user what will be created: the
  number of items at each level, the dependencies, and the items in
  outline.
- Create one or two items as a sample, then stop and ask the user to
  check them in the tool. Correct the mapping if they are wrong. The
  user then chooses whether to continue one item at a time or to create
  the rest.
- Create a parent before its children, and items before the
  dependencies between them.
- As each item is created, record its identifier in the tool against the
  plan item in the skill's record, so an interrupted publication can
  resume without creating duplicates.
- If creating an item fails, stop and report what was and was not
  created. Do not delete created items to tidy up.
- Do not refer to the work item's location in published items.

**Available tool guidance:**

- [Jira](references/jira.md): a default mapping, what to establish for
  each project, and cautions.

**Outcome:** plan items created in the planning tool, with each item's
identifier there recorded against it in the skill's record.

### Plan Revision

**Name:** `plan-revision`

**Purpose:** revise a published plan when an investigation finishes, a
specification changes, or the work shows the breakdown is wrong.

**Instructions:**

- Treat the planning tool as the current state of the plan. Read it
  before proposing changes, including edits people made there.
- Propose changes to the user and apply them to the planning tool once
  agreed.
- Leave the agreed plan document as the record of what was first agreed.
  Note each revision in the skill's record.

**Outcome:** the planning tool updated with agreed changes, and the
revision noted in the skill's record.

## Output

A delivery plan produced by [Plan Drafting](#plan-drafting) following
the [Delivery Plan Guide](references/delivery-plan-guide.md), agreed by the
user, describing:

- The inputs the plan reflects and their versions.
- What done means for the epic, each story, and each task.
- How the work will land.
- The plan items, with what each expects, knows, and assumes, and its
  judged effort, doubt, and complexity.
- The order of work: dependencies, shared ground, and what can proceed
  in parallel.
- The gaps found, each as a task.

When the user asks for it, the plan items are also created in their
planning tool by [Tracker Publication](#tracker-publication). After
that, the planning tool holds the current state of the plan.

The plan stays with the work item. This skill does not perform the
work, and an agreed or published plan does not authorise it.
