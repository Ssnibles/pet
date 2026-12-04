package dialog

import (
	"regexp"
	"strings"
)

// Parameter is a placeholder found in a snippet command.
type Parameter struct {
	Name  string
	Value string
}

// Parameter placeholders look like <name> or <name=default>. A trailing space
// is rejected so that "<param='my >" is not treated as a placeholder.
var parameterRegex = regexp.MustCompile(`<([^<>]*\S)>`)

// Alternative defaults look like <name=|_a_|_b_|>.
var multipleValuesRegex = regexp.MustCompile(`(\|_.*?_\|)`)

// ParseParams returns the placeholders of command in order of first
// appearance. A repeated placeholder keeps its position and takes the last
// default value it was given.
func ParseParams(command string) []Parameter {
	var params []Parameter
	index := map[string]int{}

	for _, m := range parameterRegex.FindAllStringSubmatch(command, -1) {
		name, value, hasDefault := strings.Cut(m[1], "=")

		i, seen := index[name]
		if !seen {
			index[name] = len(params)
			params = append(params, Parameter{Name: name, Value: value})
			continue
		}
		if hasDefault {
			params[i].Value = value
		}
	}

	return params
}

// Fill replaces every placeholder in command with the matching value. An
// unfilled parameter becomes an empty string.
func Fill(command string, params []Parameter) string {
	return fill(command, params, func(string) string { return "" })
}

// fill replaces every placeholder with the value from params, or with
// missing(name) when the parameter has no value.
func fill(command string, params []Parameter, missing func(name string) string) string {
	values := make(map[string]string, len(params))
	for _, p := range params {
		values[p.Name] = p.Value
	}

	return parameterRegex.ReplaceAllStringFunc(command, func(match string) string {
		name, _, _ := strings.Cut(match[1:len(match)-1], "=")
		if value := values[name]; value != "" {
			return value
		}
		return missing(name)
	})
}

// Options returns the alternative default values of a parameter, or nil when
// the value uses the plain syntax.
func Options(value string) []string {
	matches := multipleValuesRegex.FindAllStringSubmatch(value, -1)
	if len(matches) == 0 {
		return nil
	}

	options := make([]string, 0, len(matches))
	for _, m := range matches {
		// Strip the |_ and _| separators.
		options = append(options, m[1][2:len(m[1])-2])
	}
	return options
}
