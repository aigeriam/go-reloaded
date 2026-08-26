# go-refresh

A Go-based text transformation tool that reads an input file, applies a set of text-processing rules, and writes the cleaned output to a result file.

This project focuses on:
- string and rune manipulation in Go
- number conversion from hexadecimal and binary
- case and punctuation normalization
- article correction
- simple rule-based language detection
- simple keyword extraction

## Project goal

The program processes text according to a defined rule order and writes the result to an output file. It can also report language detection and the top keywords for the final processed text.

## Usage

```bash
go run . <input-file> <output-file> [--lang] [--keywords]
```

Example:

```bash
go run . sample.txt result.txt
go run . sample.txt result.txt --lang
go run . sample.txt result.txt --keywords
go run . sample.txt result.txt --lang --keywords
```

## Rules applied

The processor applies transformations in this order:
1. tag rules such as `(hex)`, `(bin)`, `(up)`, `(low)`, `(cap)`
2. punctuation spacing fixes
3. quote cleanup
4. article correction (`a` → `an`)

### Tag transformations

- `(hex)` converts the previous word from hexadecimal to decimal
- `(bin)` converts the previous word from binary to decimal
- `(up)` uppercases the previous word
- `(low)` lowercases the previous word
- `(cap)` capitalizes the previous word
- `(up, N)`, `(low, N)`, `(cap, N)` apply to the last N previous words

Examples:

```text
"1E (hex) files were added" -> "30 files were added"
"It has been 10 (bin) years" -> "It has been 2 years"
"Ready, set, go (up) !" -> "Ready, set, GO!"
"I should stop SHOUTING (low)" -> "I should stop shouting"
"Welcome to the Brooklyn bridge (cap)" -> "Welcome to the Brooklyn Bridge"
```

### Punctuation rules

- punctuation marks like `.`, `,`, `!`, `?`, `:`, `;` are placed against the previous word
- spacing is normalized after punctuation
- grouped punctuation such as `...` and `!?` stays together
- single quotes are trimmed to the inside of the enclosed phrase

Example:

```text
"I was sitting over there ,and then BAMM !!" -> "I was sitting over there, and then BAMM!!"
"Punctuation tests are ... kinda boring ,what do you think ?" -> "Punctuation tests are... kinda boring, what do you think?"
```

### Articles

The standalone word `a` or `A` becomes `an` when the next word begins with a vowel or `h`.

Example:

```text
"There is no greater agony than bearing a untold story inside you."
-> "There is no greater agony than bearing an untold story inside you."
```

## Language detection flag

Use `--lang` to detect whether the final processed text is mostly English or French using a simple heuristic.

The program counts:
- English signal words: `the, and, of, to, is, in, you, it, that`
- French signal words: `le, la, les, de, et, un, une, est, dans, vous`
- accented French characters: `é, è, à, ç, ô, î, û`

Output format:

```text
Language: English (100%)
Language: French (67%)
Language: Unknown
```

This flag prints only the detection line to stdout. The transformed text is still written to the output file.

## Keyword extraction flag

Use `--keywords` to print the top 5 keywords from the final processed text.

Rules:
- lowercase the words
- ignore stopwords
- count frequencies
- sort by frequency descending
- break ties alphabetically
- output at most 5 words

Example output:

```text
Keywords: was, age, epoch, season, times
```

If no keywords remain, output:

```text
Keywords: (none)
```

## Repository layout

```text
go-refresh/
├── cmd/
│   └── go-refresh/
│       └── main.go
├── internal/
│   ├── ai/
│   │   ├── keywords.go
│   │   ├── keywords_test.go
│   │   ├── langdetect.go
│   │   └── langdetect_test.go
│   ├── cases/
│   │   ├── transform.go
│   │   └── transform_test.go
│   ├── grammar/
│   │   ├── articles.go
│   │   └── articles_test.go
│   ├── numbers/
│   │   ├── convert.go
│   │   └── convert_test.go
│   ├── pipeline/
│   │   ├── pipeline.go
│   │   └── pipeline_test.go
│   ├── punct/
│   │   ├── spacing.go
│   │   └── spacing_test.go
│   └── quotes/
│       ├── singlequotes.go
│       └── singlequotes_test.go
├── samples/
│   ├── sample1.in.txt
│   ├── sample1.out.txt
│   ├── sample2.in.txt
│   ├── sample2.out.txt
│   ├── sample3.in.txt
│   └── sample3.out.txt
├── go.mod
├── README.md
└── go.sum
```

## Running tests

```bash
go test ./...
```

## Example inputs and outputs

```bash
cat sample.txt
go run . sample.txt result.txt
cat result.txt
```

A typical transformation looks like:

```text
Input:
"Simply add 42 (hex) and 10 (bin) and you will see the result is 68."

Output:
"Simply add 66 and 2 and you will see the result is 68."
```

## Notes

- The project uses only standard Go packages.
- Formatting should be kept consistent with `gofmt`.
- The program writes transformed output to the target file even when language or keyword flags are enabled.

## License

This project is intended for educational use.


