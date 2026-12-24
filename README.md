# Try Rami on real pull requests

This is the public demo repository for [Rami](https://rami.reviews/?utm_source=github&utm_medium=referral&utm_campaign=getting_seen&utm_content=demo_readme), an automated code reviewer for GitHub pull requests.

Rami is an independent PR reviewer for developers shipping with coding agents like Claude Code, Cursor, and Codex. Rami reviews a pull request when you open it and again when you push. A review posts findings as review comments, and a check run summarizes what is still open. You decide what merges.

This repository exists so you can see how Rami works on real pull requests before you install it on your own repositories.

## Start here: pull request 9

[Pull request #9](https://github.com/rami-code-review/rami-demo/pull/9), "feat(python): add CSV export of transactions", is one complete review cycle from August 2026. Rami posted a finding on the first commit. The author pushed a fix. Rami reviewed the fix, found a second problem in it, and the author fixed that too. Rami then approved the pull request.

**New here? Read [What happens in pull request 9](WALKTHROUGH.md).** It walks through the pull request step by step and links to each finding, both fix commits, and the approval.

You can also:

- **Browse the other demo pull requests:** [all merged demo pull requests](https://github.com/rami-code-review/rami-demo/pulls?q=is%3Apr+is%3Amerged) (20)
- **Try it yourself:** fork this repository, build a small feature, and open a pull request against `rami-code-review/rami-demo`. Rami reviews it on the pull request. No account or subscription is needed for this. See [Try it yourself](#try-it-yourself).
- **Use the full MCP loop:** connect your coding agent so it can fetch findings, fix them, and ask for re-review. See [Use the full MCP loop](#use-the-full-mcp-loop).

## What's in this repository

There are four unfinished small apps, each in a different language:

| Directory                    | App           | What it is                                                       |
| ---------------------------- | ------------- | ---------------------------------------------------------------- |
| [`typescript/`](typescript/) | Task manager  | A small to-do web app (the kind you'd build for yourself)        |
| [`python/`](python/)         | Ledger        | A personal-finance tracker — transactions, categories, summaries |
| [`go/`](go/)                 | URL shortener | Turn long links into short ones, count the clicks                |
| [`rust/`](rust/)             | Log tailer    | A `tail -f` with built-in filtering                              |

Each app is intentionally unfinished, with a `ROADMAP.md` to help you pick the next thing to build.

The reviews here are real. No bugs were planted for Rami to "find". You write a real change, Rami reviews the actual diff, and sometimes it will simply approve it. The early demo pull requests were written with a weaker model on purpose so the review flow would be easier to see; pull request 9 says it was implemented with Claude Haiku 4.5. Use whatever model you want when you try it yourself.

## Try it yourself

1. **Pick an app** in a language you are comfortable with.
2. **Open its `ROADMAP.md`** and choose a feature.
3. **Fork this repository** and implement the feature yourself or with your coding agent.
4. **Open a pull request against `rami-code-review/rami-demo`**.
5. **Wait for Rami to review it** on the pull request. When the review completes, a check run named Rami Code Review summarizes what is still open, and the findings appear as review comments. A check that lists findings means the review completed, not that the setup is broken.
6. **Fix or rebut the findings**, then re-run the loop until it clears.

### Important: open the pull request against the demo repository

Your pull request must target:

**Base repository: `rami-code-review/rami-demo`**

If the base is your own fork, Rami will not review it here.

If you use GitHub CLI:

```bash
gh pr create --repo rami-code-review/rami-demo
```

## Try it on your own repository

Setup for your own repositories is separate from this demo. The short version, from the [public setup page](https://rami.reviews/docs/setup) and the [organizations page](https://rami.reviews/docs/organizations):

1. **Create or sign in to a Rami account** at [rami.reviews/console/login](https://rami.reviews/console/login). The account holds your plan, trial reviews, credits, and organization memberships.
2. **Install the Rami GitHub App** at [github.com/apps/rami-code-remeow](https://github.com/apps/rami-code-remeow) on the repositories Rami should review. The installation lets Rami receive pull request events and read those repositories. It does not create a Rami account.
3. **For an organization:** a GitHub organization admin who is signed in to Rami creates the organization in Rami, right after installing the GitHub App or later from the console. Installing the App does not create it. The admin who creates it becomes its owner in Rami. Until then the organization's repositories get up to 2 free reviews a day, and personal plans do not cover them. Registered organizations start on the free tier, which is shared by the whole organization; its owner can move it to Team or Team+ from the console for per-seat capacity shared across the organization.
4. **Optional: connect the MCP server** (`https://rami.reviews/mcp`) so your coding agent can fetch findings and work the review loop. Reviews still post to the pull request without it.

A completed review shows a check run named Rami Code Review that summarizes what is still open, plus review comments for the findings. On pull request 9 the check read "Found 1 issue(s)" on the first two commits and "No issues found" on the last.

Full instructions are at [rami.reviews/docs/setup](https://rami.reviews/docs/setup). Commands for each agent are in [rami.reviews/llms.txt](https://rami.reviews/llms.txt).

## Cost and your code

### What it costs

- **On this demo repository:** free. You do not need a Rami account or a subscription to open a pull request here; see the [FAQ](#faq).
- **For a personal account:** the free tier allows 2 reviews a day and 20 a month, whichever limit you reach first. New accounts also receive 10 reviews on signup to evaluate the product. Paid plans for personal accounts start with Pro (100 reviews a month). Current plans and limits are on the [pricing page](https://rami.reviews/pricing), and the [quotas page](https://rami.reviews/docs/quotas-and-credits) explains what counts.
- **For an organization:** Rami bills automatic reviews to the repository owner. In an organization's repositories that is the organization and never one of its members, so personal plans (Pro and Pro+) do not cover them. The free tier is shared by the whole organization. Its owner can move it to Team or Team+ from the console for per-seat capacity shared across the organization. See [Organizations](https://rami.reviews/docs/organizations).

Every plan has a monthly review allowance. A pull request counts once per month no matter how many files it touches, how many findings Rami raises, or how many times you re-review it after pushing fixes.

### What happens to your code

- Rami reads the diff, title, commits, comments and review threads of a pull request. It does not read the pull request description. It can also read other files in the repository, including instruction files and the Rami configuration file.
- A model request can contain the diff, the pull request title, instruction file text, file excerpts, learned notes and decisions, existing review comments and commit details. It does not contain the pull request description. Requests go through OpenRouter to model providers. The [data-handling page](https://rami.reviews/docs/data-handling) records: "When we checked on 2026-12-15, live stages used models from OpenAI, Google, Anthropic, DeepSeek and Qwen. Those are model families, not hosts." Model hosts can retain requests under their own terms.
- Rami stores a copy of the code change and related review text. The data-handling page also records: "We found stored copies that were already eligible for deletion and were still present." The page lists what is stored, the schedules, and the current limits.
- Rami does not change your code. It reports findings and explains them; you or your agent decide what to change.
- The full details are at [How Rami handles your code](https://rami.reviews/docs/data-handling) and the [privacy policy](https://rami.reviews/privacy).

## Use the full MCP loop

The review is only half of the loop. Rami speaks [MCP](https://modelcontextprotocol.io), so Claude Code, Cursor, or Codex can fetch findings, apply fixes, and ask for re-review until things clear. You still decide what merges.

This repository is already wired for that flow. The `CLAUDE.md` and `AGENTS.md` at the root tell your agent what to do after each push.

> After every push, run `/rami:review` on the PR. Fix the real findings,
> rebut the false ones. Repeat until `/rami:review` comes back clean.

**Connect your agent once** — for Claude Code:

```
/plugin marketplace add rami-code-review/claude-code-marketplace
/plugin install rami@rami-code-review
/reload-plugins
```

Then run `claude` → `/mcp` → select `plugin:rami:rami` → log in.

Useful links:

- **Claude Code / Codex marketplace setup:** https://github.com/rami-code-review/claude-code-marketplace
- **All setup instructions:** https://rami.reviews/llms.txt

Or just paste this into Claude Code, Cursor, or Codex:

> Set up the Rami code review plugin (MCP server + skills) and add a rule to run /rami:review after every push until clean. See https://rami.reviews/llms.txt.

If you already have a pull request open here, the one-liner is:

> Fetch the Rami findings on my open PR and apply them.

## Review configuration

Rami reads an optional [`.rami.yaml`](.rami.yaml) at the repository root.

This repository includes one that sets the review language to English and keeps the current defaults for everything else, so it mostly acts as a reference. You can use it to control things like review language, tone, auto-approval, and whether findings can fail CI.

If you want to experiment, changing `.rami.yaml` in your fork is a good way to do it.

The full annotated reference is at [rami.reviews/rami.yaml](https://rami.reviews/rami.yaml), and the guide is at [rami.reviews/docs/repository-configuration](https://rami.reviews/docs/repository-configuration).

## A few notes about this repository

- **Pull requests here are not merged.** This repository exists to try Rami, not to accept contributions. A pull request you open is reviewed by Rami but is not merged. The pull requests that show as merged here are the maintainer's own demo pull requests.
- **Idle pull requests are auto-closed.** You'll get a warning after 7 days of inactivity, then the pull request closes 2 days later.
- **This is a public repository.** Don't commit credentials, tokens, API keys, or anything sensitive, even on your fork.
- **A change you push here is reviewed like any other.** Rami reads it and sends it to model providers as described in [What happens to your code](#what-happens-to-your-code).

## FAQ

**Do I need a Rami account or a subscription to try this?**

No. Pull requests opened against `rami-code-review/rami-demo` can be reviewed for free here.

If you want to use the MCP fix loop from your agent on this repository, that requires signing in. The sign-in is free.

For your own repositories, you need a Rami account and the GitHub App; see [Try it on your own repository](#try-it-on-your-own-repository).

### Where should I open my pull request?

From your fork, with the **base repository set to `rami-code-review/rami-demo`**.

If the base is your own fork, Rami will not review it here.

### I opened a pull request but nothing happened

Usually one of these:

- the pull request base is your fork, not `rami-code-review/rami-demo`
- the pull request is a draft — auto-review waits until you mark it **Ready for review** (or ask your agent to review it now)
- the pull request was just opened

### Will my pull request be merged?

No, by design. This repository is for trying Rami, not for contributing code.

### Do I need to use an AI agent?

No. You can write the change yourself. If you do use an agent, Claude Code, Cursor, and Codex all work with the MCP flow.

### Can I use Rami on my own repositories?

Yes. See [Try it on your own repository](#try-it-on-your-own-repository) for the setup steps, or start at [rami.reviews](https://rami.reviews/).

### Is it safe to commit secrets here?

Never. This repository and your fork are public. Keep credentials, tokens, and API keys out of anything you push.

### How long do pull requests stay open?

Idle pull requests get a warning after 7 days, then close 2 days later.

### I already have a pull request open. How do I just get the findings and fix them?

Tell your agent:

> Fetch the Rami findings on my open PR and apply them.
