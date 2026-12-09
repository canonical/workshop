```{eval-rst}
:orphan:

.. meta::
   :description: Workshop testing guidance covering gocheck suite conventions,
                 shared checkers, test data and setup, contract-driven tests,
                 error assertions, and test comments.
```

(testing_guidance)=

# Testing guidance

## Suite conventions

The project uses `gopkg.in/check.v1` (gocheck) for unit tests.

These conventions apply in full to new suites and new test files. Many
existing suites predate them. When working in an existing suite,
follow the arrangement that suite already uses. Do not reorder it,
move its helpers, convert its receivers, or add comments to tests you
are not otherwise changing, unless the user asks for it.

- Register the suite immediately after its type declaration, for
  example `var _ = check.Suite(mySuite{})`. Do not place the
  registration between test methods or at the bottom of the file. A
  reader should see that the suite is registered, and how, without
  searching for it.
- When a suite holds no state, register it by value with `mySuite{}`
  and declare its methods on the value: `func (mySuite) TestXxx`. A
  suite holds no state when its struct has no fields and no fixture
  method stores anything on it. A pointer adds nothing there.
- When a suite keeps state, such as fields set in `SetUpTest`,
  register `&mySuite{}` and declare its methods on `*mySuite`.
- The registration and the receivers must agree. gocheck finds tests
  in the method set of the registered value, so a method declared on
  `*mySuite` is never run when the suite is registered as `mySuite{}`.
  Nothing reports the skipped test.
- When adding to an existing suite, follow the registration and
  receiver form it already uses, even where the suite could have been
  registered by value. If you are asked to convert one, change the
  registration and every receiver together.
- Omit the receiver variable when a test method does not use the
  suite. Write `func (mySuite) TestXxx(c *check.C)`, not
  `func (s mySuite) TestXxx(c *check.C)`. The same applies to pointer
  receivers: write `func (*mySuite) TestXxx(c *check.C)`.
- Test methods are named `TestXxx` on the suite struct and take
  `*check.C`.
- Order suite test methods alphabetically. When adding a test to a
  suite that does not follow alphabetical order, place the new test in
  the best position the suite's existing arrangement suggests.
- Place helper functions and shared fixtures before the suite's test
  methods, also in alphabetical order. In an existing file that keeps
  its helpers elsewhere, add new helpers alongside them.
- Use `c.Check` when a failure does not prevent the rest of the test
  from running. `c.Check` reports the failure and keeps going, so a
  single run surfaces every violation rather than stopping at the
  first one. Use `c.Assert` only when the test cannot safely
  continue.
- Use `c.MkDir` from gocheck to create temporary directories that are
  automatically cleaned up.

## Shared test helpers

Before writing a helper or a custom assertion, check
`internal/testutil`. It holds the project's shared gocheck checkers and
the `BaseTest` suite base. Prefer them over writing the same check or
cleanup by hand.

| Need | Use |
| --- | --- |
| Error identity | `testutil.ErrorIs` |
| File presence and content | `FilePresent`, `FileAbsent`, `FileEquals`, `FileContains`, `FileMatches`, `DirEquals` |
| Symlink targets | `SymlinkTargetEquals`, `SymlinkTargetContains`, `SymlinkTargetMatches` |
| Collections | `Contains`, `DeepContains`, `DeepUnsortedMatches` |
| JSON | `JsonEquals` |
| Integer comparison | `IntLessThan`, `IntGreaterEqual`, and the rest of that family |
| Cleanup run after each test | embed `BaseTest` and call `AddCleanup` |

A suite that embeds `testutil.BaseTest` keeps state, so register it as
`&mySuite{}`. `BaseTest` runs the cleanups from its own `TearDownTest`.
If the suite defines its own `SetUpTest` or `TearDownTest`, those hide
the embedded methods, and the cleanups run only when the suite calls
them itself:

```go
func (s *mySuite) SetUpTest(c *check.C) {
    s.BaseTest.SetUpTest(c)
    // suite setup
}

func (s *mySuite) TearDownTest(c *check.C) {
    s.BaseTest.TearDownTest(c)
    // suite teardown
}
```

Add a new shared checker to `internal/testutil` when more than one
package needs it. Keep a checker used by one package in that package's
test files.

## Test constants

A one-off literal value in a test is not a reason to define a
package-level constant. Test cases are clearest when every value that
builds up the case can be read and understood inside the test.

