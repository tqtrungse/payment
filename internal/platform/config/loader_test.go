package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/viper"
)

// writeFile creates the parent folders of path and writes content to path.
func writeFile(t *testing.T, path, content string) {
	t.Helper()

	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

// mustString reads a string and fails the test on a type error.
func mustString(t *testing.T, loader Loader, key string) string {
	t.Helper()

	value, err := loader.GetString(key)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

// assertSamePath compares two paths after symlink resolution.
// On macOS, the temp folder is a symlink from /var to /private/var.
func assertSamePath(t *testing.T, want, got string) {
	t.Helper()

	wantReal, err := filepath.EvalSymlinks(want)
	if err != nil {
		t.Fatal(err)
	}

	gotReal, err := filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantReal != gotReal {
		t.Fatalf("want: %s, got: %s", wantReal, gotReal)
	}
}

// isolate moves the test into an empty work folder.
func isolate(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	return dir
}

func TestFindPath_ConfigEnvIgnored(t *testing.T) {
	isolate(t)
	path := filepath.Join(t.TempDir(), "app.yaml")
	writeFile(t, path, "a: 1\n")
	t.Setenv("SVC_CONFIG_FILE", path)

	got, err := findPath("svc", EnvProd)
	if err == nil {
		t.Fatal()
	}
	if len(got) != 0 {
		t.Error("expected empty file path")
	}
}

func TestFindPath_WorkDirFile(t *testing.T) {
	dir := isolate(t)
	writeFile(t, filepath.Join(dir, ".prod.env"), "A=1\n")

	got, err := findPath("svc", EnvProd)
	if err != nil {
		t.Fatal(err)
	}
	assertSamePath(t, filepath.Join(dir, ".prod.env"), got)
}

func TestFindPath_CmdServiceFileIgnored(t *testing.T) {
	dir := isolate(t)
	writeFile(t, filepath.Join(dir, "cmd", "svc", ".prod.env"), "A=1\n")

	got, err := findPath("svc", EnvProd)
	if err == nil {
		t.Fatal()
	}
	if len(got) != 0 {
		t.Error("expected no config file but got one")
	}
}

func TestFindPath_NotFound(t *testing.T) {
	isolate(t)

	got, err := findPath("Svc", EnvProd)
	if err == nil {
		t.Fatal()
	}
	if len(got) != 0 {
		t.Error("expected no config file but got one")
	}
	if strings.Compare(err.Error(), "svc config not found; provide .prod.env in the working directory or next to the executable") != 0 {
		t.Error(`expected error finding ".prod.env in the working directory but got none"`)
	}
}

// TestFindPath_CandidateIsFolder checks that a folder with the candidate name is a match.
// findPath uses os.Stat only, so it does not check the file type.
func TestFindPath_CandidateIsFolder(t *testing.T) {
	dir := isolate(t)
	err := os.MkdirAll(filepath.Join(dir, ".prod.env"), 0o755)
	if err != nil {
		t.Fatal(err)
	}

	got, err := findPath("svc", EnvProd)
	if err != nil {
		t.Fatal(err)
	}
	assertSamePath(t, filepath.Join(dir, ".prod.env"), got)
}

// TestFindPath_StatError checks that a stat error other than ErrNotExist stops the search.
func TestFindPath_StatError(t *testing.T) {
	dir := isolate(t)

	// A link to itself makes os.Stat fail with ELOOP, and not with ErrNotExist.
	err := os.Symlink(".prod.env", filepath.Join(dir, ".prod.env"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := findPath("svc", EnvProd)
	if err == nil {
		t.Fatal()
	}
	if len(got) != 0 {
		t.Error("expected empty file path")
	}
	if errors.Is(err, os.ErrNotExist) {
		t.Error("expected not os.ErrNotExist")
	}
	if !strings.Contains(err.Error(), "inspect svc config") {
		t.Error(`"expected not contains "inspect svc config"`)
	}
}

func TestFindPath_LocalEnv(t *testing.T) {
	dir := isolate(t)
	writeFile(t, filepath.Join(dir, ".local.env"), "A=local\n")
	writeFile(t, filepath.Join(dir, ".prod.env"), "A=prod\n")

	got, err := findPath("svc", EnvLocal)
	if err != nil {
		t.Fatal(err)
	}
	assertSamePath(t, filepath.Join(dir, ".local.env"), got)
}

func TestFindPath_UnknownEnv(t *testing.T) {
	isolate(t)

	for _, env := range []Env{"", "staging", "PROD"} {
		got, err := findPath("svc", env)
		if err == nil {
			t.Fatal()
		}
		if len(got) != 0 {
			t.Error("expected empty file path")
		}
		if !strings.Contains(err.Error(), "unknown config environment") {
			t.Error(`expected not contains "unknown config environment"`)
		}
		if !strings.Contains(err.Error(), `use "prod" or "local"`) {
			t.Error(`expected not contains "use "prod" or "local""`)
		}
	}
}

// TestDefaultLoader_EnvOnly checks that an empty path gives a loader that reads only env vars.
func TestDefaultLoader_EnvOnly(t *testing.T) {
	t.Setenv("CONFIG_TEST_ENV_ONLY", "from-env")

	l, err := defaultLoader("")
	if err != nil {
		t.Fatal(err)
	}
	if l == nil {
		t.Fatal()
	}
	if strings.Compare("from-env", mustString(t, l, "config_test_env_only")) != 0 {
		t.Error(`expected "from-env" to equal "config_test_env_only"`)
	}
	if !l.IsSet("config_test_env_only") {
		t.Error(`expected "config_test_env_only" to be set`)
	}
	if l.IsSet("config_test_absent_key") {
		t.Error(`expected "config_test_absent_key" to be not set`)
	}
}

func TestDefaultLoader_FileNotFound(t *testing.T) {
	l, err := defaultLoader(filepath.Join(t.TempDir(), "missing.yaml"))
	if err == nil {
		t.Fatal()
	}
	if l != nil {
		t.Error(`expected nil loader`)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Error(`expected os.ErrNotExist but got none`)
	}
}

func TestDefaultLoader_InvalidContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.yaml")
	writeFile(t, path, "a: [1, 2\n")

	l, err := defaultLoader(path)
	if err == nil {
		t.Fatal()
	}
	if l != nil {
		t.Error(`expected nil loader`)
	}
}

// TestDefaultLoader_ExactFile checks that the loader reads the file at path.
// It must not read a different file with the same base name in the same folder.
func TestDefaultLoader_ExactFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "app.json"), `{"k":"json"}`)
	writeFile(t, filepath.Join(dir, "app.toml"), "k = \"toml\"\n")
	writeFile(t, filepath.Join(dir, "app.yaml"), "k: yaml\n")

	for _, ext := range []string{"json", "toml", "yaml"} {
		t.Run(ext, func(t *testing.T) {
			l, err := defaultLoader(filepath.Join(dir, "app."+ext))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Compare(mustString(t, l, "k"), ext) != 0 {
				t.Error(`expected ext to equal "k"`)
			}
		})
	}
}

