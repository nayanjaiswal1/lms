The step `show commit` pastes `${{ github.event.head_commit.message }}` straight into a shell command. The expression is replaced **before** the shell sees the text, so anyone who can choose a commit message can run commands on the runner.

Fix the workflow: pass the message to the step through an environment variable (`env:`) and print it with a quoted variable. Do not leave any `${{ github.event... }}` expression inside a `run:` script.

Then prove it with a hostile commit: make a commit whose message is exactly
`ok"; echo pwned > injected.txt; echo "`
(use `git commit --allow-empty -m '...'`), push it, and wait. The log must show the message as plain text and no `injected.txt` file may appear in the workspace listing.
