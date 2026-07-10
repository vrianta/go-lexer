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

		LineEnd: []byte{
			'\n',
		},

		RegisterSpaces: true,
	}

	lexer := golexer.New(
		[]byte("name: Joy\n"),
		settings,
	)

	tokens, err := lexer.Lex()
	if err != nil {
		panic(err)
	}

	fmt.Println(tokens)
}
```

Output:

```text
Token{Type:Identifier, Value:"name"}
Token{Type:Operator, Value:":"}
Token{Type:Space, Value:" "}
Token{Type:Identifier, Value:"Joy"}
Token{Type:Line End, Value:"\n"}
```

## Settings

Lexer behavior is controlled using `Settings`.

```go
type Settings struct {
	Indentations []Delimiter
	Operators    [][]byte
	LineEnd      []byte

	RegisterSpaces bool
	RegisterTabs   bool
}
```

### Operators

Operators define patterns that should generate an `Operator` token.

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

For example:

```text
>=
```

will be generated as one operator instead of:

```text
>
=
```

## Indentations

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

The content between the delimiters is passed through a new lexer. This means operators, identifiers, spaces, and other configured patterns can still be identified inside an indentation.

Indentations are not limited to strings. They can represent comments, blocks, functions, or any custom pattern.

## YAML Example

```go
settings := golexer.Settings{
	Indentations: []golexer.Delimiter{
		{
			Start: []byte(`"`),
			End:   []byte(`"`),
		},
		{
			Start: []byte(`'`),
			End:   []byte(`'`),
		},
		{
			Start: []byte("#"),
			End:   []byte("\n"),
		},
		{
			Start: []byte("|"),
			End:   []byte("\n\n"),
		},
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

	LineEnd: []byte{
		'\n',
	},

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

The lexer generates identifiers, operators, spaces, and line-end tokens based on the provided settings.

## C Example

The same lexer can be configured for C syntax.

```go
settings := golexer.Settings{
	Indentations: []golexer.Delimiter{
		{
			Start: []byte(`"`),
			End:   []byte(`"`),
		},
		{
			Start: []byte("/*"),
			End:   []byte("*/"),
		},
		{
			Start: []byte("//"),
			End:   []byte("\n"),
		},
		{
			Start: []byte("{"),
			End:   []byte("}"),
		},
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

	LineEnd: []byte{
		'\n',
	},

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

GoLexer uses the same lexer implementation. Only the settings change.

## Token Types

GoLexer currently generates the following token types:

```go
TokenEOF

TokenIdentifier
TokenOperator
TokenLiteral

TokenIndent
TokenDedent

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
Token{
	Type: Identifier,
	Value: "name",
	Line: 0,
	Column: 0,
}
```

## Design

GoLexer follows a simple rule:

> The lexer provides the logic. The settings define the language.

The lexer is not connected to one syntax or language.

The same lexer can be configured for:

* Configuration languages
* Programming languages
* Markup languages
* Template languages
* Custom syntax

## Current Status

GoLexer is currently under development.

The API and lexer behavior may change while new language patterns and edge cases are tested.

## License

See the repository license for more information.
