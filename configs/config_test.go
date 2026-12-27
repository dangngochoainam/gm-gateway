package configs

import (
	"slices"
	"strings"
	"testing"
)

var requiredEnv = map[string]string{
	"GRPC_SERVICES__PRODUCT__HOST": "product.test",
	"GRPC_SERVICES__PRODUCT__PORT": "50050",
	"ALLOWED_ORIGINS":              "http://a.test,http://b.test",
}

func setRequiredEnv(t *testing.T) {
	t.Helper()
	for name, value := range requiredEnv {
		t.Setenv(name, value)
	}
}

func TestLoadConfigReportsEveryMissingKey(t *testing.T) {
	for name := range requiredEnv {
		t.Setenv(name, "") // an empty variable counts as unset
	}

	_, err := LoadConfig()
	if err == nil {
		t.Fatal("want an error")
	}
	for name := range requiredEnv {
		if !strings.Contains(err.Error(), name+": required") {
			t.Errorf("%s is not reported in:\n%v", name, err)
		}
	}
}

func TestLoadConfig(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"http://a.test", "http://b.test"}; !slices.Equal(cfg.AllowedOrigins, want) {
		t.Errorf("AllowedOrigins = %q, want %q", cfg.AllowedOrigins, want)
	}
}

func TestLoadConfigRejects(t *testing.T) {
	tests := []struct{ name, env, value string }{
		{"wildcard origin", "ALLOWED_ORIGINS", "*"},
		{"request timeout above write timeout", "SERVER__REQUEST_TIMEOUT", "31s"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv(tt.env, tt.value)

			if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), tt.env) {
				t.Errorf("err = %v, want %s rejected", err, tt.env)
			}
		})
	}
}
