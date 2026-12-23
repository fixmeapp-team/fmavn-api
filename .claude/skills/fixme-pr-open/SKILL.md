---
name: fixme-pr-open
description: How to open GitHub pull requests for the FixMe repos (fmavn-*, fixmeapp-*, anything under fixmeapp-team) - branch, commits, checks, title, description, and following the PR until it is ready to merge. Use whenever asked to open, create, raise or update a PR in these repos, or to start working on a ticket, which ends with a PR. To review someone's PR, use fixme-pr-review instead.
---

# Opening a FixMe PR

A PR is ready when a reviewer can understand it from its description alone, every check that can run has run, and nothing in it is a surprise.

"Start working on a ticket" covers all of this: do the work, push it and open the PR without asking again. Merging and approving are never included.

## 1. Branch

- Start from the latest `main`. Never commit to `main`.
- With a ticket: use the branch name Linear gives (`gitBranchName`, e.g. `tracnguyenp/fma-55-feat-organize-the-api-into-business`), and move the ticket to **In Progress**.
- Without a ticket: `claude/<short-topic>`, or your own name instead of `claude`.
- One ticket per PR. Work you find on the way that the ticket does not need gets its own ticket (`ticket-writing` skill), and a line under "Notes for review".

## 2. Check before you push

1. Run every check in the repo's `AGENTS.md` or `README.md` (format, lint, build, tests), and everything its CI runs that can run locally.
2. Go through the ticket's Acceptance Criteria, Automation Tests (A1, A2 …) and Manual Tests (M1, M2 …). Run each one you can and write down the real result.
3. For a new check or test, break the rule on purpose once to see it fail, then undo that.
4. Read your own full diff: the repo's skills are followed, docs match the code, and there are no secrets, debug code, temporary files or unrelated changes.

## 3. Commit

- Subject: `FMA-55: Organize the API into business-domain modules`. Ticket id, colon, then what the commit does, starting with a verb. Without a ticket, leave the id out.
- Body, when the subject is not enough: what changed and why, in a few lines.
- Ticket ids use the team key Linear shows today (`FMA`). Older commits and docs say `FMG` for the same tickets.
- Do not rewrite commits that are already under review; add new ones.

## 4. Title and description

The title has the same form as a commit subject and describes the whole PR.

Use this template. Leave a section out only when it would be empty.

```markdown
## Summary

[FMA-55](<Linear URL>): one or two sentences on what this PR does and why.

- What changed, one item per part that matters to a reviewer.

## Notes for review

1. **Short point.** Decisions you made, anything that differs from the ticket, known limits, and what is left for another ticket.

## Tests

Automated:
- [x] A1 what was checked: the result
- [ ] A5 what was not checked: why

Manual:
- [x] M1 what was done: the result
- [ ] M2 what the reviewer should do: the expected result
```

- Tick only what you ran and saw pass on this branch. Never tick a box because it should pass.
- Use the ticket's test ids. Without a ticket, list the checks you ran.
- Write for someone who has not read the ticket: short sentences, no filler. Link to files and ADRs instead of repeating them.
- The `fmavn-*` repos are public: no secrets, customer data or internal addresses in the title, description, commits or screenshots.
- For a visible UI change, add before and after screenshots.

## 5. Open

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

**The same change in several repos** (such as a shared skill): use the same branch name, title and description in each, say in the summary which repos get it, and compare checksums to show that the files are identical.

## 6. Follow it until it is ready

1. Turn on autofix, or subscribe to the PR's activity. If you can do neither, say so and check the PR yourself.
2. **CI fails**: find the cause, fix it, and run the same check locally before pushing. Never skip or weaken a test to get green.
3. **Merge conflict**: merge `main` into the branch and run the checks again.
4. **Review comment**: confirm it in the code. Then fix it, or answer with the reason not to; reply in the thread, and resolve it once it is handled. Ask the ticket's owner when a comment changes the scope or needs a product decision.
5. Update the description when the PR changes: ticked tests, notes, title.

The PR is ready when CI is green on the latest commit, every thread is resolved and there is no conflict. `main` also needs one code owner approval. If the repo has no CI, say that; never call it green.

## 7. Report back

Say what the PR does, what was tested and what was not, and what the reviewer must decide. End with the links you mentioned, each with a short description: PRs first, then tickets, then comments, then others.
