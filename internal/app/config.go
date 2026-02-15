package app

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// Environment constants
const (
	EnvironmentProduction  = "production"
	EnvironmentTest        = "test"
	EnvironmentDevelopment = "development"
)

// Environment Variable Keys
const (
	EnvAppEnv  = "APP_ENV"
	EnvAppMode = "APP_MODE"

	// HTTP
	EnvPort                 = "PORT"
	EnvCORSAllowedOrigins   = "CORS_ALLOWED_ORIGINS"
	EnvCORSAllowedMethods   = "CORS_ALLOWED_METHODS"
	EnvCORSAllowedHeaders   = "CORS_ALLOWED_HEADERS"
	EnvCORSAllowCredentials = "CORS_ALLOW_CREDENTIALS"

	// Database
	EnvDatabaseURI  = "DATABASE_URI"
	EnvDatabaseName = "DATABASE_NAME"

	// Auth (JWT)
	EnvJWTSecret   = "JWT_SECRET"
	EnvJWTIssuer   = "JWT_ISSUER"
	EnvJWTAudience = "JWT_AUDIENCE"

	// Logger
	EnvLogLevel  = "LOG_LEVEL"
	EnvLogFormat = "LOG_FORMAT"
)

// Default Values
const (
	DefaultHTTPPort     = "8081" // Changed to 8081 to avoid conflict with Auth API
	DefaultAppMode      = gin.ReleaseMode
	DefaultDatabaseURI  = "mongodb://localhost:27017/auth"
	DefaultDatabaseName = "auth" // Sharing the same DB as Auth API
	DefaultJWTIssuer    = "auth-api"
	DefaultJWTAudience  = "auth-audience"

	// Logger Defaults
	DefaultLogLevel  = "info"
	DefaultLogFormat = "json"

	// CORS Defaults
	DefaultCORSOrigins = "*"
	DefaultCORSMethods = "GET,POST,PUT,PATCH,DELETE,OPTIONS"
	DefaultCORSHeaders = "Authorization,Content-Type,Accept,Origin"
)

// Environment Files
const (
	FileEnvProduction  = ".env"
	FileEnvTest        = ".env.test"
	FileEnvDevelopment = ".env.development"
)

// Config holds the application configuration.
type Config struct {
	Environment string
	HTTP        HTTPConfig
	Database    DatabaseConfig
	Logger      LoggerConfig
	Auth        AuthConfig
}

// HTTPConfig holds HTTP server settings.
type HTTPConfig struct {
	Port             string
	AppMode          string
	AllowedOrigins   string
	AllowedMethods   string
	AllowedHeaders   string
	AllowCredentials bool
}

// DatabaseConfig holds database connection settings.
type DatabaseConfig struct {
	URI  string
	Name string
}

// LoggerConfig holds logger settings.
type LoggerConfig struct {
	Level  string
	Format string
}

// AuthConfig holds authentication settings.
type AuthConfig struct {
	JWTSecret   string
	JWTIssuer   string
	JWTAudience string
}

var cachedConfig struct {
	once sync.Once
	cfg  Config
	err  error
}

// Load initializes and returns the application configuration.
// It ensures the configuration is loaded only once.
func Load() (Config, error) {
	cachedConfig.once.Do(func() {
		envName := resolveEnvironment()
		if err := applyEnvironment(envName); err != nil {
			cachedConfig.err = err
			return
		}

		cachedConfig.cfg = Config{
			Environment: envName,
			HTTP:        loadHTTPConfig(),
			Database:    loadDatabaseConfig(),
			Logger:      loadLoggerConfig(),
			Auth:        loadAuthConfig(),
		}

		logConfig(cachedConfig.cfg)
	})

	return cachedConfig.cfg, cachedConfig.err
}