func TestGetDuration(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		value any
		want  time.Duration
	}{
		{
			name:  "seconds",
			value: "5s",
			want:  5 * time.Second,
		},
		{
			name:  "compound",
			value: "1m30s",
			want:  90 * time.Second,
		},
		{
			name:  "trims spaces",
			value: " 500ms ",
			want:  500 * time.Millisecond,
		},
		{
			name:  "negative",
			value: "-1s",
			want:  -time.Second,
		},
		{
			name:  "zero",
			value: "0",
			want:  0,
		},
		{
			name:  "zero with unit",
			value: "0s",
			want:  0,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			v := viper.New()
			v.Set("duration", test.value)

			got, err := newViperLoader(v).GetDuration("duration")
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Error("expected", test.want, "got", got)
			}
		})
	}

	for _, test := range []struct {
		name  string
		value any
	}{
		{
			name:  "bare number",
			value: "5",
		},
		{
			name:  "bare fraction",
			value: "1.5",
		},
		{
			name:  "bare large number",
			value: "3600",
		},
		{
			name:  "no number",
			value: "s",
		},
		{
			name:  "unsupported unit",
			value: "1d",
		},
		{
			name:  "integer value",
			value: 5,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			v := viper.New()
			v.Set("duration", test.value)

			_, err := newViperLoader(v).GetDuration("duration")
			if !strings.Contains(err.Error(), "duration: must be a duration with a unit") {
				t.Fatal(`expected "duration: must be a duration with a unit"`)
			}
		})
	}
}

func TestGetStringTrimmedSpace(t *testing.T) {
	v := viper.New()
	v.Set("name", "  demo \t")
	v.Set("empty", "")
	v.Set("bad", map[string]any{"a": 1})

	l := newViperLoader(v)

	got, err := l.GetStringTrimmedSpace("name")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Compare("demo", got) != 0 {
		t.Error(`expected got to equal "demo"`)
	}

	got, err = l.GetStringTrimmedSpace("empty")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Error(`expected got is empty`)
	}

	got, err = l.GetStringTrimmedSpace("absent")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Error(`expected got is empty`)
	}

	_, err = l.GetStringTrimmedSpace("bad")
	if !strings.Contains(err.Error(), "bad:") {
		t.Fatal(`expected to contain "bad:"`)
	}
}

func TestLoad_ReadsWorkDirFile(t *testing.T) {
	dir := isolate(t)
	writeFile(t, filepath.Join(dir, ".prod.env"), "NAME=demo\nPORT=8080\n")

	l, err := Load("svc", EnvProd)
	if err != nil {
		t.Fatal(err)
	}
	if l == nil {
		t.Fatal("expected a loader")
	}
	if got := mustString(t, l, "name"); got != "demo" {
		t.Fatalf("want: %s, got: %s", "demo", got)
	}
	port, err := l.GetInt32("port")
	if err != nil {
		t.Fatal(err)
	}
	if port != 8080 {
		t.Fatalf("want: %d, got: %d", 8080, port)
	}
}

