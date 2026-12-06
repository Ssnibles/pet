package dialog

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseParams(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    []Parameter
	}{
		{
			name:    "default and bare",
			command: "<a=1> <b> hello",
			want:    []Parameter{{"a", "1"}, {"b", ""}},
		},
		{
			name:    "no params",
			command: "no params",
			want:    nil,
		},
		{
			name:    "several params",
			command: "<a=1> <b> <c=3>",
			want:    []Parameter{{"a", "1"}, {"b", ""}, {"c", "3"}},
		},
		{
			name:    "empty command",
			command: "",
			want:    nil,
		},
		{
			name:    "newline in command",
			command: "echo <a>\necho <b=2>",
			want:    []Parameter{{"a", ""}, {"b", "2"}},
		},
		{
			name:    "value with spaces",
			command: `<a="hello world">`,
			want:    []Parameter{{"a", `"hello world"`}},
		},
		{
			name:    "unclosed placeholder is ignored",
			command: "<a=1 hello",
			want:    nil,
		},
		{
			name:    "nested brackets",
			command: "<a=1<b>hello",
			want:    []Parameter{{"b", ""}},
		},
		{
			name:    "heredoc",
			command: "cat <<EOF > <file=path/to/file>\nEOF",
			want:    []Parameter{{"file", "path/to/file"}},
		},
		{
			name:    "same key keeps first position and last default",
			command: "<a=1> <a=2> <a=3>",
			want:    []Parameter{{"a", "3"}},
		},
		{
			name:    "same key across lines",
			command: "<a=1> <a=2> <a=3>\n<b=4>",
			want:    []Parameter{{"a", "3"}, {"b", "4"}},
		},
		{
			name:    "same key with malformed placeholder",
			command: "<a=1> <a=2 <a=3>",
			want:    []Parameter{{"a", "3"}},
		},
		{
			name:    "same key with trailing space",
			command: "<a=1> <a=2> <a=3 \n<b=4>",
			want:    []Parameter{{"a", "2"}, {"b", "4"}},
		},
		{
			name:    "unclosed last placeholder",
			command: "<a=1> <a=2> <a=3>\n<b=4",
			want:    []Parameter{{"a", "3"}},
		},
		{
			name:    "equals in default",
			command: `echo "<param=Hello == World!===>"`,
			want:    []Parameter{{"param", "Hello == World!==="}},
		},
		{
			name:    "alternative defaults",
			command: `echo "<param=|_Hello_||_Hello world_||_How are you?_|> <second=Hello>, <third>"`,
			want: []Parameter{
				{"param", "|_Hello_||_Hello world_||_How are you?_|"},
				{"second", "Hello"},
				{"third", ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ParseParams(tt.command))
		})
	}
}

func TestHighlightParams(t *testing.T) {
	param := func(match string) string { return "[" + match + "]" }
	text := func(segment string) string { return "{" + segment + "}" }

	assert.Equal(t, "{echo }[<a=1>]{ and }[<b>]{}",
		HighlightParams("echo <a=1> and <b>", param, text))
	assert.Equal(t, "{echo hello}", HighlightParams("echo hello", param, text))
	assert.Equal(t, "{}", HighlightParams("", param, text))
}

func TestFill(t *testing.T) {
	tests := []struct {
		name    string
		command string
		params  []Parameter
		want    string
	}{
		{
			name:    "repeated parameter",
			command: "<a=1> <a> <b> hello",
			params:  []Parameter{{"a", "test"}, {"b", "case"}},
			want:    "test test case hello",
		},
		{
			name:    "two parameters on one path",
			command: `curl -X POST "<host=http://localhost:9200>/<index>"`,
			params:  []Parameter{{"host", "localhost:9200"}, {"index", "test"}},
			want:    `curl -X POST "localhost:9200/test"`,
		},
		{
			name:    "parameter used twice",
			command: "something <host=http://localhost:9200>/<test>/x/<host>",
			params:  []Parameter{{"host", "localhost:9200"}, {"test", "case"}},
			want:    "something localhost:9200/case/x/localhost:9200",
		},
		{
			name:    "equals in default",
			command: `echo "<param=Hello == World!===>"`,
			params:  []Parameter{{"param", "something == something"}},
			want:    `echo "something == something"`,
		},
		{
			name:    "no placeholders",
			command: "echo hello",
			params:  nil,
			want:    "echo hello",
		},
		{
			name:    "missing value becomes empty",
			command: "echo <a>",
			params:  nil,
			want:    "echo ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Fill(tt.command, tt.params))
		})
	}
}

func TestOptions(t *testing.T) {
	assert.Nil(t, Options("plain"))
	assert.Nil(t, Options(""))

	got := Options("|_Hello_||_Hello world_||_How are you?_|")
	assert.Equal(t, []string{"Hello", "Hello world", "How are you?"}, got)
}
