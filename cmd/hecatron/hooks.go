package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/dnf/hecatron/internal/project"
	"github.com/dnf/hecatron/internal/runner"
)

// languageExec runs a language's hook for each component, as
// libexec/lib/each-component.sh does: from the component's directory, with
// the component as $1, HECATRON_COMPONENT and HECATRON_LANG set, the
// language's environment for the component's version (project.py env),
// stdin from /dev/null; every component even after one fails. Lint then
// runs the format hook's check, unless the project turned that off or the
// lint hook checked formatting itself (HECATRON_FORMAT_CHECKED). Without a
// hook for the action, it says so as run.sh does. Its messages go to the
// job's output with the hooks': a write that fails there can't be reported
// anywhere better, so its error is dropped.
func (r *invocation) languageExec(action, lang string, wanted []string) func(context.Context, io.Writer) runner.Outcome {
	return func(ctx context.Context, out io.Writer) runner.Outcome {
		hook := r.project.Resolve(lang, action+".sh")
		if hook == "" {
			return noHook(out, action, lang)
		}
		formatHook := ""
		if action == "lint" && contains(r.shell.LintFormat, lang) {
			formatHook = r.project.Resolve(lang, "format.sh")
		}
		dirs, err := r.project.ImplDirs(lang)
		if err != nil {
			_, _ = fmt.Fprintln(out, "hecatron:", err)
			return runner.Outcome{ExitCode: 1}
		}
		dependency, _ := r.project.Dependency(lang)
		// Lint needs the linter too (golangci-lint, Clippy...): without it,
		// the toolchain is as missing as without the compiler.
		lintDependency := ""
		if action == "lint" {
			lintDependency, _ = r.project.LintDependency(lang)
		}
		base := r.environment()
		var outcome runner.Outcome
		var failed, skipped []string
		for _, dir := range dirs {
			if len(wanted) > 0 && !contains(wanted, dir.Component) {
				continue
			}
			if ctx.Err() != nil {
				break // stopped: its time limit, or Ctrl-C
			}
			component := runner.Component{Name: dir.Component, Dir: dir.Dir, Started: time.Now()}
			_, _ = fmt.Fprintf(out, "=== %s %s (%s) ===\n", action, dir.Component, lang)
			env, ok := r.languageEnv(ctx, out, base, lang, dir.Component)
			if ok {
				for _, command := range []string{dependency, lintDependency} {
					if command == "" {
						continue
					}
					if _, found := lookPath(command, getenv(env, "PATH")); !found {
						component.ToolchainMissing = true
					}
				}
				checked, err := os.CreateTemp("", "hecatron-format-checked")
				if err != nil {
					_, _ = fmt.Fprintln(out, "hecatron:", err)
					ok = false
				} else {
					_ = checked.Close() // empty: the hook writes it by name
					skip := checked.Name() + ".skipped"
					hookEnv := append(env, "HECATRON_COMPONENT="+dir.Component, "HECATRON_LANG="+lang)
					if reports := r.testReportDir(lang, dir.Component); reports != "" {
						hookEnv = append(hookEnv, "HECATRON_TEST_REPORTS="+reports)
					}
					ok = r.runHook(ctx, out, dir.Dir, append(hookEnv, "HECATRON_FORMAT_CHECKED="+checked.Name(),
						"HECATRON_SKIPPED="+skip), hook, dir.Component)
					// Lint's format check: a component whose linter skipped
					// is skipped only if its format check skipped too.
					formatSkipped := true // or no format check ran
					if info, err := os.Stat(checked.Name()); formatHook != "" && err == nil && info.Size() == 0 {
						ok = r.runHook(ctx, out, dir.Dir, append(hookEnv, "HECATRON_FORMAT_CHECK=1", "HECATRON_SKIPPED="+skip+".format"),
							formatHook, dir.Component) && ok
						formatSkipped = skipReason(skip+".format") != ""
					}
					if ok && formatSkipped {
						component.Skipped = skipReason(skip)
					}
					_ = os.Remove(checked.Name())
					_ = os.Remove(skip)
					_ = os.Remove(skip + ".format")
				}
			}
			if !ok {
				component.Failed = true
				failed = append(failed, dir.Component)
			} else if component.Skipped != "" {
				skipped = append(skipped, dir.Component+" ("+component.Skipped+")")
			}
			component.Duration = time.Since(component.Started)
			outcome.Components = append(outcome.Components, component)
		}
		switch {
		case len(outcome.Components) == 0:
			_, _ = fmt.Fprintf(out, "error: no %s implementation found (implPath, or implPaths.%s, in .hecatron/config.json)\n", lang, lang)
			outcome.ExitCode = 1
		case len(failed) > 0:
			_, _ = fmt.Fprintf(out, "%s: %s failed: %s\n", lang, action, strings.Join(failed, " "))
			outcome.ExitCode = 1
		default:
			if len(skipped) > 0 {
				_, _ = fmt.Fprintf(out, "%s: %s skipped for %d component(s): %s\n", lang, action, len(skipped), strings.Join(skipped, ", "))
			}
			if passed := len(outcome.Components) - len(skipped); passed > 0 {
				_, _ = fmt.Fprintf(out, "%s: %s passed for %d component(s)\n", lang, action, passed)
			}
		}
		return outcome
	}
}

