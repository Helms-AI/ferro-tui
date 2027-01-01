package mod

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	sourceLimit                = 16 << 10
	formVersion                = 1
	formMaxFields              = 12
	formMaxOptions             = 64
	formMaxTemplateBytes       = 8 << 10
	formMaxReviewQuestionBytes = 240
	fieldText                  = "text"
	fieldToggle                = "toggle"
	fieldSelect                = "select"
	formRender                 = "render"
)

var (
	validID     = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,47}$`)
	validDigest = regexp.MustCompile(`^[a-f0-9]{64}$`)
	slot        = regexp.MustCompile(`\{[a-z][a-z0-9_-]{0,47}\}`)
)

// Decode known contracts only. A typo in a permission-sensitive property
// must surface as an error, never disappear into an extension map.
func decode[T Manifest | registry | profile | plugin | dashboardTemplateSet | dashboardTemplatePack](src []byte, into *T) error {
	if !utf8.Valid(src) {
		return errors.New("expected UTF-8 JSON")
	}
	d := json.NewDecoder(bytes.NewReader(src))
	d.DisallowUnknownFields()
	err := d.Decode(into)
	if err == nil {
		if d.Decode(new(json.RawMessage)) != io.EOF {
			err = errors.New("unexpected content after object")
		} else {
			d = json.NewDecoder(bytes.NewReader(src))
			if err = uniqueKeys(d); err == nil {
				return nil
			}
		}
	}
	return locateJSONError(src, d.InputOffset(), err)
}

func locateJSONError(src []byte, offset int64, err error) error {
	hint, exact := "Check JSON", false
	var syntax *json.SyntaxError
	var wrongType *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		offset = syntax.Offset - 1
		exact = syntax.Offset > 0
	case errors.As(err, &wrongType):
		offset = wrongType.Offset - 1
		hint, exact = "Wrong type", wrongType.Offset > 0
	case err == io.ErrUnexpectedEOF:
		offset = int64(len(src))
		hint, exact = "Missing value", true
	case err == io.EOF:
		hint = "Missing value"
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		hint = "Unknown field"
	case strings.HasPrefix(err.Error(), "duplicate property "):
		hint = "Duplicate field"
	case err.Error() == "unexpected content after object":
		hint = "Extra content"
	}
	offset = min(int64(len(src)), max(0, offset))
	line := 1 + bytes.Count(src[:offset], []byte("\n"))
	return &JSONLocationError{Line: line, Offset: int(offset), cause: err, hint: hint, exact: exact}
}

func safe(v string, limit int) bool {
	return len(v) <= limit && utf8.ValidString(v) && strings.IndexFunc(v, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) < 0
}
func label(v string) bool { return strings.TrimSpace(v) != "" && safe(v, 80) }
func body(v string, limit int) bool {
	return len(v) <= limit && safe(strings.NewReplacer("\n", "", "\t", "").Replace(v), limit)
}

func (f Field) Initial() string {
	if f.Default != "" {
		return f.Default
	}
	if f.Kind == fieldSelect && len(f.Options) > 0 {
		return f.Options[0]
	}
	if f.Kind == fieldToggle {
		return "false"
	}
	return ""
}
func (f Field) allows(value string) bool {
	switch f.Kind {
	case fieldText:
		return safe(value, 2048)
	case fieldToggle:
		return value == "true" || value == "false"
	case fieldSelect:
		return slices.Contains(f.Options, value)
	}
	return false
}

func (f Field) valid() bool {
	if !validID.MatchString(f.ID) || !label(f.Label) || !f.allows(f.Initial()) {
		return false
	}
	if f.Kind != fieldSelect {
		return len(f.Options) == 0
	}
	if len(f.Options) == 0 || len(f.Options) > formMaxOptions {
		return false
	}
	for i, v := range f.Options {
		if !label(v) || slices.Contains(f.Options[:i], v) {
			return false
		}
	}
	return true
}

func validateSlots(text string, fields []Field) error {
	for _, s := range slot.FindAllString(text, -1) {
		if !slices.ContainsFunc(fields, func(f Field) bool { return f.ID == s[1:len(s)-1] }) {
			return fmt.Errorf("unknown field %s", s)
		}
	}
	return nil
}

func (cmd Command) validate(m Manifest) error {
	if !validID.MatchString(cmd.ID) || !label(cmd.Label) {
		return errors.New("invalid command ID or label")
	}
	if cmd.Action != "exec" && (cmd.Program != "" || len(cmd.Args) != 0 || cmd.SHA256 != "") {
		return errors.New("only exec accepts program, args or sha256")
	}
	switch cmd.Action {
	case formRender:
		if strings.TrimSpace(m.Template) == "" {
			return errors.New("render requires a template")
		}
	case "exec":
		if !filepath.IsLocal(cmd.Program) || cmd.Program == "." || filepath.Clean(cmd.Program) != cmd.Program || !safe(cmd.Program, 512) || !validDigest.MatchString(cmd.SHA256) || len(cmd.Args) > 64 {
			return errors.New("exec needs a local program and SHA-256 digest")
		}
		for _, arg := range cmd.Args {
			if !safe(arg, 2048) {
				return errors.New("invalid argument")
			}
			if err := validateSlots(arg, m.Fields); err != nil {
				return err
			}
		}
	case "check", "test", "build", "version", "analyze", "audit", "governance", "brief", "recall", "agents", "ready", "transport", "contrast", "design", "desktop", "capture", "ocr", "usage":
		// Labels and permission policy for public actions are resolved by the host.
	default:
		return fmt.Errorf("unknown action for %s", cmd.ID)
	}
	return nil
}

func renderOnlyForm(m Manifest) bool {
	return m.SchemaVersion == formVersion && len(m.Fields) != 0 && len(m.Commands) == 1 && m.Commands[0].Action == formRender
}

// Validate checks a form or dashboard manifest without touching the filesystem.
func Validate(m Manifest) error {
	if m.SchemaVersion != formVersion && m.SchemaVersion != dashboardVersion {
		return errors.New("expected schema_version 1 or 2")
	}
	if q := m.ReviewQuestion; q != "" {
		if !renderOnlyForm(m) {
			return errors.New("review_question requires a render-only workflow")
		}
		if !safe(q, formMaxReviewQuestionBytes) || strings.TrimSpace(q) != q || strings.ContainsAny(q, "{}\u2028\u2029") {
			return fmt.Errorf("review_question must be one line of up to %d bytes without braces or outer whitespace", formMaxReviewQuestionBytes)
		}
		// Only a person editing the staged request can add file references.
		for word := range strings.FieldsSeq(q) {
			if strings.HasPrefix(word, "@") && !strings.HasPrefix(word, "@@") {
				return errors.New("Add file mentions in the agent editor instead of the review question")
			}
		}
	}
	if m.OpenKey != "" && (!m.OpenKey.Valid() || m.SchemaVersion == formVersion && !renderOnlyForm(m)) {
		return errors.New("open_key requires one digit 1–9 on a dashboard or render-only workflow")
	}
	if !validID.MatchString(m.ID) {
		return errors.New("ID must start with a lowercase letter and use up to 48 letters, digits, - or _")
	}
	if !label(m.Name) || !label(m.Menu) || !safe(m.Title, 80) || !safe(m.Submit, 80) || !safe(m.Before, 120) || !safe(m.After, 120) || m.Before != "" && m.After != "" {
		return errors.New("invalid name, menu or placement")
	}
	if m.SchemaVersion == dashboardVersion {
		return validateDashboard(m)
	}
	if m.View != nil {
		return errors.New("view requires schema_version 2")
	}
	if len(m.Fields) > formMaxFields || len(m.Commands) == 0 || len(m.Commands) > 12 || !body(m.Template, formMaxTemplateBytes) {
		return fmt.Errorf("use at most %d fields, 1–12 commands and an %d KiB template", formMaxFields, formMaxTemplateBytes/1024)
	}
	for i, f := range m.Fields {
		if !f.valid() || slices.ContainsFunc(m.Fields[:i], func(prev Field) bool { return prev.ID == f.ID }) {
			return fmt.Errorf("invalid or duplicate field %d", i+1)
		}
	}
	if err := validateSlots(m.Template, m.Fields); err != nil {
		return err
	}
	for i, cmd := range m.Commands {
		if err := cmd.validate(m); err != nil {
			return fmt.Errorf("command %d · %w", i+1, err)
		}
		if slices.ContainsFunc(m.Commands[:i], func(prev Command) bool { return prev.ID == cmd.ID }) {
			return fmt.Errorf("duplicate command %s", cmd.ID)
		}
	}
	return nil
}

func parseManifest(src string) (Manifest, error) {
	var m Manifest
	if len(src) > sourceLimit {
		return m, errors.New("manifest exceeds 16 KiB")
	}
	if err := decode([]byte(src), &m); err != nil {
		return m, err
	}
	return m, Validate(m)
}

// encoding/json merges repeated keys, including names that differ only
// in case. Reject such ambiguous inputs, even inside nested commands.
func uniqueKeys(d *json.Decoder) error {
	token, err := d.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') && token != json.Delim('[') {
		return nil
	}
	seen := map[string]bool{}
	for d.More() {
		if token == json.Delim('{') {
			key, err := d.Token()
			if err != nil {
				return err
			}
			s, ok := key.(string)
			if !ok {
				return errors.New("expected a property name")
			}
			s = strings.ToLower(s)
			if seen[s] {
				return fmt.Errorf("duplicate property %q", s)
			}
			seen[s] = true
		}
		if err := uniqueKeys(d); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}
