package envfile

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var validKey = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*$")

type Values struct {
	prefix string
	file   map[string]string
}

// Load locates the service's .env from the service, backend, or repository directory.
func Load(service string) (Values, error) {
	values := Values{prefix: strings.ToUpper(strings.ReplaceAll(service, "-", "_")) + "_"}
	if path := os.Getenv(values.prefix + "ENV_FILE"); path != "" {
		err := values.load(path)
		return values, err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return Values{}, err
	}
	paths := []string{
		filepath.Join("services", service, ".env"),
		filepath.Join("backend", "services", service, ".env"),
	}
	if filepath.Base(cwd) == service {
		paths = append([]string{".env"}, paths...)
	}
	for _, path := range paths {
		if err := values.load(path); !errors.Is(err, os.ErrNotExist) {
			return values, err
		}
	}
	return values, nil
}

// Get prefers the service-specific process value, then checks the service file.
func (v Values) Get(key, fallback string) string {
	prefixedKey := v.prefix + key
	if value, ok := os.LookupEnv(prefixedKey); ok {
		return value
	}
	if value, ok := v.file[prefixedKey]; ok {
		return value
	}
	if value, ok := v.file[key]; ok {
		return value
	}
	return fallback
}

func (v *Values) load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	v.file = make(map[string]string)
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\uFEFF"))
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		text = strings.TrimPrefix(text, "export ")
		key, value, found := strings.Cut(text, "=")
		key = strings.TrimSpace(key)
		value, valid := parseValue(strings.TrimSpace(value))
		if !found || !validKey.MatchString(key) || !valid {
			return fmt.Errorf("%s:%d: invalid .env assignment", path, line)
		}
		v.file[key] = value
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return nil
}

func parseValue(value string) (string, bool) {
	if value == "" {
		return "", true
	}
	if quote := value[0]; quote == '\'' || quote == '"' {
		end := strings.IndexByte(value[1:], quote) + 1
		if end == 0 {
			return "", false
		}
		tail := strings.TrimSpace(value[end+1:])
		return value[1:end], tail == "" || strings.HasPrefix(tail, "#")
	}
	value, _, _ = strings.Cut(value, " #")
	return strings.TrimSpace(value), true
}
