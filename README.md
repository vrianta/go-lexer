# GoLexer

GoLexer is a configurable lexer written in Go.

Instead of creating a separate lexer for every language, GoLexer allows syntax rules to be defined using settings.

The lexer does not need to understand YAML, C, or another language. It only identifies patterns configured by the user and generates tokens.

## Installation

```bash
go get github.com/vrianta/golexer/v1
```

## Basic Usage

```go
package main

import (
	"fmt"

	"github.com/vrianta/golexer/v1"
)

func main() {
	settings := golexer.Settings{
		Operators: [][]byte{
			[]byte(":"),
			[]byte("-"),
		},

		LineEnd: []byte{'\n'},
		RegisterSpaces: true,
	}

	lexer := golexer.New([]byte("name: Joy\n"), settings)

	tokens, err := lexer.Lex()
	if err != nil {
		panic(err)
	}

	tokens.Print()
}
```

Output:

```text
Token{Type:Identifier, Value:"name", Offset:0, Line:0, Column:0}
Token{Type:Operator, Value:":", Offset:4, Line:0, Column:4}
Token{Type:Space, Value:" ", Offset:5, Line:0, Column:5}
Token{Type:Identifier, Value:"Joy", Offset:6, Line:0, Column:6}
Token{Type:Line End, Value:"\n", Offset:9, Line:0, Column:9}
```

## Settings

Lexer behavior is controlled with `golexer.Settings`.

```go
type Settings struct {
	Indentations []Delimiter
	Operators    [][]byte
	Accessors    [][]byte
	Separators   [][]byte
	Annotations  [][]byte
	Keywords     [][]byte
	LineEnd      []byte

	RegisterSpaces bool
	RegisterTabs   bool
}
```

### Operators

Operators define patterns that generate an `Operator` token.

```go
Operators: [][]byte{
	[]byte("="),
	[]byte("+"),
	[]byte("-"),
	[]byte("*"),
	[]byte("/"),
}
```

Operators can contain multiple bytes.

```go
Operators: [][]byte{
	[]byte("=="),
	[]byte("!="),
	[]byte(">="),
	[]byte("<="),
	[]byte("++"),
}
```

Longer operators are matched before shorter operators.

For example, `>=` is recognized as a single operator instead of `>` followed by `=`.

### Indentations

Indentations define content enclosed between a start and an end pattern.

```go
type Delimiter struct {
	Start []byte
	End   []byte
}
```

Example:

```go
Indentations: []golexer.Delimiter{
	{
		Start: []byte(`"`),
		End:   []byte(`"`),
	},
}
```

Input:

```text
"Hello"
```

Tokens:

```text
Indent
Identifier
Dedent
```

The content inside delimiters is lexed again, so operators, identifiers, spaces, and other patterns can still be recognized.

Indentations are not limited to strings. They can represent comments, blocks, functions, or any custom pattern.

### Accessors, Separators, Annotations, and Keywords

- `Accessors` identify items used to access nested values.
- `Separators` identify symbols that divide related elements like commas.
- `Annotations` identify special markers such as `@` or `$`.
- `Keywords` identify reserved words such as `if`, `for`, `true`, or `false`.

## YAML Example

```go
settings := golexer.Settings{
	Indentations: []golexer.Delimiter{
		{Start: []byte(`"`), End: []byte(`"`)},
		{Start: []byte(`'`), End: []byte(`'`)},
		{Start: []byte("#"), End: []byte("\n")},
		{Start: []byte("|"), End: []byte("\n\n")},
	},

	Operators: [][]byte{
		[]byte(":"),
		[]byte("-"),
		[]byte("["),
		[]byte("]"),
		[]byte("{"),
		[]byte("}"),
		[]byte(","),
	},

	LineEnd: []byte{'\n'},
	RegisterSpaces: true,
}
```

Input:

```yaml
name: Joy
languages:
- Go
- Rust
```

The lexer produces identifiers, operators, spaces, and line-end tokens based on the settings.

## C Example

The same lexer works for C-like syntax.

```go
settings := golexer.Settings{
	Indentations: []golexer.Delimiter{
		{Start: []byte(`"`), End: []byte(`"`)},
		{Start: []byte("/*"), End: []byte("*/")},
		{Start: []byte("//"), End: []byte("\n")},
		{Start: []byte("{"), End: []byte("}")},
	},

	Operators: [][]byte{
		[]byte("=="),
		[]byte("!="),
		[]byte(">="),
		[]byte("<="),
		[]byte("++"),
		[]byte("--"),
		[]byte("="),
		[]byte("+"),
		[]byte("-"),
		[]byte("*"),
		[]byte("/"),
		[]byte(";"),
	},

	LineEnd: []byte{'\n'},
	RegisterSpaces: true,
	RegisterTabs:   true,
}
```

Input:

```c
int age = 20;

if (age >= 18) {
	printf("Adult");
}
```

The lexer implementation stays the same; only the settings change.

## Token Types

GoLexer currently generates the following token types:

```go
TokenEOF
TokenIdentifier
TokenOperator
TokenAccessor
TokenSeparator
TokenAnnotation
TokenLiteral
TokenIndent
TokenDedent
TokenKeyword
TokenSpace
TokenTab
TokenLineEnd
TokenUnknown
```

## Token

Every token contains its type, value, and position.

```go
type Token struct {
	Type  TokenType
	Value []byte

	Offset uint64
	Line   uint64
	Column uint64
}
```

Example:

```text
Token{Type: Identifier, Value: "name", Line: 0, Column: 0}
```

Tokens can also be printed with `Tokens.Print()`.

## Example Application

The `example/` folder contains a sample lexer configuration for YAML-like input.

Run it with:

```bash
go run ./example
```

## Tests

Run the project tests with:

```bash
go test ./...
```

## Design

GoLexer follows a simple rule:

> The lexer provides the logic. The settings define the language.

The lexer is not tied to a single syntax or language. It can be configured for:

- Configuration languages
- Programming languages
- Markup languages
- Template languages
- Custom syntax

## Current Status

GoLexer is under development.

The API and lexer behavior may change as new language patterns and edge cases are tested.

## License

See the repository license for more information.