// skipReason is what a hook wrote to HECATRON_SKIPPED (skip_component in
// languages/_hooks.sh): why it had nothing to do; "" when it did.
func skipReason(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(data), "\n")
}

// noHook is run.sh's word for a language without a hook for the action:
// the job is skipped, saying why.
func noHook(out io.Writer, action, lang string) runner.Outcome {
	if reason, ok := noHookReason(action, lang); ok {
		_, _ = fmt.Fprintf(out, "%s: %s skipped: %s\n", lang, action, reason)
		return runner.Outcome{Skipped: reason}
	}
	_, _ = fmt.Fprintf(out, "error: %s has no %s hook (.hecatron/languages/%[1]s/%[2]s.sh)\n", lang, action)
	return runner.Outcome{ExitCode: 1}
}

// noHookReason is why a language without a hook for the action is
// skipped; ok is false for an action whose hook it must have (test).
func noHookReason(action, lang string) (reason string, ok bool) {
	reasons := map[string]string{
		"lint":     "%s has no separate linter: its build treats warnings as errors (hecatron test %[1]s)",
		"build":    "no build step for %s",
		"clean":    "no build artifacts for %s",
		"prune":    "no prune hook for %s (hecatron clean %[1]s removes its build artifacts)",
		"audit":    "nothing to audit for %s (hecatron has no auditor for its dependencies)",
		"format":   "no formatter for %s",
		"deps":     "no dependency manager for %s",
		"outdated": "no outdated report for %s",
		"docs":     "no docs tool for %s",
		"bench":    "no benchmark runner for %s",
	}
	if reason, ok := reasons[action]; ok {
		return fmt.Sprintf(reason, lang), true
	}
	return "", false
}

// languageEnv is the environment for a language's hooks in a component:
// base with the language's environment for the component's version
// applied, from the Go model, else (where it declines) from project.py env.
// Its errors go to out; ok is false when it fails.
func (r *invocation) languageEnv(ctx context.Context, out io.Writer, base []string, lang, component string) ([]string, bool) {
	env, err := r.project.LanguageEnv(lang, component)
	switch {
	case err == nil:
		return env.Apply(base), true
	case !project.IsUnsupported(err):
		_, _ = fmt.Fprintln(out, "hecatron:", err)
		return nil, false
	}
	return r.languageEnvFromPython(ctx, out, base, lang, component)
}

func (r *invocation) languageEnvFromPython(ctx context.Context, out io.Writer, base []string, lang, component string) ([]string, bool) {
	cmd := exec.CommandContext(ctx, "python3", r.homePath("libexec/lib/project.py"), "env", lang, component)
	cmd.Dir, cmd.Env, cmd.Stderr = r.root, base, out
	exports, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	env, ok := applyExports(base, string(exports))
	if !ok {
		// Not the exports env_exports writes: let bash evaluate them.
		env = append(append([]string(nil), base...), "HECATRON_EVAL_ENV="+string(exports))
	}
	return env, true
}

// applyExports applies project.py's env_exports output (export NAME=WORD,
// and export PATH=WORD:"${PATH}") to env. ok is false for anything else.
func applyExports(env []string, exports string) ([]string, bool) {
	env = append([]string(nil), env...)
	for _, line := range strings.Split(strings.TrimSuffix(exports, "\n"), "\n") {
		if line == "" {
			continue
		}
		assignment, ok := strings.CutPrefix(line, "export ")
		name, word, found := strings.Cut(assignment, "=")
		if !ok || !found || name == "" || strings.Trim(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_") != "" {
			return nil, false
		}
		value, ok := shellWord(word, getenv(env, "PATH"))
		if !ok {
			return nil, false
		}
		env = setEnv(env, name, value)
	}
	return env, true
}