When a literal would benefit from a name, declare a `const` inside the
test function rather than at the package level. This gives the value
meaning without forcing the reader to leave the test:

```go
func (s *mySuite) TestRejectUnknownProvider(c *check.C) {
    const unknownProvider = "notknown"
    slot := secretSlot(map[string]any{"provider": unknownProvider})
    err := interfaces.BeforePrepareSlot(s.iface, slot)
    c.Check(err, check.ErrorMatches, `provider "notknown" unknown`)
}
```

Define a package-level constant only when the value is reused across
several tests and the name adds clarity. When the name alone does not
explain the constant's purpose, add a short comment saying what it
exists to do.

Test constants should have sensible, descriptive names that reflect
their purpose. Variable names inside a test can be more relaxed, but
reusable package-level test constants should still be descriptive.

**Good**:

```go
const (
    testProjectID    = "test-project-123"
    testWorkshopName = "dev-workshop"
    fakeAPIResponse  = `{"status": "ready"}`
)
```

**Avoid**:

```go
const (
    s1 = "test-project-123"
    ws = "dev-workshop"
)
```

When a test asserts a contract or invariant, write the expected value as
a literal. If the constant changes accidentally, the test must break.
Using the package constant would silently absorb the change and the
violation goes undetected.

Using a package constant is fine when it is incidental to what the test
verifies. Supplying `workshop.MaxAttrs` as input to construct a valid
slot is reasonable; asserting that the slot has `workshop.MaxAttrs`
attributes is not.

**Asserting the contract — avoid**:

```go
c.Check(attrs, check.HasLen, workshop.MaxAttrs)  // silent if MaxAttrs changes
```

**Incidental use — fine**:

```go
slot := secretSlot(map[string]any{"attributes": validAttrs(workshop.MaxAttrs)})
```

## Test data

Build complete, realistic test data. Do not populate only the fields
that the current implementation reads and leave the rest at their zero
values. If the implementation later changes to read more fields while
preserving its contract, half-initialized test data breaks the test for
no reason. Realistic data that matches actual API responses also
catches edge cases and integration issues that simplified fakes miss.

**Avoid — half-initialized based on implementation knowledge**:

```go
testWorkshop := Workshop{
    Name: "dev",  // only the fields we know are read today
}
```

**Good — complete, realistic data**:

```go
testWorkshop := Workshop{
    Name:   "dev",
    Base:   "ubuntu@22.04",
    Status: "Ready",
    SDKs: []SDK{
        {Name: "go", Channel: "latest/stable"},
    },
}
```

## Test setup

**Pattern**: Extract common test setup into helper functions or shared
constants, but allow some duplication for clarity when needed.

**Good**:

```go
const readyWorkshopJSON = `{
    "name": "dev",
    "base": "ubuntu@22.04",
    "status": "Ready",
    "sdks": [{"name": "go", "channel": "latest/stable"}]
}`

func readyWorkshop() Workshop {
    return Workshop{
        Name:   "dev",
        Base:   "ubuntu@22.04",
        Status: "Ready",
        SDKs: []SDK{
            {Name: "go", Channel: "latest/stable"},
        },
    }
}
```

**Avoid excessive coupling**:

```go
// Reusing status across unrelated tests
const sharedStatus = "Ready" // Used for both success and error cases
```

**Rationale**: Balance between DRY and test clarity. Some duplication is
acceptable in tests to keep them self-contained and understandable.

Avoid helpers that take several parameters to tune their behavior. A
helper controlled by booleans and option structs forces every caller to
reconstruct which combination produces the scenario they need. Write
explicit helpers instead, each returning one clear outcome.

**Avoid — tunable helper**:

```go
func makeSlot(failOn string, tooManyKeys, badUTF8 bool) *sdk.SlotInfo
```

**Good — explicit helpers**:

```go
func secretSlotTooManyKeys() *sdk.SlotInfo
func secretSlotBadUTF8Key() *sdk.SlotInfo
```

## Mocks

Avoid unnecessary mocks. Prefer real lightweight implementations or
fakes where feasible.

**Rationale**: Minimal mocking keeps tests maintainable.

## JSON API mocking

**Pattern**: In command packages, test API interactions by mocking JSON
HTTP responses, not by creating ad-hoc client interfaces.

**Good**:

```go
// In cmd/workshop/connect_test.go
func (s *connectSuite) TestConnect(c *check.C) {
    s.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
        json.NewEncoder(w).Encode(ConnectionsResponse{
            Plugs: []Plug{{Name: "test"}},
        })
    })

    err := cmdConnect.Run(cmdConnect.Command(), []string{"test"})
    c.Assert(err, check.IsNil)
}
```

