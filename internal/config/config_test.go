package config

import (
	"testing"
)

func TestLoadReturnsConfigFromEnvironment(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "guild_server")
	t.Setenv("DB_USER", "guild_app")
	t.Setenv("DB_PASSWORD", "test-password")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	want := Config{
		DBHost:     "localhost",
		DBPort:     5432,
		DBName:     "guild_server",
		DBUser:     "guild_app",
		DBPassword: "test-password",
	}

	if got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestDBPortBoundariesAndInvalidValues(t *testing.T) {
	dbPortTests := []struct {
		testName  string
		port      string
		wantError bool
	}{
		{testName: "valid 4 digit port", port: "5432", wantError: false},
		{testName: "valid single digit port", port: "1", wantError: false},
		{testName: "valid 5 digit port", port: "65535", wantError: false},
		{testName: "invalid zero value port", port: "0", wantError: true},
		{testName: "invalid negative digit port", port: "-1", wantError: true},
		{testName: "invalid port out of max range", port: "65536", wantError: true},
		{testName: "invalid ascii character port", port: "abc", wantError: true},
		{testName: "invalid empty port", port: "", wantError: true},
	}

	for _, tt := range dbPortTests {
		t.Run(tt.testName, func(t *testing.T) {
			t.Setenv("DB_HOST", "localhost")
			t.Setenv("DB_PORT", tt.port)
			t.Setenv("DB_NAME", "guild_server")
			t.Setenv("DB_USER", "guild_app")
			t.Setenv("DB_PASSWORD", "test-password")

			_, err := Load()

			if (err != nil) != tt.wantError {
				t.Fatalf("Load() error = %v, wantError = %t", err, tt.wantError)
			}
		})
	}
}

func TestLoadReturnsErrorWhenDBHostIsMissing(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "guild_server")
	t.Setenv("DB_USER", "guild_app")
	t.Setenv("DB_PASSWORD", "test-password")

	_, err := Load()

	if err == nil {
		t.Fatalf("Load() returned no error, want error when DB_HOST is missing")
	}
}

func TestLoadReturnsErrorWhenDBNameIsMissing(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_USER", "guild_app")
	t.Setenv("DB_PASSWORD", "test-password")

	_, err := Load()

	if err == nil {
		t.Fatalf("Load() returned no error, want error when DB_NAME is missing")
	}
}

func TestLoadReturnsErrorWhenDBUserIsMissing(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "guild_server")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "test-password")

	_, err := Load()

	if err == nil {
		t.Fatal("Load() returned no error, want error when DB_USER is missing")
	}
}

func TestLoadReturnsErrorWhenDBPasswordIsMissing(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "guild_server")
	t.Setenv("DB_USER", "guild_app")
	t.Setenv("DB_PASSWORD", "")

	_, err := Load()

	if err == nil {
		t.Fatal("Load() returned no error, want error when DB_PASSWORD is missing")
	}
}

func TestLoadPreservesPasswordWhitespace(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "guild_server")
	t.Setenv("DB_USER", "guild_app")
	t.Setenv("DB_PASSWORD", " test-password ")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	want := " test-password "

	if got.DBPassword != want {
		t.Errorf("got password %q, want %q", got.DBPassword, want)
	}
}

func TestLoadRejectsJustWhitespacePassword(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "guild_server")
	t.Setenv("DB_USER", "guild_app")
	t.Setenv("DB_PASSWORD", "        ")

	_, err := Load()

	if err == nil {
		t.Fatalf("Load() returned no error, want error when DB_PASSWORD is just whitespaces")
	}
}