// shellWord is the value of a word shlex.quote writes ('...' and bare
// safe characters), and "${PATH}".
func shellWord(word, path string) (string, bool) {
	var value strings.Builder
	for word != "" {
		switch {
		case strings.HasPrefix(word, "'"):
			end := strings.IndexByte(word[1:], '\'')
			if end < 0 {
				return "", false
			}
			value.WriteString(word[1 : end+1])
			word = word[end+2:]
		case strings.HasPrefix(word, `"${PATH}"`):
			value.WriteString(path)
			word = word[len(`"${PATH}"`):]
		case strings.HasPrefix(word, `"'"`):
			value.WriteByte('\'')
			word = word[3:]
		default:
			c := word[0]
			if strings.IndexByte("\"\\$`!*?[]{}();&|<> \t~#", c) >= 0 {
				return "", false
			}
			value.WriteByte(c)
			word = word[1:]
		}
	}
	return value.String(), true
}

func getenv(env []string, name string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if value, ok := strings.CutPrefix(env[i], name+"="); ok {
			return value
		}
	}
	return ""
}

// runHook runs a hook with bash, as each-component.sh does, under the
// project's wrapper; ok is its success.
func (r *invocation) runHook(ctx context.Context, out io.Writer, dir string, env []string, hook, component string) bool {
	argv := []string{"bash", hook, component}
	if exports := getenv(env, "HECATRON_EVAL_ENV"); exports != "" {
		argv = append([]string{"bash", "-c", `eval "${HECATRON_EVAL_ENV}" && unset HECATRON_EVAL_ENV && exec bash "$@"`, "bash"}, argv[1:]...)
	}
	cmd := r.jobCommand(ctx, argv)
	cmd.Dir, cmd.Env = dir, env
	return runCommand(cmd, out) == 0
}

// jobCommand is argv to run as a job: under the project's wrapper
// (config.json "wrapper"), when it has one.
func (r *invocation) jobCommand(ctx context.Context, argv []string) *exec.Cmd {
	argv = r.project.Wrap(argv)
	return exec.CommandContext(ctx, argv[0], argv[1:]...)
}

// runCommand runs a command with stdin from /dev/null and its output in
// out, and returns its exit status (1 when it couldn't start or was
// stopped by a signal).
func runCommand(cmd *exec.Cmd, out io.Writer) int {
	cmd.Stdout, cmd.Stderr = out, out
	stopped := runner.Supervise(cmd)
	err := cmd.Run()
	stopped()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit) && exit.ExitCode() > 0:
		return exit.ExitCode()
	case !errors.As(err, &exit):
		_, _ = fmt.Fprintln(out, "hecatron:", err)
	}
	return 1
}

// taskExec runs a project task's command with bash from the root, as
// run.sh does.
func (r *invocation) taskExec(command string) func(context.Context, io.Writer) runner.Outcome {
	return func(ctx context.Context, out io.Writer) runner.Outcome {
		cmd := r.jobCommand(ctx, []string{"bash", "-c", command})
		cmd.Dir, cmd.Env = r.root, r.environment()
		return runner.Outcome{ExitCode: runCommand(cmd, out)}
	}
}

// shellcheckExec is lint's shell tool: libexec/lint/shellcheck.sh.
func (r *invocation) shellcheckExec() func(context.Context, io.Writer) runner.Outcome {
	return func(ctx context.Context, out io.Writer) runner.Outcome {
		cmd := r.jobCommand(ctx, []string{"bash", r.homePath("libexec/lint/shellcheck.sh")})
		cmd.Dir, cmd.Env = r.root, r.environment()
		return runner.Outcome{ExitCode: runCommand(cmd, out)}
	}
}

// dependencyAvailable is helpers.sh's _dep_available: the language's (or
// tool's) command is on PATH, counting the language's own "path"
// directories; true when it names none.
func (r *invocation) dependencyAvailable(lang string) bool {
	dependency, err := r.project.Dependency(lang)
	if err != nil || dependency == "" {
		return err == nil
	}
	dirs, _ := r.project.StaticPath(lang)
	path := os.Getenv("PATH")
	for _, dir := range dirs {
		path = dir + string(os.PathListSeparator) + path
	}
	_, found := lookPath(dependency, path)
	return found
}

// lookPath finds an executable on a PATH value, as `command -v` does.
func lookPath(name, path string) (string, bool) {
	if strings.ContainsRune(name, '/') {
		return name, isExecutable(name)
	}
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			dir = "."
		}
		candidate := filepath.Join(dir, name)
		if isExecutable(candidate) {
			return candidate, true
		}
	}
	return "", false
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}
