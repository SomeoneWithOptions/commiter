package main

import (
	"fmt"
	"io"
)

func printHelp(w io.Writer) error {
	_, err := fmt.Fprint(w, `commiter — AI commit messages

USAGE
  c [options] [--] [path ...]

  With paths, only those files (and deletions under them) are staged and
  committed. Fails if the index already has staged changes outside the paths.
  Put options before paths.

OPTIONS
  --staged               Commit only changes already staged with git add.
  --suggest              Print the generated message without committing.
  --message, -m <text>   Commit this message. Skips AI; no API key needed.
  --message-file <path>  Commit a message from a file; - reads stdin. Skips AI.
  --dry-run              Show the diff and message without committing or pushing.
  --edit                 Review or edit the message in Git's editor. Needs a TTY.
  --push                 Push after a successful commit.
  --model <id>           OpenRouter model to use; overrides openrouter.model.
  --config <path>        Config file to use instead of the default.
  --json                 Print one JSON object on stdout (and JSON errors on stderr).
  --help, -h             Show this help.
  --version              Print version and build info, then exit.

AGENT WORKFLOW
  c --json --suggest -- <files>        # message only; nothing is committed
  c --json -m "<message>" -- <files>   # commit; prints sha, branch, files
  c --json --dry-run -- <files>        # preview diff + message, no commit
  Prefer paths or --staged: the default stages ALL files, including untracked.
  stdout carries data only; stderr carries errors and (TTY-only) progress.
  Never pass --edit; it needs a terminal and fails without one.
  Keep message files outside the repo so they are never staged.

CONFIG
  Store openrouter.api_key and openrouter.model in the config file, or export
  OPENROUTER_API_KEY. openrouter.model is required unless --model is passed.

NOTES
  Default: stage all changes, generate a message, and commit. No push.
  --staged cannot combine with paths.
  Progress spinner appears only when stderr is a terminal.
  --suggest cannot combine with --dry-run, --edit, --push, --message, or --message-file.
  --message and --message-file cannot combine with each other or with --edit.

JSON OUTPUT (--json)
  {"mode":"commit|suggest|dry-run","message":"...","files":["a.go"],
   "model":"...","diff_truncated":false,"commit":"<sha>","short_commit":"<sha>",
   "branch":"main","pushed":false}            diff included for dry-run only
  Errors: {"error":"...","code":"usage|no_changes|config|api|git|push|failure","exit_code":N}

EXIT CODES
  0  success           4  config, API key, or model missing
  1  unclassified      5  OpenRouter request failed
  2  invalid options   6  git operation failed
  3  no changes        7  commit succeeded but push failed
`)
	return err
}
