package config

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultPort         = "8080"
	defaultDBPath       = "./db/main.db"
	defaultJWTExpiresIn = "24h"
	minJWTSecretLength  = 32
)

// Env holds every setting read from the environment.
type Env struct {
	Port               string
	DBPath             string
	JWTSecret          []byte
	JWTExpiresIn       time.Duration
	CORSAllowedOrigins []string
}

// LoadEnv builds an Env from getenv (usually os.Getenv), applying defaults
// and failing with the name of the first missing or invalid variable.
func LoadEnv(getenv func(string) string) (*Env, error) {
	get := func(key string) string { return strings.TrimSpace(getenv(key)) }

	port := valueOrDefault(get("PORT"), defaultPort)
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("invalid env var PORT: %q is not a valid port", port)
	}

	secret := get("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("missing required env var: JWT_SECRET")
	}
	if len(secret) < minJWTSecretLength {
		return nil, fmt.Errorf("invalid env var JWT_SECRET: must have at least %d characters", minJWTSecretLength)
	}

	rawExpires := valueOrDefault(get("JWT_EXPIRES_IN"), defaultJWTExpiresIn)
	expires, err := time.ParseDuration(rawExpires)
	if err != nil || expires <= 0 {
		return nil, fmt.Errorf("invalid env var JWT_EXPIRES_IN: %q is not a positive duration", rawExpires)
	}

	rawOrigins := get("CORS_ALLOWED_ORIGINS")
	if rawOrigins == "" {
		return nil, errors.New("missing required env var: CORS_ALLOWED_ORIGINS")
	}
	origins, err := ParseOrigins(rawOrigins)
	if err != nil {
		return nil, fmt.Errorf("invalid env var CORS_ALLOWED_ORIGINS: %w", err)
	}

	return &Env{
		Port:               port,
		DBPath:             valueOrDefault(get("DB_PATH"), defaultDBPath),
		JWTSecret:          []byte(secret),
		JWTExpiresIn:       expires,
		CORSAllowedOrigins: origins,
	}, nil
}

// ParseOrigins splits a comma separated list of origins, trims spaces and
// validates each one, so that cors.New never panics.
func ParseOrigins(raw string) ([]string, error) {
	var origins []string
	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(part)
		if origin == "" {
			continue
		}
		if err := validateOrigin(origin); err != nil {
			return nil, err
		}
		origins = append(origins, origin)
	}
	if len(origins) == 0 {
		return nil, errors.New("at least one origin is required")
	}
	return origins, nil
}

func validateOrigin(origin string) error {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return fmt.Errorf("%q is not a valid origin (expected scheme://host[:port])", origin)
	}
	return nil
}

func valueOrDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
