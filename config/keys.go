package config

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// UnknownKeys returns the dotted keys in a config document that Config does
// not define, matching keys the same way the decoder does: by field name or
// toml tag, ignoring case. The keys are reported rather than rejected, because
// pet has always ignored keys from older versions.
func UnknownKeys(data []byte) ([]string, error) {
	var document map[string]any
	if err := toml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	unknown := unknownKeys(document, reflect.ValueOf(&Config{}))
	slices.Sort(unknown)
	return unknown, nil
}

// unknownKeys walks the document against the fields of target, which must be
// an addressable pointer to a struct, and recurses into nested tables.
func unknownKeys(document map[string]any, target reflect.Value) []string {
	structValue := target.Elem()
	structType := structValue.Type()

	fields := make(map[string]reflect.Value, structType.NumField())
	for i := range structType.NumField() {
		field := structType.Field(i)
		value := structValue.Field(i)

		fields[strings.ToLower(field.Name)] = value
		if tag, ok := field.Tag.Lookup("toml"); ok {
			if name, _, _ := strings.Cut(tag, ","); name != "" && name != "-" {
				fields[strings.ToLower(name)] = value
			}
		}
	}

	var unknown []string
	for key, entry := range document {
		field, ok := fields[strings.ToLower(key)]
		if !ok {
			unknown = append(unknown, key)
			continue
		}

		table, isTable := entry.(map[string]any)
		if !isTable || field.Kind() != reflect.Struct {
			continue
		}
		for _, name := range unknownKeys(table, field.Addr()) {
			unknown = append(unknown, key+"."+name)
		}
	}
	return unknown
}

// Table returns a top-level table of a config document, matching the name as
// the decoder does. It is for checks that need the values as they were
// written, such as pet doctor's colour check.
func Table(data []byte, name string) (map[string]any, error) {
	var document map[string]any
	if err := toml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	for key, entry := range document {
		if !strings.EqualFold(key, name) {
			continue
		}
		table, ok := entry.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s is not a table", name)
		}
		return table, nil
	}
	return nil, nil
}
