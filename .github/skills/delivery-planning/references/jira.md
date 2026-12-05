# Jira

This guidance applies when publishing plan items to Jira, or revising
them there. A mapping the project has already settled takes precedence.

## Default Mapping

| Plan | Jira |
| --- | --- |
| Epic | An issue of type Epic |
| Story | An issue of type Task or Story, with the epic as its parent |
| Task | A sub-task of its story's issue |
| Blocked by | The issue link "is blocked by" |
| Kind of task | A label, such as `investigation` |
| Item content | Sections of the description |

Standard Jira places stories and tasks at one level beneath an epic, with
sub-tasks below them. A plan story therefore becomes an issue at that
level and its tasks become sub-tasks, so every plan item has an issue
that carries its own done criteria.

When a plan has no stories, each task is an issue of type Task with the
epic as its parent.

Write an item's description in this order: what is expected, what is
known, assumptions, and done criteria.

## Establish for Each Project

Look at the project's existing issues before proposing a mapping, then
settle these with the user:

- The project key, and that the user authorises creating issues there.
- The issue types available and whether its hierarchy differs from the
  default above.
- Which issue type a story uses, and whether the project's boards show
  sub-tasks in a way that suits tracking tasks one by one.
- The names of its link types.
- Required fields and the values to give them.
- The labels to use for kinds of task.

Record the agreed mapping in the project's knowledge base when it has
one, and otherwise in the skill's record. Reuse it for later plans and
revisions.

## Access

- When the agent has no integration for Jira, use Atlassian's command
  line program, `acli`, where it is available.
- Signing in is the user's action. Before proposing to create anything,
  check access with a read, such as viewing an existing issue in the
  project. If that fails, ask the user to sign in. Do not handle their
  credentials.
- Read the program's help for a command before using it, such as
  `acli jira workitem create --help`. Do not rely on remembered flags.
- Where the program can create an item from a file, write the item to a
  file the user can read first.
- Create a dependency with the program's link command once both items
  it joins exist.

## Cautions

- Some boards and sprints show a sub-task only as part of its parent.
  Check this with the user before relying on sub-tasks for tracking.
- How a description must be formatted depends on the integration in use.
  Check the layout on the sample items before creating the rest.
- Create and revise plan items only. Do not change status, assignee, or
  sprint unless the user asks.
- Do not delete an issue to correct a mistake without the user's
  agreement. Other people may already have seen or linked it.
