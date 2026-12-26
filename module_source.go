package goheadless

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// moduleSourceToken is a deliberately small lexical token used only for
// discovering static module requests. It is not a JavaScript parser.
type moduleSourceToken struct {
	kind  byte // 'i' identifier, 's' string, 'p' punctuation
	value string
	line  int
}

func scanModuleSource(source string) ([]moduleSourceToken, error) {
	tokens := make([]moduleSourceToken, 0)
	line := 1
	canStartRegex := true
	for i := 0; i < len(source); {
		r, size := utf8.DecodeRuneInString(source[i:])
		if r == utf8.RuneError && size == 1 {
			return nil, fmt.Errorf("goheadless: invalid UTF-8 in module source at byte %d", i)
		}
		if r == '\n' {
			line++
			i += size
			continue
		}
		if unicode.IsSpace(r) {
			i += size
			continue
		}
		if source[i] == '/' && i+1 < len(source) {
			switch source[i+1] {
			case '/':
				i += 2
				for i < len(source) && source[i] != '\n' { i++ }
				continue
			case '*':
				start := i
				i += 2
				closed := false
				for i+1 < len(source) {
					if source[i] == '\n' { line++ }
					if source[i] == '*' && source[i+1] == '/' {
						i += 2
						closed = true
						break
					}
					i++
				}
				if !closed { return nil, fmt.Errorf("goheadless: unterminated comment in module source at byte %d", start) }
				continue
			}
			if canStartRegex {
				start := i
				i++
				inClass, escaped, closed := false, false, false
				for i < len(source) {
					c := source[i]
					if c == '\n' { break }
					if escaped { escaped = false; i++; continue }
					if c == '\\' { escaped = true; i++; continue }
					if c == '[' { inClass = true }
					if c == ']' { inClass = false }
					if c == '/' && !inClass {
						i++
						for i < len(source) && isJSIdentifierContinue(rune(source[i])) { i++ }
						closed = true
						break
					}
					i++
				}
				if !closed { return nil, fmt.Errorf("goheadless: unterminated regular expression in module source at byte %d", start) }
				canStartRegex = false
				continue
			}
		}
		if source[i] == '\'' || source[i] == '"' {
			quote, start := source[i], i
			i++
			escaped, closed := false, false
			for i < len(source) {
				c := source[i]
				if escaped {
					escaped = false
					if c == '\n' {
						line++
					} else if c == '\r' {
						line++
						if i+1 < len(source) && source[i+1] == '\n' { i++ }
					}
					i++
					continue
				}
				if c == '\n' || c == '\r' {
					return nil, fmt.Errorf("goheadless: unterminated string in module source at byte %d", start)
				}
				if c == '\\' { escaped = true; i++; continue }
				if c == quote { i++; closed = true; break }
				i++
			}
			if !closed { return nil, fmt.Errorf("goheadless: unterminated string in module source at byte %d", start) }
			value, decodeErr := decodeModuleStringLiteral(source[start+1:i-1])
			if decodeErr != nil {
				return nil, fmt.Errorf("goheadless: invalid module string literal at byte %d: %w", start, decodeErr)
			}
			tokens = append(tokens, moduleSourceToken{kind:'s', value:value, line:line})
			canStartRegex = false
			continue
		}
		if source[i] == '`' {
			start := i
			i++
			escaped, closed := false, false
			for i < len(source) {
				c := source[i]
				if c == '\n' { line++ }
				if escaped { escaped = false; i++; continue }
				if c == '\\' { escaped = true; i++; continue }
				if c == '`' { i++; closed = true; break }
				i++
			}
			if !closed { return nil, fmt.Errorf("goheadless: unterminated template literal in module source at byte %d", start) }
			canStartRegex = false
			continue
		}
		if isJSIdentifierStart(r) {
			start := i
			i += size
			for i < len(source) {
				next, n := utf8.DecodeRuneInString(source[i:])
				if !isJSIdentifierContinue(next) { break }
				i += n
			}
			value := source[start:i]
			tokens = append(tokens, moduleSourceToken{kind:'i', value:value, line:line})
			canStartRegex = jsKeywordAllowsRegex(value)
			continue
		}
		value := string(source[i])
		tokens = append(tokens, moduleSourceToken{kind:'p', value:value, line:line})
		i += size
		canStartRegex = strings.Contains("([{=,:;!?&|+-*%^~<>", value)
	}
	return tokens, nil
}

func isJSIdentifierStart(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r) || r == 0x200c || r == 0x200d
}

