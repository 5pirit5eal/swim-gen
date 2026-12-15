// Package config loads the BFF runtime configuration from environment variables.
package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

const (
	defaultPort        = "8080"
	defaultServiceName = "swim-gen-bff"
	defaultEnvironment = "production"
	defaultLogLevel    = "INFO"
)

// Config is the runtime configuration of the BFF.
type Config struct {
	// Port is the HTTP port the BFF listens on (PORT).
	Port string
	// BackendURL is the base URL of the Go backend (BACKEND_URL).
	BackendURL string
	// FrontendURL holds the allowed browser origin(s), comma separated (FRONTEND_URL).
	FrontendURL string
	// LogLevel is one of DEBUG, INFO, WARN, ERROR (LOG_LEVEL).
	LogLevel string
	// Environment is "production" unless ENVIRONMENT is set to something else.
	Environment string
	// GoogleCloudProject is used to build Cloud Logging trace links (GOOGLE_CLOUD_PROJECT).
	GoogleCloudProject string
	// ServiceName is the OpenTelemetry service name (OTEL_SERVICE_NAME).
	ServiceName string
	// SamplerArg is the trace sampling ratio in [0, 1] (OTEL_TRACES_SAMPLER_ARG).
	SamplerArg float64
}

// Load reads the configuration from the process environment.
func Load() Config {
	return Config{
		Port:               valueOr(os.Getenv("PORT"), defaultPort),
		BackendURL:         strings.TrimSuffix(os.Getenv("BACKEND_URL"), "/"),
		FrontendURL:        os.Getenv("FRONTEND_URL"),
		LogLevel:           valueOr(os.Getenv("LOG_LEVEL"), defaultLogLevel),
		Environment:        valueOr(os.Getenv("ENVIRONMENT"), defaultEnvironment),
		GoogleCloudProject: os.Getenv("GOOGLE_CLOUD_PROJECT"),
		ServiceName:        valueOr(os.Getenv("OTEL_SERVICE_NAME"), defaultServiceName),
		SamplerArg:         samplerArg(os.Getenv("OTEL_TRACES_SAMPLER_ARG")),
	}
}

// IsDevelopment reports whether service-to-service authentication must be skipped.
func (c Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// LoadEnvFile exports KEY=VALUE pairs from path into the process environment.
// Variables that are already set win, which keeps container and CI configuration
// authoritative over a checked-in file. A missing file is not an error.
func LoadEnvFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func samplerArg(raw string) float64 {
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 1.0
	}
	return min(1.0, max(0.0, value))
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