func loadHTTPConfig() HTTPConfig {
	return HTTPConfig{
		Port:             lookupEnv(EnvPort, DefaultHTTPPort),
		AppMode:          lookupEnv(EnvAppMode, DefaultAppMode),
		AllowedOrigins:   lookupEnv(EnvCORSAllowedOrigins, DefaultCORSOrigins),
		AllowedMethods:   lookupEnv(EnvCORSAllowedMethods, DefaultCORSMethods),
		AllowedHeaders:   lookupEnv(EnvCORSAllowedHeaders, DefaultCORSHeaders),
		AllowCredentials: lookupEnvBool(EnvCORSAllowCredentials, false),
	}
}

func loadDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		URI:  lookupEnv(EnvDatabaseURI, DefaultDatabaseURI),
		Name: lookupEnv(EnvDatabaseName, DefaultDatabaseName),
	}
}

func loadLoggerConfig() LoggerConfig {
	return LoggerConfig{
		Level:  lookupEnv(EnvLogLevel, DefaultLogLevel),
		Format: lookupEnv(EnvLogFormat, DefaultLogFormat),
	}
}

func loadAuthConfig() AuthConfig {
	return AuthConfig{
		JWTSecret:   lookupEnv(EnvJWTSecret, ""),
		JWTIssuer:   lookupEnv(EnvJWTIssuer, DefaultJWTIssuer),
		JWTAudience: lookupEnv(EnvJWTAudience, DefaultJWTAudience),
	}
}

func logConfig(cfg Config) {
	log.Printf(
		"config: environment=%s gin_mode=%s port=%s mongo_uri=%s mongo_database=%s",
		cfg.Environment,
		cfg.HTTP.AppMode,
		cfg.HTTP.Port,
		cfg.Database.URI,
		cfg.Database.Name,
	)
}

// resolveEnvironment determines the current environment mode.
func resolveEnvironment() string {
	if env := strings.TrimSpace(os.Getenv(EnvAppEnv)); env != "" {
		return env
	}

	// Try reading from specific env files without loading them yet
	for _, file := range []string{FileEnvDevelopment, FileEnvTest, FileEnvProduction} {
		if env := readEnvKey(file, EnvAppEnv); env != "" {
			return env
		}
	}

	return EnvironmentDevelopment
}

// applyEnvironment loads the appropriate .env file based on the environment.
func applyEnvironment(env string) error {
	if env == "" {
		env = EnvironmentProduction
	}

	filename := getEnvFilename(env)
	if err := loadEnvFile(filename); err != nil {
		return err
	}

	// Ensure APP_ENV is set in the actual environment if not already
	if current := strings.TrimSpace(os.Getenv(EnvAppEnv)); current == "" {
		if err := os.Setenv(EnvAppEnv, env); err != nil {
			log.Printf("warning: failed to set environment variable %s: %v", EnvAppEnv, err)
			return err
		}
	}

	return nil
}

func getEnvFilename(env string) string {
	switch strings.ToLower(env) {
	case EnvironmentProduction:
		return FileEnvProduction
	case EnvironmentTest:
		return FileEnvTest
	default:
		return FileEnvDevelopment
	}
}

// loadEnvFile loads a .env file if it exists and is a valid file.
func loadEnvFile(path string) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat %s: %w", path, err)
	}

	if info.IsDir() {
		return fmt.Errorf("env file %s is a directory", path)
	}

	if err := godotenv.Load(path); err != nil {
		return fmt.Errorf("loading %s: %w", path, err)
	}

	return nil
}

// readEnvKey reads a value from a .env file without loading the whole file into the environment.
func readEnvKey(file, key string) string {
	values, err := godotenv.Read(file)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(values[key])
}

// --- Helper Functions ---

func lookupEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func lookupEnvBool(key string, fallback bool) bool {
	val := lookupEnv(key, "")
	if val == "" {
		return fallback
	}
	return parseBool(val)
}

func parseBool(value string) bool {
	value = strings.TrimSpace(strings.ToLower(value))
	switch value {
	case "1", "true", "t", "yes", "y", "on":
		return true
	default:
		return false
	}
}