func isJSIdentifierContinue(r rune) bool {
	return isJSIdentifierStart(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func jsKeywordAllowsRegex(value string) bool {
	switch value {
	case "return", "throw", "case", "delete", "void", "typeof", "new",
		"in", "instanceof", "of", "yield", "await", "else", "do":
		return true
	default:
		return false
	}
}

// decodeModuleStringLiteral converts the contents of a JavaScript
// StringLiteral to its cooked UTF-8 value. Module specifiers are resolved from
// the cooked value, not from the source spelling between the quotes.
func decodeModuleStringLiteral(raw string) (string, error) {
	units := make([]uint16, 0, len(raw))
	appendRune := func(r rune) { units = append(units, utf16.Encode([]rune{r})...) }
	for i := 0; i < len(raw); {
		r, size := utf8.DecodeRuneInString(raw[i:])
		if r != '\\' {
			appendRune(r)
			i += size
			continue
		}
		i++
		if i >= len(raw) { return "", fmt.Errorf("trailing escape") }
		c := raw[i]
		i++
		switch c {
		case '\n':
			continue
		case '\r':
			if i < len(raw) && raw[i] == '\n' { i++ }
			continue
		case 'b': appendRune('\b')
		case 'f': appendRune('\f')
		case 'n': appendRune('\n')
		case 'r': appendRune('\r')
		case 't': appendRune('\t')
		case 'v': appendRune('\v')
		case '0':
			if i < len(raw) && raw[i] >= '0' && raw[i] <= '9' { return "", fmt.Errorf("legacy octal escape is not valid in a module") }
			appendRune(0)
		case '1', '2', '3', '4', '5', '6', '7', '8', '9':
			return "", fmt.Errorf("legacy decimal escape is not valid in a module")
		case 'x':
			if i+2 > len(raw) { return "", fmt.Errorf("short hexadecimal escape") }
			value, err := strconv.ParseUint(raw[i:i+2], 16, 8)
			if err != nil { return "", fmt.Errorf("invalid hexadecimal escape") }
			appendRune(rune(value)); i += 2
		case 'u':
			if i < len(raw) && raw[i] == '{' {
				end := strings.IndexByte(raw[i+1:], '}')
				if end < 0 { return "", fmt.Errorf("unterminated Unicode code point escape") }
				digits := raw[i+1:i+1+end]
				if len(digits) == 0 || len(digits) > 6 { return "", fmt.Errorf("invalid Unicode code point escape") }
				value, err := strconv.ParseUint(digits, 16, 32)
				if err != nil || value > utf8.MaxRune || (value >= 0xd800 && value <= 0xdfff) { return "", fmt.Errorf("invalid Unicode code point escape") }
				appendRune(rune(value)); i += end + 2
			} else {
				if i+4 > len(raw) { return "", fmt.Errorf("short Unicode escape") }
				value, err := strconv.ParseUint(raw[i:i+4], 16, 16)
				if err != nil { return "", fmt.Errorf("invalid Unicode escape") }
				units = append(units, uint16(value)); i += 4
			}
		default:
			// ECMAScript identity escapes contribute the escaped character.
			r, size := utf8.DecodeRuneInString(raw[i-1:])
			appendRune(r); i = i - 1 + size
		}
	}
	return string(utf16.Decode(units)), nil
}

// isModuleItemBoundary rejects import/export keywords that occur while an
// expression is being continued. Module declarations are only valid as
// top-level module items, never as operands or arguments.
func isModuleItemBoundary(tokens []moduleSourceToken, index int) bool {
	if index == 0 {
		return true
	}
	previous := tokens[index-1].value
	switch previous {
	case ".", "=", "+", "-", "*", "/", "%", "!", "&", "|", "^", "~", "<", ">", "?", ":", ",", "(", "[", "=>":
		return false
	default:
		return true
	}
}

// extractStaticModuleSpecifiers returns static import and re-export source
// strings in source order. Dynamic import(), import.meta, and non-code text
// are intentionally excluded. It does not resolve or fetch the specifiers.
func extractStaticModuleSpecifiers(source string) ([]string, error) {
	tokens, err := scanModuleSource(source)
	if err != nil {
		return nil, err
	}
	var specifiers []string
	braceDepth, parenDepth, bracketDepth := 0, 0, 0
	for i, tok := range tokens {
		topLevel := braceDepth == 0 && parenDepth == 0 && bracketDepth == 0
		if topLevel && tok.kind == 'i' && (tok.value == "import" || tok.value == "export") &&
			isModuleItemBoundary(tokens, i) && (i == 0 || tokens[i-1].value != ".") {
			if tok.value == "import" {
				if i+1 >= len(tokens) {
					continue
				}
				next := tokens[i+1]
				if next.kind == 's' {
					specifiers = append(specifiers, next.value)
					continue
				}
				if next.value == "(" || next.value == "." {
					continue
				}
			} else if i+1 >= len(tokens) || (tokens[i+1].value != "*" && tokens[i+1].value != "{") {
				continue
			}

			depth := 0
			for j := i + 1; j+1 < len(tokens); j++ {
				current := tokens[j]
				if current.value == "(" || current.value == "[" || current.value == "{" {
					depth++
				}
				if current.value == ")" || current.value == "]" || current.value == "}" {
					if depth > 0 {
						depth--
					}
				}
				if depth == 0 && current.value == ";" {
					break
				}
				if depth == 0 && j > i+1 && current.line > tokens[j-1].line &&
					current.kind == 'i' && (current.value == "import" || current.value == "export") {
					break
				}
				if depth == 0 && current.kind == 'i' && current.value == "from" && tokens[j+1].kind == 's' {
					specifiers = append(specifiers, tokens[j+1].value)
					break
				}
			}
		}

		switch tok.value {
		case "{":
			braceDepth++
		case "}":
			if braceDepth > 0 {
				braceDepth--
			}
		case "(":
			parenDepth++
		case ")":
			if parenDepth > 0 {
				parenDepth--
			}
		case "[":
			bracketDepth++
		case "]":
			if bracketDepth > 0 {
				bracketDepth--
			}
		}
	}
	return specifiers, nil
}
