---
name: "judge"
description: "Use in any project before telling Tyler that work he asked for is done: ask his judge whether his instructions were followed, fix what it finds, and ask again."
---

# Ask the judge before saying work is done

The judge reads what Tyler wrote to this session from the session's own record, the `CLAUDE.md` files it started with, his commandments and the work. It answers, for each of his instructions, whether the work followed it. It never reads your account of the work, and it changes, approves and sends nothing.

## When to ask

- Before you tell Tyler that work he asked for is done, in any project, and again after each round of fixes.
- Not when your answer is words alone, with no change or file made.
- Not in a task that `hq` runs: `hq` asks the judge itself when the task's work is done.

## How to ask

Ask the judge agent: the Agent tool with `subagent_type` `judge:judge`. In its prompt give only where the work is, one path to a line, and nothing about the work:

- In a git repository, the path of the repository's folder, with the branch that holds the work checked out. The judge reads the branch's change since it left the main branch, with files not yet committed.
- Outside git, the path of every file the work made or changed, from the folder you started in. Text is read as a new file, and PNG, JPEG and GIF files as pictures.

The judge's hook reads the rest itself before the agent starts, and needs Go. An ask takes a minute or two and costs about $1.

## What to do with the answer

The answer's first line says whether every instruction was followed, one was not, or the judge cannot tell. A line that starts with `judge:` says that it could not judge, and why.

- Not followed: fix each item marked "Not followed" and what the judge's reason names, then ask again.
- Cannot tell: make the work show it, for example with a test or a picture, and ask again. If it cannot be shown, tell Tyler what the judge could not tell and why.
- "does something you did not ask for": take it out unless his words ask for it, then ask again.
- "risky": say so to Tyler in one line, with the judge's reason.
- Could not judge: fix the cause it gives, such as a prompt that is not only paths or a missing fetch of `origin`, and ask again. If Go is missing, tell Tyler the judge could not be asked and why.
- If the third ask still finds an instruction not followed, stop and tell Tyler what is left and why, instead of asking a fourth time.

The judge does not run the work. Build it and run its tests yourself as well.

When you tell Tyler the work is done, give the judge's last answer with your result: its first line, and each item it marked not followed. Never say the judge passed work it did not. If you believe the judge is wrong, tell Tyler both what it said and why you disagree.