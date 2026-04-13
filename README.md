# Regex Clone

This is a simple regex engine implemented in Go, inspired by regular expression matching. It uses a Non-deterministic Finite Automaton (NFA) to match patterns against input strings.

## Features

- Basic regex patterns: literals, groups, brackets (character classes), alternation (|), and quantifiers (*, +, ?, {n}, {n,}, {n,m})
- Supports capturing and non-capturing groups
- Uses NFA for pattern matching

## Usage

To use this regex engine, you can parse a regex pattern and match it against a string.

Example:

```go
ctx := parse("a*b")
nfa := toNfa(ctx)
result := nfa.check("aaab", 0)
```

## Architecture

- `types.go`: Defines the core data structures (tokens, states, etc.)
- `parser.go`: Parses regex strings into tokens
- `nfa.go`: Builds the NFA from tokens
- `matcher.go`: Performs the actual matching using the NFA

## Limitations

This is a basic implementation and may not support all regex features like backreferences, look a heads, etc.
