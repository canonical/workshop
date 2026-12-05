# Delivery Plan Guide

## Purpose and Audience

Produce a delivery plan that the people involved can read and agree
before any work is created in a planning tool. The plan states what done
means, how the work will land, and the plan items that make up the work.

Readers are the people who will track the work and the people and agents
who will carry it out. They have the inputs the plan names, such as a
specification, but not the planning discussion.

The plan is not a specification, a technical design, or a record of
progress. It stays with the work item, so it may link to work item
records and working files. Once its items are published, the planning
tool holds the current state and the plan remains the record of what was
agreed.

## Plan Items

The plan is made of plan items at up to three levels: an epic for the
whole of the agreed work, stories for parts that deliver something
together, and tasks for single pieces of work. Use only the levels the
work needs.

- Together the plan items are the whole of the work needed to meet the
  epic's done criteria.
- Size a task as a developer would expect: small, well defined, and
  delivering one manageable piece, whether a person or an agent does it.

Give every plan item:

- A title naming what it delivers.
- **Expected:** what will exist or be true when it is finished.
- **Known:** the facts a reader needs to start, kept short. Name the
  input document and section that holds the depth.
- **Assumptions:** what the plan assumed in defining the item.
- **Done when:** its done criteria, written out in full.

Give every task as well:

- **Kind:** delivery, investigation, or specification change.
- **Blocked by:** the items it depends on, if any.
- **Relies on:** shared ground it has in common with other items, such
  as an interface, naming where that is defined.
- **Effort, doubt, and complexity:** each judged in the words the user's
  team uses, such as small, medium, and large. Unknown is a valid value.

State done criteria at each level for that level only. Do not repeat a
parent's criteria on its children or a child's on its parent.

Write each done criterion as an end state that someone can observe, and
name its subject in full: "team invitations have been released", not
"the feature has been released". A criterion is judged from the item
alone, often in a planning tool apart from the inputs. Do not point
into the inputs with a section, a number, or an identifier, such as
"open issue 4 is closed". State what must be true instead.

An investigation task states the question, what depends on the answer,
and is done when a recommendation is written and agreed. A specification
change task states the behaviour that is missing or wrong and is done
when the specification is amended and agreed. Neither proposes the
answer.

## Document Structure

Use the following top-level headings in this order, beneath a descriptive
document title. Omit optional sections when they add nothing.

### At a glance

Required. Name the work and the inputs the plan reflects, with their
versions. Summarise the plan in a few sentences: its stories, what can
start now, and the unknowns that matter most.

### Definition of done

Required. State the epic's done criteria. Story and task criteria appear
on their items.

### Delivery approach

Required when the work changes code. State where the work lands and the
rules that places on plan items.

### Plan items

Required. Present the epic, its stories, and their tasks in that
hierarchy, each following [Plan Items](#plan-items).

### Order of work

Required. State what can start now, what waits on what, and what can
proceed in parallel. Use a list or table; supply diagram source only when
it is clearer.

### Gaps

Optional. List the technical and specification gaps found in the inputs,
each with the task that will settle it.

### Further detail

Required. Provide descriptive links to the inputs and to the skill's
record for current status.

## Editorial Standard

- Write in direct, neutral, professional English, following the
  project's conventions for language.
- Write each item for a reader who has not seen the planning discussion.
- Keep items short. In **Known**, name the document and section that
  holds the depth instead of restating it. Done criteria do not point to
  the inputs.
- Use the inputs' terms for anything the inputs name.
- Do not decide behaviour or design the work. State what is unknown as
  unknown; do not guess effort to fill a field.
- Present assumptions as assumptions.
- Omit process narration and round history.

## Completion Review

Before presenting a plan, check:

- Can a reader holding the inputs understand each item without the
  planning discussion?
- Do the plan items together cover what the inputs call for and the
  epic's done criteria?
- Are each level's done criteria met by its own work together with its
  children being done, with none repeated across levels?
- Can each done criterion be judged from its item alone, with its
  subject named in full?
- Does every gap found have a task, with the items that depend on it
  marked as blocked?
- Is each task small enough to be one manageable piece?
- Are the dependencies free of cycles and consistent with the delivery
  approach?
- Is any behaviour decided, design done, or effort guessed here that
  should have been left as a task or as unknown?

Revise composition problems before presenting the plan. Return gaps in
what was agreed to the responsible step.
