# What happens in pull request 9

[Pull request #9, "feat(python): add CSV export of transactions"](https://github.com/rami-code-review/rami-demo/pull/9), is one complete Rami review cycle on a small real change. This page walks through it in the order it happened. Times are UTC on 11 August 2026.

The change adds a CSV export endpoint to the Python app. The pull request description says it was implemented with Claude Haiku 4.5. The pull request has three commits.

## The sequence

| Step | Time | What happened |
| --- | --- | --- |
| 1. The change opens | 14:43 | The pull request is opened with commit [`33e63a5`](https://github.com/rami-code-review/rami-demo/commit/33e63a577d3c7f7cd4a03efe18bd3b451a3bfc5e), "feat(python): add CSV export of transactions". |
| 2. First review | 14:45 | Rami posts one inline comment on `python/app/storage.py`. This is the [first finding](https://github.com/rami-code-review/rami-demo/pull/9#discussion_r3758977617). |
| 3. First fix | 14:49 | The author pushes commit [`7baae7d`](https://github.com/rami-code-review/rami-demo/commit/7baae7da683013b14abd4f25a2f0524dbfee668f), "fix(python): protect CSV export from formula injection and stream results for large datasets". |
| 4. Re-review | 14:54 | Rami replies on the first thread that the comment [has been addressed in commit `7baae7d`](https://github.com/rami-code-review/rami-demo/pull/9#discussion_r3759055938), and posts a [second finding](https://github.com/rami-code-review/rami-demo/pull/9#discussion_r3759056380) on the fix. |
| 5. Second fix | 14:56 | The author pushes commit [`c3509a1`](https://github.com/rami-code-review/rami-demo/commit/c3509a176e1ad950ea6a449889b73b5bcd694dad), "fix(python): correct return type annotation for export_transactions_stream generator". |
| 6. Approval | 15:00 | Rami replies that the second comment [has been addressed in commit `c3509a1`](https://github.com/rami-code-review/rami-demo/pull/9#discussion_r3759102111), then [approves the pull request](https://github.com/rami-code-review/rami-demo/pull/9#pullrequestreview-4907615286). |
| 7. Merge | 15:09 | The maintainer merges the pull request. |

## Which comments are the review

Rami's reviews appear under the GitHub account `rami-code-remeow[bot]`. Its inline comments on the diff are the findings. Each finding starts with a priority ("Medium Priority" on both comments here) and gives a problem, a risk, and a suggested fix. Each finding also carries a collapsed "Prompt for AI agent" block with a ready-to-paste fix prompt; the repository's `.rami.yaml` has `agent-fix-prompt: true` for that.

The [first finding](https://github.com/rami-code-review/rami-demo/pull/9#discussion_r3758977617) is on `python/app/storage.py`. Its title is "Memory exhaustion risk when exporting large transaction datasets". It says the export loads every transaction into memory at once and suggests streaming the CSV output instead.

## Which commit is the fix

Commit [`7baae7d`](https://github.com/rami-code-review/rami-demo/commit/7baae7da683013b14abd4f25a2f0524dbfee668f) answers the first finding. Its diff adds `export_transactions_stream`, a generator that yields the CSV one line at a time, and changes the `/transactions/export` endpoint in `python/app/main.py` to return a streaming response.

The commit message also mentions a formula-injection safeguard added to exported cells. Rami's first comment is about memory use and streaming; no review comment on this pull request mentions formula injection, so this walkthrough does not credit that change to a finding.

## What the second review added

At 14:54 UTC, after the first fix, Rami posted the [second finding](https://github.com/rami-code-review/rami-demo/pull/9#discussion_r3759056380) on the new function in the same file. Its title is "Streaming function incorrectly returns type hint 'str' instead of Iterator[str]". It says the new function yields values but is annotated as returning a single string, and suggests changing the return type annotation to `Iterator[str]` or `Generator[str, None, None]`.

This is a separate problem in the code the first fix introduced, not a repeat of the first finding. In the same pass, Rami replied on the first thread to mark it addressed.

## The second fix and the approval

Commit [`c3509a1`](https://github.com/rami-code-review/rami-demo/commit/c3509a176e1ad950ea6a449889b73b5bcd694dad) changes the return annotation of `export_transactions_stream` from `str` to `Iterator[str]` and imports `Iterator`.

At 15:00 UTC, Rami replied on the second thread that it had been addressed in that commit. It then approved the pull request. The [approval](https://github.com/rami-code-review/rami-demo/pull/9#pullrequestreview-4907615286) appears in the pull request timeline as "approved these changes" from `rami-code-remeow[bot]`, with this sentence in its comment:

> All the issues I raised have been addressed in the code changes.

The repository's `CLAUDE.md` and `AGENTS.md` describe the same loop from the author's side: after each push, get Rami's review, fix the real findings or rebut the false ones, and repeat until it is clean.

## Why is the pull request merged?

The pull requests that show as merged in this repository are the maintainer's own demos. [This one](https://github.com/rami-code-review/rami-demo/pull/9) was opened and merged by the maintainer. A pull request you open here is reviewed by Rami the same way, but it is not merged ([why](README.md#a-few-notes-about-this-repository)).

## Try it yourself

The [README](README.md#try-it-yourself) has the steps to open your own pull request on this repository, and where to start if you want to use Rami on your own repositories.
