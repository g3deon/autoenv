package autoenv

import "reflect"

// Variable is one setting as the environment carries it, and its key in the document.
type Variable struct {
	Name  string
	Value string
	Key   string
}

// Export turns the document WithDocument gives into the variables that give i the same settings,
// in i's field order, for a platform that takes variables only. It leaves out what the document
// does not set (an empty value counts as unset) and every field without a variable name, and,
// with WithStrictDocument, refuses a key no field reads. It reads no environment.
func (l *Loader) Export(i any) ([]Variable, error) {
	if l == nil {
		return nil, ErrNilLoader
	}
	if i == nil {
		return nil, ErrNilInput
	}
	fields := l.getStructFields(reflect.TypeOf(i), "")
	var vars []Variable
	for _, fi := range fields {
		key := l.getEnvKey(fi.name)
		if key == "" {
			continue
		}
		if val, found := l.documentValue(fi.path); found {
			vars = append(vars, Variable{Name: key, Value: val, Key: joinPath(fi.path)})
		}
	}
	return vars, l.checkDocument(fields)
}
