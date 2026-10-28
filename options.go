package autoenv

var defaultOptions = options{
	prefix:     "",
	logger:     &defaultLogger{},
	filesPaths: []string{".env", ".env.local"},
	ignores:    []string{},
	onlyEnvTag: false,
	withFiles:  false,
	verbose:    false,
}

type options struct {
	prefix string
	logger Logger

	filesPaths []string
	ignores    []string

	onlyEnvTag bool
	withFiles  bool
	verbose    bool

	exactEnvTags   bool
	variables      map[string]string
	document       map[string]any
	documentTag    string
	strictDocument bool
}

type Option func(*options)

func newOptions() options {
	return defaultOptions
}

func (o *options) apply(options ...Option) {
	for _, option := range options {
		option(o)
	}
}

func WithPaths(fileNames []string) Option {
	return func(o *options) {
		o.withFiles = true
		o.filesPaths = fileNames
	}
}

func WithPath(fileName string) Option {
	return func(o *options) {
		o.withFiles = true
		o.filesPaths = append(o.filesPaths, fileName)
	}
}

func WithPrefix(prefix string) Option {
	return func(o *options) {
		o.prefix = prefix
	}
}

func WithIgnores(ignores []string) Option {
	return func(o *options) {
		o.ignores = ignores
	}
}

func WithLogger(logger Logger) Option {
	return func(o *options) {
		o.logger = logger
	}
}

func WithOnlyEnvTag() Option {
	return func(o *options) {
		o.onlyEnvTag = true
	}
}

func WithVerbose() Option {
	return func(o *options) {
		o.verbose = true
	}
}

func WithFiles() Option {
	return func(o *options) {
		o.withFiles = true
	}
}

// WithExactEnvTags makes an env tag the variable's whole name: no prefix, no parent struct's name,
// no case conversion, so `env:"WEB_ORIGINS"` reads WEB_ORIGINS wherever the field is nested. A
// field without an env tag is then read from the document alone, if WithDocument names it.
func WithExactEnvTags() Option {
	return func(o *options) {
		o.exactEnvTags = true
	}
}

// WithVariables gives values by variable name below the process environment, such as a .env
// file's (ParseEnvFile), without setting them in the environment: a variable the process sets
// wins.
func WithVariables(variables map[string]string) Option {
	return func(o *options) {
		o.variables = variables
	}
}

// WithDocument gives values below the environment and the variables from a decoded document (a
// YAML or JSON file decoded into a map[string]any), by the struct tag named tag: a struct field's
// key nests its fields' keys, so `yaml:"http"` holding `yaml:"port"` reads http.port. A list is
// read as its items joined by commas.
func WithDocument(document map[string]any, tag string) Option {
	return func(o *options) {
		o.document = document
		o.documentTag = tag
	}
}

// WithStrictDocument refuses a key in the document that no field reads (ErrUnknownKey), so a typo
// in a file fails instead of being ignored.
func WithStrictDocument() Option {
	return func(o *options) {
		o.strictDocument = true
	}
}
