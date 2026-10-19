package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if err := run(args, os.Stdin, os.Stdout, os.Stderr); err != nil {
		if wantsJSON(args) {
			_ = writeJSONError(os.Stderr, err)
		} else {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(exitCodeFor(err))
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) (runErr error) {
	flags := flag.NewFlagSet("commiter", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	model := flags.String("model", "", "OpenRouter model to use; overrides config")
	configPath := flags.String("config", "", "Config file path")
	pushChanges := flags.Bool("push", false, "Push to remote after committing")
	staged := flags.Bool("staged", false, "Only use staged changes")
	dryRun := flags.Bool("dry-run", false, "Preview diff and message without committing")
	edit := flags.Bool("edit", false, "Open Git's editor before committing")
	suggest := flags.Bool("suggest", false, "Print only the generated message without committing")
	messageFile := flags.String("message-file", "", "Read message from a file, or - for stdin; skip AI generation")
	var inlineMessage string
	flags.StringVar(&inlineMessage, "message", "", "Use this commit message; skip AI generation")
	flags.StringVar(&inlineMessage, "m", "", "Use this commit message; skip AI generation")
	var help bool
	flags.BoolVar(&help, "help", false, "Show detailed help and examples")
	flags.BoolVar(&help, "h", false, "Show detailed help and examples")
	showVersion := flags.Bool("version", false, "Print version and exit")
	asJSON := flags.Bool("json", false, "Print results as a single JSON object on stdout")
	if err := flags.Parse(args); err != nil {
		return withExit(exitUsage, err)
	}
	if *showVersion {
		return printVersion(stdout, *asJSON)
	}
	if help {
		return printHelp(stdout)
	}
	paths := flags.Args()
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			return usageErrorf("empty path argument; use --help for usage")
		}
	}
	messageFileSet, inlineMessageSet := false, false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "message-file":
			messageFileSet = true
		case "message", "m":
			inlineMessageSet = true
		}
	})
	if messageFileSet && *messageFile == "" {
		return usageErrorf("--message-file requires a path or - for stdin")
	}
	if messageFileSet && inlineMessageSet {
		return usageErrorf("--message cannot be combined with --message-file")
	}
	if *staged && len(paths) > 0 {
		return usageErrorf("--staged cannot be combined with paths; either stage files yourself and pass --staged, or pass paths and let commiter stage them")
	}
	// messageSupplied means the caller provided the message, so AI generation and config are skipped.
	messageSupplied := messageFileSet || inlineMessageSet
	if *suggest && (*dryRun || *edit || *pushChanges || messageSupplied) {
		return usageErrorf("--suggest cannot be combined with --dry-run, --edit, --push, --message, or --message-file")
	}
	if messageSupplied && *edit {
		return usageErrorf("--message and --message-file cannot be combined with --edit; edit the message before committing")
	}
	if *edit && !isTerminal(stdin) {
		return usageErrorf("--edit requires an interactive terminal on stdin; use --suggest and then --message or --message-file instead")
	}

	// Validate supplied messages before touching the index or calling Git.
	var message string
	if messageFileSet {
		var err error
		message, err = readCommitMessage(*messageFile, stdin)
		if err != nil {
			return err
		}
	} else if inlineMessageSet {
		if err := validateCommitMessage(inlineMessage, "--message"); err != nil {
			return err
		}
		message = inlineMessage
	}
	if err := isGitRepo(); err != nil {
		return err
	}

	var spinner *Spinner
	// Agent-oriented modes never emit a spinner, and neither does a stderr
	// that is not a terminal (pipes, log files, agent harnesses).
	showProgress := !*suggest && !messageSupplied && isTerminal(stderr)
	progress := func(text string) {
		if !showProgress {
			return
		}
		if spinner == nil {
			spinner = NewSpinner(text)
			spinner.output = stderr
			spinner.Start()
		} else {
			spinner.UpdateMessage(text)
		}
	}
	stopProgress := func() {
		if spinner != nil {
			spinner.Stop()
			spinner = nil
		}
	}
	defer stopProgress()

	var indexSnapshot string
	restoreNeeded := false
	defer func() {
		if restoreNeeded {
			stopProgress()
			if err := restoreIndex(indexSnapshot); err != nil {
				if runErr != nil {
					runErr = withExit(exitCodeFor(runErr), fmt.Errorf("%w (also failed to restore staged state: %v)", runErr, err))
				} else {
					runErr = withExit(exitGit, fmt.Errorf("failed to restore staged state: %w", err))
				}
			}
		}
	}()
	if !*staged {
		if len(paths) > 0 {
			if err := ensureIndexWithinPaths(paths); err != nil {
				return err
			}
		}
		var err error
		indexSnapshot, err = snapshotIndex()
		if err != nil {
			return err
		}
		restoreNeeded = true
		if len(paths) > 0 {
			progress("Staging selected paths...")
			err = stagePaths(paths)
		} else {
			progress("Staging all changes...")
			err = stageAll()
		}
		if err != nil {
			return err
		}
	} else {
		progress("Checking staged changes...")
	}
	diff, err := getStagedDiff()
	var files []string
	if err == nil {
		files, err = stagedFiles(nil)
	}
	// Restore preview staging before generation, including when reading the diff fails.
	if restoreNeeded && (*dryRun || *suggest) {
		if restoreErr := restoreIndex(indexSnapshot); restoreErr != nil {
			restoreNeeded = false
			return withExit(exitGit, fmt.Errorf("failed to restore index after preview: %w", restoreErr))
		}
		restoreNeeded = false
	}
	if err != nil {
		return err
	}
	out := result{Files: files}
	if !messageSupplied {
		progress("Generating commit message...")
		gen, err := generateCommitMessageWithConfig(diff, *model, *configPath)
		if err != nil {
			return err
		}
		message, out.Model, out.DiffTruncated = gen.Message, gen.Model, gen.Truncated
	}
	out.Message = message
	stopProgress()
	if *suggest {
		out.Mode = "suggest"
		if *asJSON {
			return writeJSON(stdout, out)
		}
		_, err := fmt.Fprintln(stdout, message)
		return err
	}
	if *dryRun {
		out.Mode, out.Diff = "dry-run", diff
		if *asJSON {
			return writeJSON(stdout, out)
		}
		_, err := fmt.Fprintf(stdout, "--- Diff ---\n%s\n\n--- Commit Message ---\n%s\n", diff, message)
		return err
	}
	out.Mode = "commit"
	if !*asJSON {
		if _, err := fmt.Fprintln(stdout, message); err != nil {
			return err
		}
	}
	if *edit {
		fmt.Fprintln(stderr, "Opening editor to confirm/edit commit message...")
		err = commitWithEditor(message)
	} else {
		progress("Committing...")
		err = commit(message)
	}
	if err != nil {
		return err
	}
	restoreNeeded = false // A push failure must not restore a pre-commit index.
	info, err := headCommitInfo()
	if err != nil {
		return err
	}
	out.Commit, out.ShortCommit, out.Branch = info.SHA, info.Short, info.Branch
	if *pushChanges {
		progress("Pushing to remote...")
		if err := push(); err != nil {
			return err
		}
		out.Pushed = true
	}
	stopProgress()
	if *asJSON {
		return writeJSON(stdout, out)
	}
	if out.Pushed {
		_, err = fmt.Fprintf(stdout, "Committed %s on %s and pushed.\n", info.Short, info.Branch)
	} else {
		_, err = fmt.Fprintf(stdout, "Committed %s on %s.\n", info.Short, info.Branch)
	}
	return err
}

func readCommitMessage(path string, stdin io.Reader) (string, error) {
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return "", usageErrorf("failed to read commit message from %q: %w", path, err)
	}
	message := string(data)
	if err := validateCommitMessage(message, fmt.Sprintf("%q", path)); err != nil {
		return "", err
	}
	return message, nil
}

func validateCommitMessage(message, source string) error {
	if strings.TrimSpace(message) == "" {
		return usageErrorf("commit message from %s is empty", source)
	}
	if strings.ContainsRune(message, '\x00') {
		return usageErrorf("commit message from %s contains a NUL byte", source)
	}
	return nil
}
