package project

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// Severities are the audit severities, most severe first.
var Severities = []string{"critical", "high", "moderate", "low"}

// ConfigProblems is what's wrong with config.json's "audit", "lint" and
// "format" sections, for hecatron check: audit.py's config_problems and
// project.py's lint_config_problems and format_config_problems, message for
// message. The "ci" section's are CISettings'.
func (p *Project) ConfigProblems() ([]string, error) {
	problems, err := p.auditProblems()
	if err != nil {
		return nil, err
	}
	problems = append(problems, p.lintProblems()...)
	return append(problems, p.formatProblems()...), nil
}

// FormatExclude is project.py's format_exclude: the paths the format check
// and `hecatron format` leave alone (config.json's "format": {"exclude":
// [...]}), relative to the project root, a trailing "/" meaning everything
// below.
func (p *Project) FormatExclude() []string {
	section, _ := p.config.Values["format"].(*Object)
	if section == nil {
		return nil
	}
	paths, _ := section.Values["exclude"].([]any)
	var found []string
	for _, path := range paths {
		if text, ok := path.(string); ok {
			found = append(found, text)
		}
	}
	return found
}

func (p *Project) formatProblems() []string {
	section, present := p.config.Get("format")
	if !present || section == nil {
		return nil
	}
	object, ok := section.(*Object)
	if !ok {
		return []string{`"format" must be an object`}
	}
	paths, present := object.Get("exclude")
	if !present {
		return nil
	}
	list, ok := paths.([]any)
	valid := ok
	for _, path := range list {
		if text, isText := path.(string); !isText || text == "" {
			valid = false
		}
	}
	if !valid {
		return []string{`format.exclude must be a list of paths relative to the project root (["tests/fixtures/"])`}
	}
	return nil
}

// DefaultTimeoutMinutes is project.py's DEFAULT_TIMEOUT_MINUTES: the time
// limit `hecatron workflows` gives each generated CI job that sets none.
const DefaultTimeoutMinutes = "60"

// Timeout is config.json's "timeout": the time limit for every job of `hct
// test` and the other run commands, as --timeout takes it (90s, 30m, 0 for
// none), "" for none. Only the Go core reads it; the run commands parse it,
// and refuse a value they can't.
func (p *Project) Timeout() (string, error) {
	value, present := p.config.Get("timeout")
	if !present {
		return "", nil
	}
	text, ok := value.(string)
	if !ok {
		return "", &Error{`config.json "timeout" must be a string such as "90s", "30m" or "0"`}
	}
	return text, nil
}

// ciMinutes is project.py's _minutes: a JSON whole number, 1 or more. It's
// kept as written, since Python's int has no size limit.
func ciMinutes(value any) (string, bool) {
	number, ok := value.(json.Number)
	if !ok {
		return "", false
	}
	text := string(number)
	if text == "" || strings.Trim(text, "0123456789") != "" || strings.Trim(text, "0") == "" {
		return "", false
	}
	return text, true
}

// CITimeoutMinutes is project.py's ci_timeout_minutes: a language's CI job
// time limit, from config.json's "ci": {"languages": {lang: N}}, else
// "ci": {"timeoutMinutes": N}, else 60, passing over a value that isn't a
// whole number of minutes.
func (p *Project) CITimeoutMinutes(lang string) string {
	ci, _ := p.config.Values["ci"].(*Object)
	languages := (*Object)(nil)
	if value, _ := ci.Get("languages"); value != nil {
		languages, _ = value.(*Object)
	}
	language, _ := languages.Get(lang)
	project, _ := ci.Get("timeoutMinutes")
	for _, value := range []any{language, project} {
		if minutes, ok := ciMinutes(value); ok {
			return minutes
		}
	}
	return DefaultTimeoutMinutes
}

func (p *Project) lintProblems() []string {
	lint, _ := p.config.Get("lint")
	if lint == nil {
		return nil
	}
	object, ok := lint.(*Object)
	if !ok {
		return []string{`"lint" must be an object`}
	}
	setting, present := object.Get("format")
	if _, isBool := setting.(bool); isBool || !present {
		return nil
	}
	if languages, isObject := setting.(*Object); isObject {
		allBool := true
		for _, key := range languages.Keys {
			if _, isBool := languages.Values[key].(bool); !isBool {
				allBool = false
			}
		}
		if allBool {
			return nil
		}
	}
	return []string{`lint.format must be true, false, or an object of languages to true or false ({"haskell": false})`}
}

// LintChecksFormat reports whether `hecatron lint` runs a language's format
// check: config.json's "lint": {"format": ...} is true (the default), false,
// or per language ({"haskell": false}, the rest true).
func (p *Project) LintChecksFormat(lang string) bool {
	setting := any(true)
	if lint, ok := p.config.Values["lint"].(*Object); ok {
		if value, present := lint.Get("format"); present {
			setting = value
		}
	}
	if languages, ok := setting.(*Object); ok {
		setting = true
		if value, present := languages.Get(lang); present {
			setting = value
		}
	}
	return setting != false
}

func (p *Project) auditProblems() ([]string, error) {
	audit, _ := p.config.Get("audit")
	if audit == nil {
		return nil, nil
	}
	object, ok := audit.(*Object)
	if !ok {
		return []string{`"audit" must be an object`}, nil
	}
	var problems []string
	ignore, _ := object.Get("ignore")
	var entries []any
	if truthy(ignore) {
		if entries, ok = ignore.([]any); !ok {
			return nil, unsupported("audit.ignore is not a list")
		}
	}
	for index, raw := range entries {
		entry, isObject := raw.(*Object)
		id, _ := entry.Get("id")
		if !isObject || !truthy(id) {
			problems = append(problems, fmt.Sprintf(`audit.ignore[%d] needs an "id"`, index))
			continue
		}
		idText, err := pyStr(id)
		if err != nil {
			return nil, err
		}
		where := "audit.ignore " + idText
		if reason, ok := entry.Get("reason"); !ok || isBlankString(reason) {
			problems = append(problems, where+` needs a "reason"`)
		}
		if until, _ := entry.Get("until"); !isISODate(until) {
			problems = append(problems, where+` needs an "until" date (YYYY-MM-DD)`)
		}
	}
	if failOn, ok := object.Get("failOn"); ok && failOn != nil && !isSeverity(failOn) {
		problems = append(problems, "audit.failOn must be one of "+strings.Join(Severities, ", "))
	}
	return problems, nil
}

// isBlankString is Python's `not str(value).strip()`: only a string can be
// blank; str() of anything else ("None", "0", "[]") never is.
func isBlankString(value any) bool {
	s, ok := value.(string)
	return ok && pyStrip(s) == ""
}

// isISODate is Python's re.match(r"^\d{4}-\d{2}-\d{2}$", str(value)): \d is
// any Unicode digit, and $ also matches before a final newline.
func isISODate(value any) bool {
	s, ok := value.(string)
	if !ok {
		return false
	}
	runes := []rune(strings.TrimSuffix(s, "\n"))
	if len(runes) != 10 {
		return false
	}
	for i, r := range runes {
		if i == 4 || i == 7 {
			if r != '-' {
				return false
			}
		} else if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func isSeverity(value any) bool {
	s, ok := value.(string)
	if !ok {
		return false
	}
	for _, severity := range Severities {
		if s == severity {
			return true
		}
	}
	return false
}
