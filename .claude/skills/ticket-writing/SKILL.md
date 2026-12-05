---
name: ticket-writing
description: How to write and create tickets (epics, features, improvements, bugs) for the FixMe projects. Use whenever asked to create, draft, write, split or update a ticket, issue, epic, story, task or bug report, in Linear or elsewhere.
---

# Ticket writing

Every ticket is one of three kinds. Pick the kind first, then fill **every** section of its template. Write for people: short sentences, the same term for the same thing, no filler. Never leave a section out; if something is unknown, write `TBD:` and what is missing.

| Kind | Type label | When |
|---|---|---|
| **Epic** | `Epic` + `Feature` or `Improvement` | A goal that needs several tickets to reach |
| **Ticket** | `Feature` or `Improvement` | One deliverable piece of work, usually a child of an epic |
| **Bug** | `Bug` | Something that worked, or should work, and does not |

- **Feature**: adds a capability that does not exist yet.
- **Improvement**: changes or extends something that already exists (behaviour, performance, tooling, docs, process).

## Where tickets go

- Tracker: **Linear**, team **FixMe General** (`FMG`), project **FixMeApp 2027**, unless the user names another.
- Every epic, ticket and bug goes in the project, including sub-tickets of an epic.
- Titles:
  - Epic: plain outcome, no prefix, e.g. `Engineering conventions for the FMAVN rebuild`.
  - Ticket: `[Feat]: ...` or `[Impr]: ...` followed by the outcome, e.g. `[Feat]: Set up the ADR log in fmavn-contracts`.
  - Bug: `[Bug]: ...` followed by the symptom, e.g. `[Bug]: Booking total ignores voucher on Android`.
- Add technology or area labels when they exist (`Backend`, `Golang`, `PHP` …).
- A ticket that belongs to an epic is created as its **sub-issue** (parent = the epic).
- Before creating, search for an existing ticket with the same goal to avoid duplicates.
- Create the epic first, then one ticket per A/C item, then update the epic's A/C list with the ticket ids.

## Epic template

```markdown
## Goals
High-level outcomes this epic achieves. 1–5 bullets, each a result, not a task.

## Scenarios
The current situation and why the goals matter: who is affected, what goes wrong or is missing today, what it costs.

## Implementation Notes
### Technical
High-level approach, affected repos and systems, dependencies, risks.
### Non-technical
Process, people, rollout, communication, documentation, decisions needed.

## Acceptance Criteria
- [ ] Concrete, checkable result. One item per sub-ticket (FMG-xx).
- [ ] ...
```

## Ticket template (Feature or Improvement)

```markdown
## Goals
What this ticket achieves, in 1–3 bullets.

## Scenarios
Current situation and why this ticket is needed. Link the parent epic.

## Implementation Notes
### Technical
Approach, files, repos, endpoints, data changes, dependencies.
### Non-technical
Process, docs, people to inform, decisions, rollout.

## Acceptance Criteria
- [ ] Concrete, checkable result.
- [ ] ...

## Automation Tests
| # | Case | Steps / input | Expected result |
|---|---|---|---|
| A1 | Happy path ... | ... | ... |
| A2 | Edge case ... | ... | ... |
| A3 | Failure case ... | ... | ... |

## Manual Tests
| # | Case | Steps | Expected result |
|---|---|---|---|
| M1 | ... | 1. ... 2. ... | ... |
```

## Bug template

```markdown
## How to Reproduce
- **Environment**: production / staging / dev, app version or commit, device and OS or browser.
- **Screen / URL**: screen name in the app or the full URL.
- **Steps**:
  1. ...
  2. ...
- **Screenshots / recordings**: attach or link; write "none" if there are none.

## Background Context
- **Account(s)**: test account or user id (never passwords or personal data).
- **Frequency**: always / x of y attempts / only under condition ...
- **Since**: first seen date or release, if known.
- **Impact**: who is affected, how many, money or data at risk, workaround.

## Acceptance Results
| | Result |
|---|---|
| **Current** | What happens now. |
| **Expected** | What should happen instead. |

## Automation Tests
Test cases to add so the bug cannot come back.
| # | Case | Steps / input | Expected result |
|---|---|---|---|
| A1 | Reproduce the original bug | ... | ... |
| A2 | Related edge case | ... | ... |

## Manual Tests
| # | Case | Steps | Expected result |
|---|---|---|---|
| M1 | Original scenario | 1. ... | ... |
| M2 | Regression around the fix | 1. ... | ... |
```

## Writing the test cases

List **all** cases you can think of, each with its own expected result:

- happy path;
- each validation rule and its error;
- boundaries (empty, zero, maximum, just over the maximum);
- permissions: each role that may act, and one that may not;
- state: every status the object can be in when the action happens;
- concurrency and retries (double submit, two users at once, callback received twice);
- failures of dependencies (payment gateway down, SMS not delivered, timeout);
- localization (`vi` and `en`) and time zones where relevant.

Automation tests name the test level (unit, integration, API, end-to-end). Manual tests are written so someone who did not build the feature can run them.
