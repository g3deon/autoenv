package autoenv

import (
	"errors"
	"strings"
	"testing"
	"time"
)

type explicitConfig struct {
	Stage string `env:"EXPLICIT_STAGE" required:"true" options:"dev,prod"`
	HTTP  struct {
		Port    int           `env:"EXPLICIT_PORT" yaml:"port" default:"8080"`
		Origins []string      `env:"EXPLICIT_ORIGINS" yaml:"origins"`
		Timeout time.Duration `env:"EXPLICIT_TIMEOUT" yaml:"timeout" default:"15s"`
		Name    string
	} `yaml:"http"`
	Broker struct {
		Kind string `env:"EXPLICIT_BROKER" yaml:"kind" default:"memory" options:"memory,rabbitmq"`
		URL  string `env:"EXPLICIT_BROKER_URL"`
	} `yaml:"broker"`
	Since time.Time `env:"EXPLICIT_SINCE"`
}

var explicitDocument = map[string]any{
	"http":   map[string]any{"port": 9090, "origins": []any{"https://a.example", "https://b.example"}},
	"broker": map[string]any{"kind": "rabbitmq"},
}

func TestExactEnvTags_Layers(t *testing.T) {
	t.Setenv("EXPLICIT_STAGE", "dev")
	t.Setenv("EXPLICIT_PORT", "")
	t.Setenv("EXPLICIT_TIMEOUT", "2s")
	t.Setenv("EXPLICIT_SINCE", "2026-10-28T12:00:00Z")

	var cfg explicitConfig
	err := NewLoader(
		WithExactEnvTags(),
		WithVariables(map[string]string{"EXPLICIT_PORT": "7070", "EXPLICIT_BROKER_URL": "amqp://secret", "EXPLICIT_TIMEOUT": "9s"}),
		WithDocument(explicitDocument, "yaml"),
		WithStrictDocument(),
	).Load(&cfg)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTP.Port != 7070 {
		t.Errorf("Port = %d, want 7070: the variables win over the document", cfg.HTTP.Port)
	}
	if cfg.HTTP.Timeout != 2*time.Second {
		t.Errorf("Timeout = %v, want 2s: the environment wins over the variables", cfg.HTTP.Timeout)
	}
	if len(cfg.HTTP.Origins) != 2 || cfg.Broker.Kind != "rabbitmq" || cfg.Broker.URL != "amqp://secret" {
		t.Errorf("HTTP %+v, Broker %+v", cfg.HTTP, cfg.Broker)
	}
	if cfg.HTTP.Name != "" {
		t.Errorf("Name = %q: a field without an env tag or a key is not read", cfg.HTTP.Name)
	}
	if !cfg.Since.Equal(time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("Since = %v, want the time", cfg.Since)
	}
}

func TestExactEnvTags_Defaults(t *testing.T) {
	t.Setenv("EXPLICIT_STAGE", "prod")
	var cfg explicitConfig
	if err := NewLoader(WithExactEnvTags()).Load(&cfg); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTP.Port != 8080 || cfg.HTTP.Timeout != 15*time.Second || cfg.Broker.Kind != "memory" {
		t.Errorf("defaults = %+v, %+v", cfg.HTTP, cfg.Broker)
	}
}

func TestExactEnvTags_Refusals(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		document map[string]any
		want     error
		wantName string
	}{
		{name: "required missing", env: map[string]string{"EXPLICIT_STAGE": ""}, want: ErrMissing, wantName: "EXPLICIT_STAGE"},
		{name: "not an option", env: map[string]string{"EXPLICIT_STAGE": "staging"}, want: ErrNotAnOption, wantName: "EXPLICIT_STAGE"},
		{name: "invalid value", env: map[string]string{"EXPLICIT_STAGE": "dev", "EXPLICIT_PORT": "eighty"}, want: ErrInvalidValue, wantName: "EXPLICIT_PORT"},
		{name: "unknown key", env: map[string]string{"EXPLICIT_STAGE": "dev"}, document: map[string]any{"http": map[string]any{"prot": 1}}, want: ErrUnknownKey, wantName: "http.prot"},
		{name: "a secret in the document", env: map[string]string{"EXPLICIT_STAGE": "dev"}, document: map[string]any{"broker": map[string]any{"url": "amqp://leak"}}, want: ErrUnknownKey, wantName: "broker.url"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("EXPLICIT_PORT", "")
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			var cfg explicitConfig
			err := NewLoader(WithExactEnvTags(), WithDocument(tt.document, "yaml"), WithStrictDocument()).Load(&cfg)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Load = %v, want %v", err, tt.want)
			}
			if !strings.Contains(err.Error(), tt.wantName) {
				t.Errorf("Load = %v, want it to name %s", err, tt.wantName)
			}
		})
	}
}

func TestExport(t *testing.T) {
	vars, err := NewLoader(WithExactEnvTags(), WithDocument(explicitDocument, "yaml"), WithStrictDocument()).Export(&explicitConfig{})
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	want := []Variable{
		{Name: "EXPLICIT_PORT", Value: "9090", Key: "http.port"},
		{Name: "EXPLICIT_ORIGINS", Value: "https://a.example,https://b.example", Key: "http.origins"},
		{Name: "EXPLICIT_BROKER", Value: "rabbitmq", Key: "broker.kind"},
	}
	if len(vars) != len(want) {
		t.Fatalf("Export = %+v, want %+v", vars, want)
	}
	for i := range want {
		if vars[i] != want[i] {
			t.Errorf("Export[%d] = %+v, want %+v", i, vars[i], want[i])
		}
	}
}

func TestParseEnvFile(t *testing.T) {
	vars, err := ParseEnvFile(strings.NewReader("# comment\nexport A=1\nB = 'two words' # note\nC=\"x#y\"\nnot a variable\n"))
	if err != nil {
		t.Fatal(err)
	}
	if vars["A"] != "1" || vars["B"] != "two words" || vars["C"] != "x#y" || len(vars) != 3 {
		t.Errorf("ParseEnvFile = %v", vars)
	}
}

// Without the new options, a nested env tag keeps the parent's name, as before.
func TestNestedNamesUnchanged(t *testing.T) {
	t.Setenv("HTTP_HTTP_PORT", "9091")
	var cfg struct {
		HTTP struct {
			Port int `env:"HTTP_PORT"`
		}
	}
	if err := NewLoader().Load(&cfg); err != nil || cfg.HTTP.Port != 9091 {
		t.Errorf("Load = %v, port %d; want 9091 from HTTP_HTTP_PORT", err, cfg.HTTP.Port)
	}
}