**Avoid**:

```go
// Creating ad-hoc interface in cmd package
type Client interface {
    Connections() ([]Connection, error)
}

func (c *CmdConnect) SetClient(cli Client) {
    c.client = cli
}
```

**Rationale**: Keeps interface definitions in appropriate packages (client
library) and maintains architectural boundaries. Command packages should
focus on CLI logic, not define their own client interfaces.

## Contract-driven tests

Write tests against the contract the code offers, not the implementation
it happens to use today. Someone should be able to replace the
implementation with a different one that conforms to the same contract
and no tests should break.

Tests that break because an implementation detail changed — without the
contract changing — erode confidence. The reader cannot tell whether
the failure is a real problem or just a test coupled to the old
implementation.

Test behavior and observable outcomes, not internal state:

**Good**:

```go
func (s *IntegrationSuite) TestLaunchWorkshop(c *check.C) {
    err := s.cli.Launch("dev")
    c.Assert(err, check.IsNil)

    workshops, err := s.cli.List()
    c.Assert(err, check.IsNil)
    // Indexing below would panic on an empty list, so stop here.
    c.Assert(workshops, check.HasLen, 1)
    c.Check(workshops[0].Name, check.Equals, "dev")
}
```

**Avoid**:

```go
func (s *IntegrationSuite) TestLaunchWorkshop(c *check.C) {
    err := s.cli.Launch("dev")
    c.Assert(s.cli.internal.state.workshops["dev"].created, check.Equals, true)
}
```

Source documentation examples in tests to ensure documentation stays in
sync with code.

## Table-driven tests

**Pattern**: Parameterize tests to cover edge cases, such as different
URL formats, empty inputs, and boundary conditions, using table-driven
tests.

```go
func (ValidatorSuite) TestValidateName(c *check.C) {
    tests := []struct {
        name        string
        input       string
        expectedErr string
    }{
        {"valid name", "dev-workshop", ""},
        {"empty name", "", `name cannot be empty`},
        {"invalid chars", "dev@workshop", `name "dev@workshop" has invalid character "@"`},
    }

    for _, tt := range tests {
        c.Logf("Testing: %s", tt.name)
        err := validateName(tt.input)
        if tt.expectedErr == "" {
            c.Check(err, check.IsNil)
        } else {
            c.Check(err, check.ErrorMatches, tt.expectedErr)
        }
    }
}
```

**Rationale**: Parameterized tests improve coverage, and the table form
keeps each case visible.

## Error assertions

Assert the part of an error that callers or users rely on.

When the wording reaches the user, the message is part of the contract.
Assert the whole message with `check.ErrorMatches`:

```go
c.Check(err, check.ErrorMatches, `key "service" value cannot be empty`)
```

`check.ErrorMatches` takes a regular expression anchored at both ends,
not a plain string. Escape characters such as `(`, `.`, `[`, and `*`,
or build the pattern with `regexp.QuoteMeta`. Do not use `.*` to skip
over part of a message the test is meant to verify.

```go
c.Check(err, check.ErrorMatches, `cannot parse "a\.yaml" \(line 3\)`)
```

When callers branch on the error, its identity is the contract. Assert
a sentinel with `testutil.ErrorIs` and a typed error with `errors.As`,
then check the fields that matter:

```go
c.Check(err, testutil.ErrorIs, fs.ErrNotExist)
```

Use the checker rather than comparing the result of `errors.Is` to
`true`. On failure the checker shows the error and the target, where
the comparison shows only `false`:

```go
// Avoid
c.Check(errors.Is(err, fs.ErrNotExist), check.Equals, true)
```

If the wording of that error also reaches the user, assert both. Do
not match message text as a substitute for checking identity.

When the message contains dynamic values such as key names, use `%q` in
the production error and match the exact name in the test. For long
values that are truncated in the error, test the truncation boundary
rather than the full value.

## Test comments

Document every test you add or substantially rewrite with a short
comment describing what behavior it checks. This applies even in a
suite whose other tests have no comments. Keep comments focused on the
test's purpose:

```go
// TestBeforePrepareSlotRejectsBlankProvider checks that a blank string
// value for the provider key is rejected.
```

Do not describe which layer of validation catches the failure or
justify the test's position in the call chain. Those are implementation
details that belong in commit messages or design documents.
