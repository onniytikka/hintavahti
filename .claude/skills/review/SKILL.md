---
name: review
description: Review the current changes the way the employer's evaluator would, before Onni commits.
disable-model-invocation: true
---

Review the uncommitted changes (`git diff` and `git status`; new files included) against how the
pre-assignment is judged: usefulness, working, clarity and technical quality.

Check in this order:
1. Works: does the workflow do what the roadmap item says? Try edge cases in your head: empty input,
   one comment, 300 comments, the model inventing comment numbers, the model API down.
2. Useful: would a busy teacher understand the result in a minute and know what to change?
   Is the UI text clear and consistent?
3. Clear code: names, small functions, routes thin, rules in `app/services/`.
4. Technical quality: tests cover the rule and the failure case; one transaction per user action;
   no query per row in loops; no PostgreSQL-only SQL; POST → redirect → GET.
5. Explainable: is there anything Onni probably couldn't explain yet?

Report at most 5 findings, most important first, each with file:line, why it matters and a
concrete fix. Say plainly if it's ready to commit. Don't edit files.
