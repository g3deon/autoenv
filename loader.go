package autoenv

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
)

type Loader struct {
	options options
}

func NewLoader(options ...Option) *Loader {
	opts := newOptions()
	opts.apply(options...)

	return &Loader{options: opts}
}

func (l *Loader) Load(i any) error {
	if l == nil {
		return nil
	}

	if i == nil {
		return ErrNilInput
	}

	if l.isVerbose() {
		l.options.logger.DebugF("loading struct %T", i)
	}

	l.loadEnvFiles()

	t := reflect.TypeOf(i)
	fields := l.getStructFields(t, "")
	return l.mapEnvValues(reflect.ValueOf(i), fields)
}

func (l *Loader) isVerbose() bool {
	if l == nil {
		return false
	}

	return l.options.verbose
}

func (l *Loader) isOnlyEnvTag() bool {
	if l == nil {
		return false
	}

	return l.options.onlyEnvTag
}

func (l *Loader) isIgnoring(field, parent string) bool {
	if l == nil {
		return false
	}

	target := joinParent(parent, field)
	target = strings.ToLower(target)
	parent = strings.ToLower(parent)

	return slices.ContainsFunc(l.options.ignores, func(ignore string) bool {
		return isFieldIgnored(target, parent, strings.ToLower(ignore))
	})
}

func (l *Loader) loadEnvFiles() {
	if !l.options.withFiles {
		return
	}

	for _, fileName := range l.options.filesPaths {
		if err := l.loadEnvFile(fileName); err != nil {
			l.options.logger.ErrorF("failed to load file: %s", err)
			return
		}

		if l.isVerbose() {
			l.options.logger.DebugF("loaded file: %s", fileName)
		}
	}
}

func (l *Loader) mapEnvValues(target reflect.Value, fields []fieldInfo) error {
	if target.Kind() == reflect.Ptr {
		target = target.Elem()
	}

	for _, fi := range fields {
		key := l.getEnvKey(fi.name)
		val, found := l.lookup(key, fi.path)
		if !found {
			val, found = fi.field.Tag.Lookup(defaultTag)
		}
		if !found || val == "" {
			if fi.field.Tag.Get(requiredTag) == "true" {
				return &FieldError{Variable: key, Key: joinPath(fi.path), Err: ErrMissing}
			}
			if !found {
				continue
			}
		}
		if options, ok := fi.field.Tag.Lookup(optionsTag); ok && !slices.Contains(strings.Split(options, ","), val) {
			return &FieldError{Variable: key, Key: joinPath(fi.path), Value: val, Err: ErrNotAnOption}
		}
		if val == "" {
			continue
		}

		fv := target.FieldByIndex(fi.field.Index)
		if !fv.CanSet() {
			continue
		}

		if err := l.setFieldValue(fv, val); err != nil {
			if IsUnsupportedKindError(err) {
				return err
			}
			return &FieldError{Variable: key, Key: joinPath(fi.path), Value: val, Err: errors.Join(ErrInvalidValue, err)}
		}

		if l.isVerbose() {
			l.options.logger.DebugF("loaded %s as %s (%s)", fi.name, key, fi.field.Type.String())
		}
	}

	return l.checkDocument(fields)
}

// lookup finds a field's value: its variable in the process environment, else among the
// variables, else its key in the document. An empty value counts as unset.
func (l *Loader) lookup(key string, path []string) (string, bool) {
	if key != "" {
		if val := os.Getenv(key); val != "" {
			return val, true
		}
		if val := l.options.variables[key]; val != "" {
			return val, true
		}
	}
	return l.documentValue(path)
}

// documentValue is a document key as a variable would carry it: a list joined by commas, anything
// else as written. A null, an empty list or a section counts as unset.
func (l *Loader) documentValue(path []string) (string, bool) {
	if path == nil || l.options.document == nil {
		return "", false
	}
	var node any = l.options.document
	for _, key := range path {
		section, ok := node.(map[string]any)
		if !ok {
			return "", false
		}
		if node, ok = section[key]; !ok {
			return "", false
		}
	}
	switch value := node.(type) {
	case nil, map[string]any:
		return "", false
	case []any:
		items := make([]string, 0, len(value))
		for _, item := range value {
			items = append(items, fmt.Sprint(item))
		}
		return strings.Join(items, ","), len(items) > 0
	default:
		val := fmt.Sprint(value)
		return val, val != ""
	}
}

// checkDocument refuses, with WithStrictDocument, a document key no field reads: neither a
// field's key nor a section holding one.
func (l *Loader) checkDocument(fields []fieldInfo) error {
	if !l.options.strictDocument || l.options.document == nil {
		return nil
	}
	known := map[string]bool{}
	for _, fi := range fields {
		for i := range fi.path {
			known[joinPath(fi.path[:i+1])] = true
		}
	}
	return unknownKeys(l.options.document, nil, known)
}

func unknownKeys(section map[string]any, path []string, known map[string]bool) error {
	keys := make([]string, 0, len(section))
	for key := range section {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		at := append(append([]string{}, path...), key)
		if !known[joinPath(at)] {
			return &FieldError{Key: joinPath(at), Err: ErrUnknownKey}
		}
		if nested, ok := section[key].(map[string]any); ok {
			if err := unknownKeys(nested, at, known); err != nil {
				return err
			}
		}
	}
	return nil
}

func joinPath(path []string) string { return strings.Join(path, fieldPathSeparator) }

func (l *Loader) getEnvKey(name string) string {
	if name == "" {
		return ""
	}
	if l.options.exactEnvTags {
		return name
	}
	if l.options.prefix == "" {
		return strings.ToUpper(toSnakeCase(name))
	}

	return strings.ToUpper(fmt.Sprintf("%s_%s", l.options.prefix, toSnakeCase(name)))
}
