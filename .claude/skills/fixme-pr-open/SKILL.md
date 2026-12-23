---
name: fixme-pr-open
description: How to open GitHub pull requests for the FixMe repos (fmavn-*, fixmeapp-*, anything under fixmeapp-team) - ticket, branch name, commits, checks, title, description, and following the PR until it is ready to merge. Use whenever asked to open, create, raise or update a PR in these repos, or to start working on a ticket, which ends with a PR. To review someone's PR, use fixme-pr-review instead.
---

# Opening a FixMe PR

A PR is ready when a reviewer can understand it from its description alone, every check that can run has run, and nothing in it is a surprise.

"Start working on a ticket" covers all of this: do the work, push it and open the PR without asking again. Merging and approving are never included.

## 1. Ticket

Every PR goes with a ticket. No ticket, no PR.

- **Ticket given**: read it, and move it to **In Progress**.
- **No ticket given**: search Linear for one with the same goal. If there is none:
  - the goal of the change is clear: create the ticket with the `ticket-writing` skill, then go on with its code;
  - the goal is not clear, or you cannot create tickets: ask the user for a ticket, and wait before you open the PR.
- One ticket per PR. Work you find on the way that the ticket does not need gets its own ticket, and a line under Background Context.

## 2. Branch

Start from the latest `main`. Never commit to `main`. The name has this form:

```
feature|improvement|bugfix/ticket-code-short-alias
```

Examples:

```
feature/FMA-58-api-checks
improvement/FMA-39-reminder-time
bugfix/FMA-40-voucher-total
```

- **Type**: matches the ticket's label. `Feature` is `feature`, `Improvement` is `improvement`, `Bug` is `bugfix`.
- **ticket-code**: the Linear id, with the key Linear shows today (`FMA`). Older commits and docs say `FMG` for the same tickets.
- **short-alias**: two to four lowercase words that name the change, joined with dashes.
- Use this form instead of the branch name Linear suggests. Linear still links the branch, because the name holds the ticket code.
- Do not rename the branch of a PR that is already open.

## 3. Check before you push

1. Run every check in the repo's `AGENTS.md` or `README.md` (format, lint, build, tests), and everything its CI runs that can run locally.
2. Go through the ticket's Acceptance Criteria, Automation Tests (A1, A2 …) and Manual Tests (M1, M2 …). Run each one you can and write down the real result.
3. For a new check or test, break the rule on purpose once to see it fail, then undo that.
4. Read your own full diff: the repo's skills are followed, docs match the code, and there are no secrets, debug code, temporary files or unrelated changes.

## 4. Commit and PR title

Every commit subject and every PR title has this form:

```
[ticket-code] feature|improvement|bugfix(mainDomain): short description
```

Examples:

```
[FMA-55] feature(modules): organize the API into business-domain modules
[FMA-58] feature(ci): add checks on every pull request
[FMA-39] improvement(booking): make the reminder time configurable per service
[FMA-40] bugfix(promotion): apply the voucher to the booking total
```

- **ticket-code** and **type**: the same as in the branch name.
- **mainDomain**: the one area the change is mostly about, in lowercase. For product code, the business module (`booking`, `wallet`, `identity` …). Otherwise the technical area (`ci`, `docker`, `database`, `docs`, `skills`).
- **Short description**: what the change does, starting with a lowercase verb, with no full stop.
- Add a commit body when the subject is not enough: what changed and why, in a few lines.
- Do not rewrite commits that are already pushed for review; add new ones.

## 5. PR description

Always these sections, in this order:

```markdown
## 1. Why

1. A reason why we need this PR.
2. Another reason.

## 2. Background Context

1. Ticket: [FMA-58](<Linear URL>)
2. What the reader must know first: the situation today, related PRs, ADRs or tickets, limits.
3. Tested: what was run and the result, by the ticket's test ids (A1, M1 …).
4. Not tested: what was not run, and why.

## 3. What to review

1. A main thing to look at, with the file, and what to check there.

## 4. Decisions to make

1. A question the reviewer must answer, with the options and your recommendation.
```

- Every list is an ordered list (`1.`, `2.` …), nested lists too, so that people can refer to an item by its number, such as "3.2" for the second item of section 3. Never use bullets or checkboxes.
- **Why** gives reasons, not a list of changes.
- **What to review** lists the main things only, not every file. Include anything that differs from the ticket.
- Leave out **Decisions to make** when there is nothing to decide. Never make up a decision.
- Report a test as passed only when you ran it and saw it pass on this branch.
- Write for someone who has not read the ticket: short sentences, no filler. Link to files and ADRs instead of repeating them.
- The `fmavn-*` repos are public: no secrets, customer data or internal addresses in the title, description, commits or screenshots.
- For a visible UI change, add before and after screenshots to Background Context.

## 6. Open

Check first that the branch has no open PR; if it has one, update that one.

```
git push -u origin <branch>
gh pr create -R <owner/repo> --base main --head <branch> --title "<title>" --body-file <file>
```

If `gh pr create` is refused (in cloud sessions GitHub's GraphQL API is blocked), use REST:

```
gh api repos/<owner>/<repo>/pulls -f title="<title>" -f head=<branch> -f base=main -F body=@<file>
```

- Keep the description file outside the repo.
- Open a draft only when the work is not finished, and say what is missing.
- Reviewers are requested through `CODEOWNERS`; do not add others unless asked.

**The same change in several repos** (such as a shared skill): use one ticket, and the same branch name, title and description in each, say under Background Context which repos get it, and compare checksums to show that the files are identical.

## 7. Follow it until it is ready

1. Turn on autofix, or subscribe to the PR's activity. If you can do neither, say so and check the PR yourself.
2. **CI fails**: find the cause, fix it, and run the same check locally before pushing. Never skip or weaken a test to get green.
3. **Merge conflict**: merge `main` into the branch and run the checks again.
4. **Review comment**: confirm it in the code. Then fix it, or answer with the reason not to; reply in the thread, and resolve it once it is handled. Ask the ticket's owner when a comment changes the scope or needs a product decision.
5. Update the title and description when the PR changes, including the test results.

The PR is ready when CI is green on the latest commit, every thread is resolved and there is no conflict. `main` also needs one code owner approval. If the repo has no CI, say that; never call it green.

## 8. Report back

Say what the PR does, what was tested and what was not, and what the reviewer must decide. End with the links you mentioned, each with a short description: PRs first, then tickets, then comments, then others.
