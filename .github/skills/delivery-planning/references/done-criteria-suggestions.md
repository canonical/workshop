# Done Criteria Suggestions

This guidance applies when agreeing done criteria for the plan items of
a delivery plan. A definition of done the project already records comes
first.

The criteria below are suggestions for what could be used. They are not
a required set or a checklist. A plan takes only the criteria its user
chooses, each reworded for the work.

## Epic

- The feature has been released and users can install it.
- A user can do what the feature is for.
- The person who asked for the work has seen it and agrees it does what
  they needed.
- What worked before still works, including for users who upgrade.
- When the feature fails, the user is told what went wrong clearly
  enough to act on it.
- The feature performs within the limits the specification sets, or no
  worse than before where it sets none.
- The people who run the feature can tell that it is working, and find
  out why when it is not.
- The feature's security promises hold.
- The work is built the way the team intended, so the next piece of the
  same kind costs less.
- Temporary scaffolding, such as feature flags and compatibility code,
  is removed, or a task to remove it is recorded.
- User documentation and release notes are complete and match what was
  released.
- The inputs, such as the specification, describe what was released,
  with no question left open.
- Automated tests run in CI.
- Test coverage reaches a figure the team sets, such as 90%, or is no
  lower than before.
- What cannot be automated has been checked by hand on the released
  build.
- No known defect stops the feature's main use.
- Work left out on purpose is recorded where the team tracks it.

## Story

- The story's behaviour can be shown working from end to end.
- Integration tests cover the places where the story meets other parts
  of the system.

## Delivery Task

- The task's changes have been reviewed the way the team requires.
- Unit tests cover the behaviour the task adds or changes.
- Property-based tests cover logic with many possible inputs, such as
  parsing or encoding.
- The checks the project runs, such as linting and static analysis,
  pass.

## Investigation Task

- The findings can be used as inputs by the tasks that depend on the
  investigation, and leave them with fewer unknowns.
- The findings state what was ruled out and what is still unknown.
- Code written to find the answer is thrown away or marked as a
  prototype.