func TestLoad_EnvFileMissing(t *testing.T) {
	isolate(t)

	l, err := Load("svc", EnvProd)
	if err == nil {
		t.Fatal("expected an error")
	}
	if l != nil {
		t.Error("expected a nil loader")
	}
	if !strings.Contains(err.Error(), "svc config not found") {
		t.Fatal(`expected error to contain "svc config not found"`)
	}
}

func TestLoad_UnknownEnv(t *testing.T) {
	isolate(t)

	l, err := Load("svc", Env("staging"))
	if err == nil {
		t.Fatal("expected an error")
	}
	if l != nil {
		t.Error("expected a nil loader")
	}
	if !strings.Contains(err.Error(), "unknown config environment") {
		t.Fatal(`expected error to contain "unknown config environment"`)
	}
}

// TestNewViperLoader_Nil checks that a nil viper gives an empty source.
func TestNewViperLoader_Nil(t *testing.T) {
	t.Parallel()

	l := newViperLoader(nil)
	if l == nil {
		t.Fatal("expected a loader")
	}
	if l.IsSet("name") {
		t.Error("expected the key to be absent")
	}
	got, err := l.GetString("name")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Error("expected an empty string")
	}
	duration, err := l.GetDuration("duration")
	if err != nil {
		t.Fatal(err)
	}
	if duration != 0 {
		t.Error("expected a zero duration, got", duration)
	}
}

func TestGetString(t *testing.T) {
	t.Parallel()

	v := viper.New()
	v.Set("name", "demo")
	v.Set("bad", map[string]any{"a": 1})
	l := newViperLoader(v)

	got, err := l.GetString("name")
	if err != nil {
		t.Fatal(err)
	}
	if got != "demo" {
		t.Fatalf("want: %s, got: %s", "demo", got)
	}

	got, err = l.GetString("absent")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Error("expected an empty string")
	}

	_, err = l.GetString("bad")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "bad:") {
		t.Fatal(`expected error to contain "bad:"`)
	}
}

func TestGetInt32(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		value any
		want  int32
	}{
		{
			name:  "integer",
			value: 42,
			want:  42,
		},
		{
			name:  "numeric string",
			value: "42",
			want:  42,
		},
		{
			name:  "negative",
			value: -7,
			want:  -7,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			v := viper.New()
			v.Set("count", test.value)

			got, err := newViperLoader(v).GetInt32("count")
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Error("expected", test.want, "got", got)
			}
		})
	}
}

func TestGetInt32_Absent(t *testing.T) {
	t.Parallel()

	got, err := newViperLoader(viper.New()).GetInt32("count")
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Error("expected a zero value, got", got)
	}
}

func TestGetInt32_Invalid(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		value any
	}{
		{
			name:  "empty string",
			value: "",
		},
		{
			name:  "spaces only",
			value: "   ",
		},
		{
			name:  "not a number",
			value: "abc",
		},
		{
			name:  "map value",
			value: map[string]any{"a": 1},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			v := viper.New()
			v.Set("count", test.value)

			_, err := newViperLoader(v).GetInt32("count")
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), "count:") {
				t.Fatal(`expected error to contain "count:"`)
			}
		})
	}
}

func TestGetBool(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		value any
		want  bool
	}{
		{
			name:  "true",
			value: true,
			want:  true,
		},
		{
			name:  "false",
			value: false,
			want:  false,
		},
		{
			name:  "string true",
			value: "true",
			want:  true,
		},
		{
			name:  "string 1",
			value: "1",
			want:  true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			v := viper.New()
			v.Set("enabled", test.value)

			got, err := newViperLoader(v).GetBool("enabled")
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Error("expected", test.want, "got", got)
			}
		})
	}
}

func TestGetBool_Absent(t *testing.T) {
	t.Parallel()

	got, err := newViperLoader(viper.New()).GetBool("enabled")
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Error("expected false, got", got)
	}
}

func TestGetBool_Invalid(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		value any
	}{
		{
			name:  "empty string",
			value: "",
		},
		{
			name:  "not a bool",
			value: "maybe",
		},
		{
			name:  "map value",
			value: map[string]any{"a": 1},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			v := viper.New()
			v.Set("enabled", test.value)

			_, err := newViperLoader(v).GetBool("enabled")
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), "enabled:") {
				t.Fatal(`expected error to contain "enabled:"`)
			}
		})
	}
}

func TestGetDuration_Absent(t *testing.T) {
	t.Parallel()

	got, err := newViperLoader(viper.New()).GetDuration("duration")
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Error("expected a zero value, got", got)
	}
}

func TestGetDuration_InvalidValue(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		value any
	}{
		{
			name:  "empty string",
			value: "",
		},
		{
			name:  "spaces only",
			value: "   ",
		},
		{
			name:  "map value",
			value: map[string]any{"a": 1},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			v := viper.New()
			v.Set("duration", test.value)

			_, err := newViperLoader(v).GetDuration("duration")
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), "duration:") {
				t.Fatal(`expected error to contain "duration:"`)
			}
		})
	}
}
