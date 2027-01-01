package goheadless

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/width"
)

// InlineTextItemKind identifies a text item produced before line construction.
type InlineTextItemKind uint8

const (
	// InlineTextContent contains text whose glyph advances are not measured yet.
	InlineTextContent InlineTextItemKind = iota
	// InlineTextHardBreak represents a preserved CSS segment break.
	InlineTextHardBreak
)

// InlineTextSourceRange maps bytes in normalized item text back to the source
// text node. Multiple ranges may map to the same normalized bytes after CSS
// whitespace collapsing (for example, a run of spaces becoming one space).
type InlineTextSourceRange struct {
	SourceNodeID    int
	SourceStartByte int
	SourceEndByte   int
	TextStartByte   int
	TextEndByte     int
}

// InlineTextItem is normalized inline content with its originating computed
// style. AllowSoftWrap is false for white-space modes that prohibit soft wraps.
// SourceRanges retain provenance through whitespace normalization and coalescing.
type InlineTextItem struct {
	Kind          InlineTextItemKind
	Text          string
	Style         TextStyle
	AllowSoftWrap bool
	SourceRanges  []InlineTextSourceRange
}

// FormatTextRuns applies the modeled CSS white-space preprocessing to DOM text
// runs. It joins collapsible whitespace across adjacent DOM/style boundaries,
// normalizes preserved CR/LF/FF segment breaks to hard-break items, and retains
// source styles and byte provenance for emitted content. It does not perform
// line breaking, shaping, glyph measurement, or line-box construction.
func FormatTextRuns(runs []TextRun) []InlineTextItem {
	var items []InlineTextItem
	var pendingSpace bool
	var pendingStyle TextStyle
	var pendingWrap bool
	var pendingSources []InlineTextSourceRange
	atLineStart := true
	capitalizeNext := true

	appendContent := func(text string, style TextStyle, allowWrap bool, sources []InlineTextSourceRange) {
		if text == "" {
			return
		}
		if n := len(items); n > 0 && items[n-1].Kind == InlineTextContent &&
			items[n-1].Style == style && items[n-1].AllowSoftWrap == allowWrap {
			item := &items[n-1]
			base := len(item.Text)
			item.Text += text
			for _, source := range sources {
				source.TextStartByte += base
				source.TextEndByte += base
				item.SourceRanges = append(item.SourceRanges, source)
			}
			return
		}
		items = append(items, InlineTextItem{
			Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: allowWrap,
			SourceRanges: append([]InlineTextSourceRange(nil), sources...),
		})
	}
	flushSpace := func() {
		if pendingSpace {
			spaceCapitalizeNext := true
			transformedSpace := transformInlineTextRuneAt(" ", 0, ' ', pendingStyle.TextTransform, &spaceCapitalizeNext)
			for i := range pendingSources {
				pendingSources[i].TextStartByte = 0
				pendingSources[i].TextEndByte = len(transformedSpace)
			}
			appendContent(transformedSpace, pendingStyle, pendingWrap, pendingSources)
			pendingSpace = false
			pendingSources = nil
			atLineStart = false
		}
	}

	for runIndex, run := range runs {
		contextText, contextOffset := inlineTextRunContext(runs, runIndex)
		sourceNodeID := run.SourceNodeID
		trackSource := sourceNodeID > 0
		mode := run.Style.WhiteSpace
		if mode == "" {
			mode = "normal"
		}
		mode = strings.ToLower(trimCSSWhitespace(mode))
		switch mode {
		case "normal", "nowrap", "pre", "pre-wrap", "pre-line", "break-spaces":
		default:
			mode = "normal"
		}
		allowWrap := mode != "nowrap" && mode != "pre"
		if run.HardBreak {
			pendingSpace = false
			pendingSources = nil
			atLineStart = true
			capitalizeNext = true
			var sourceRanges []InlineTextSourceRange
			if trackSource {
				sourceRanges = []InlineTextSourceRange{{
					SourceNodeID: sourceNodeID, SourceStartByte: run.SourceStartByte,
					SourceEndByte: run.SourceStartByte,
				}}
			}
			items = append(items, InlineTextItem{
				Kind: InlineTextHardBreak, Style: run.Style, AllowSoftWrap: allowWrap,
				SourceRanges: sourceRanges,
			})
			continue
		}
		collapseAll := mode == "normal" || mode == "nowrap"
		collapseSpaces := collapseAll || mode == "pre-line"
		preserveBreaks := mode == "pre" || mode == "pre-wrap" || mode == "pre-line" || mode == "break-spaces"

		skipNextLF := -1
		for offset, r := range run.Text {
			if offset == skipNextLF {
				continue
			}
			runeBytes := len(string(r))
			var source InlineTextSourceRange
			if trackSource {
				source = InlineTextSourceRange{
					SourceNodeID:    sourceNodeID,
					SourceStartByte: run.SourceStartByte + offset,
					SourceEndByte:   run.SourceStartByte + offset + runeBytes,
				}
			}
			isSegmentBreak := r == '\n' || r == '\r' || r == '\f'
			if r == '\r' && offset+runeBytes < len(run.Text) && run.Text[offset+runeBytes] == '\n' {
				if trackSource {
					source.SourceEndByte++
				}
				skipNextLF = offset + runeBytes
			}

			if preserveBreaks && isSegmentBreak {
				// CSS pre-line discards collapsible spaces at both sides of
				// preserved segment breaks.
				pendingSpace = false
				pendingSources = nil
				atLineStart = true
				capitalizeNext = true
				var sourceRanges []InlineTextSourceRange
				if trackSource {
					sourceRanges = []InlineTextSourceRange{source}
				}
				items = append(items, InlineTextItem{
					Kind: InlineTextHardBreak, Style: run.Style, AllowSoftWrap: allowWrap,
					SourceRanges: sourceRanges,
				})
				continue
			}
			if (collapseAll && isCSSInlineWhitespace(r)) || (collapseSpaces && (r == ' ' || r == '\t')) {
				if mode == "pre-line" && atLineStart {
					continue
				}
				capitalizeNext = true
				if !pendingSpace {
					pendingSpace = true
					pendingStyle = run.Style
					pendingWrap = allowWrap
				}
				if trackSource {
					pendingSources = append(pendingSources, source)
				}
				continue
			}
			if collapseAll && isSegmentBreak {
				capitalizeNext = true
				if !pendingSpace {
					pendingSpace = true
					pendingStyle = run.Style
					pendingWrap = allowWrap
				}
				if trackSource {
					pendingSources = append(pendingSources, source)
				}
				continue
			}
			flushSpace()
			textTransform := run.Style.TextTransform
			if strings.EqualFold(trimCSSWhitespace(textTransform), "math-auto") && utf8.RuneCountInString(run.Text) != 1 {
				// math-auto is scoped to a DOM text node containing exactly
				// one Unicode character, not to each rune of a longer node.
				textTransform = "none"
			}
			transformed := transformInlineTextRuneAt(contextText, contextOffset+offset, r, textTransform, &capitalizeNext)
			if trackSource {
				source.TextStartByte = 0
				source.TextEndByte = len(transformed)
				appendContent(transformed, run.Style, allowWrap, []InlineTextSourceRange{source})
			} else {
				appendContent(transformed, run.Style, allowWrap, nil)
			}
			atLineStart = false
		}
	}
	// CSS pre-line discards collapsible whitespace at the end of the
	// inline formatting context, just as it does at a preserved line break.
	if pendingSpace && strings.EqualFold(trimCSSWhitespace(pendingStyle.WhiteSpace), "pre-line") {
		pendingSpace = false
		pendingSources = nil
	}
	flushSpace()
	return items
}

func isCSSInlineWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
}

// inlineTextRunContext joins text runs in the same hard-break-delimited inline
// segment so contextual Unicode casing can see characters across DOM nodes.
// It returns the current run's byte offset within that logical segment.
func inlineTextRunContext(runs []TextRun, current int) (string, int) {
	start, end := current, current
	for start > 0 && !runs[start-1].HardBreak {
		start--
	}
	for end+1 < len(runs) && !runs[end].HardBreak && !runs[end+1].HardBreak {
		end++
	}
	var b strings.Builder
	offset := 0
	for i := start; i <= end; i++ {
		if i == current {
			offset = b.Len()
		}
		if !runs[i].HardBreak {
			b.WriteString(runs[i].Text)
		}
	}
	return b.String(), offset
}

// transformInlineTextRuneAt applies the supported Unicode-aware CSS
// text-transform modes while preserving source provenance for each input rune.
// Lowercasing needs neighboring characters for Greek final sigma, so inspect
// the complete source run rather than casing each scalar in isolation.
func transformInlineTextRuneAt(source string, offset int, r rune, value string, capitalizeNext *bool) string {
	switch strings.ToLower(trimCSSWhitespace(value)) {
	case "uppercase":
		return cases.Upper(language.Und).String(string(r))
	case "full-width":
		// The Unicode width transform intentionally leaves ordinary space
		// unchanged; CSS full-width also widens U+0020 to IDEOGRAPHIC SPACE.
		if r == ' ' {
			return "\u3000"
		}
		return width.Widen.String(string(r))
	case "full-size-kana":
		return fullSizeKana(r)
	case "math-auto":
		return mathAutoItalic(r)
	case "lowercase":
		if r == '\u03a3' && isFinalGreekSigma(source, offset) {
			return "\u03c2"
		}
		return cases.Lower(language.Und).String(string(r))
	case "capitalize":
		if unicode.IsLetter(r) {
			if *capitalizeNext {
				*capitalizeNext = false
				return cases.Title(language.Und, cases.NoLower).String(string(r))
			}
			*capitalizeNext = false
			return string(r)
		}
		if unicode.IsNumber(r) {
			*capitalizeNext = false
		} else if !unicode.IsMark(r) && !isCapitalizeWordJoiner(r) {
			*capitalizeNext = true
		}
	}
	return string(r)
}

// mathAutoItalic applies the MathML Core italic mapping for CSS
// text-transform: math-auto. The caller enforces the single-character text-node
// requirement; unmapped characters are preserved.
func mathAutoItalic(r rune) string {
	switch {
	case r >= 'A' && r <= 'Z':
		return string(r + 0x1D3F3)
	case r >= 'a' && r <= 'g':
		return string(r + 0x1D3ED)
	case r == 'h':
		return "\u210e"
	case r >= 'i' && r <= 'z':
		return string(r + 0x1D3ED)
	case r >= '\u0391' && r <= '\u03a1':
		return string(r + 0x1D351)
	case r >= '\u03a3' && r <= '\u03a9':
		return string(r + 0x1D351)
	case r >= '\u03b1' && r <= '\u03c9':
		return string(r + 0x1D34B)
	}
	switch r {
	case '\u0131':
		return "\U0001d6a4"
	case '\u0237':
		return "\U0001d6a5"
	case '\u03f4':
		return "\U0001d6f3"
	case '\u2207':
		return "\U0001d6fb"
	case '\u2202':
		return "\U0001d715"
	case '\u03f5':
		return "\U0001d716"
	case '\u03d1':
		return "\U0001d717"
	case '\u03f0':
		return "\U0001d718"
	case '\u03d5':
		return "\U0001d719"
	case '\u03f1':
		return "\U0001d71a"
	case '\u03d6':
		return "\U0001d71b"
	default:
		return string(r)
	}
}

func fullSizeKana(r rune) string {
	// Widen half-width kana first, then map small forms to full-size kana.
	// Only the half-width small-kana block has full-size-kana
	// counterparts. Ordinary half-width Katakana must retain its width.
	if r >= '\uff67' && r <= '\uff6f' {
		widened := []rune(width.Widen.String(string(r)))
		if len(widened) == 1 {
			r = widened[0]
		}
	}
	switch r {
	case 'ぁ':
		return "あ"
	case 'ぃ':
		return "い"
	case 'ぅ':
		return "う"
	case 'ぇ':
		return "え"
	case 'ぉ':
		return "お"
	case 'っ':
		return "つ"
	case 'ゃ':
		return "や"
	case 'ゅ':
		return "ゆ"
	case 'ょ':
		return "よ"
	case 'ゎ':
		return "わ"
	case 'ゕ':
		return "か"
	case 'ゖ':
		return "け"
	case 'ァ':
		return "ア"
	case 'ィ':
		return "イ"
	case 'ゥ':
		return "ウ"
	case 'ェ':
		return "エ"
	case 'ォ':
		return "オ"
	case 'ッ':
		return "ツ"
	case 'ャ':
		return "ヤ"
	case 'ュ':
		return "ユ"
	case 'ョ':
		return "ヨ"
	case 'ヮ':
		return "ワ"
	case 'ヵ':
		return "カ"
	case 'ヶ':
		return "ケ"
	case 'ㇰ':
		return "ク"
	case 'ㇱ':
		return "シ"
	case 'ㇲ':
		return "ス"
	case 'ㇳ':
		return "ト"
	case 'ㇴ':
		return "ヌ"
	case 'ㇵ':
		return "ハ"
	case 'ㇶ':
		return "ヒ"
	case 'ㇷ':
		return "フ"
	case 'ㇸ':
		return "ヘ"
	case 'ㇹ':
		return "ホ"
	case 'ㇺ':
		return "ム"
	case 'ㇻ':
		return "ラ"
	case 'ㇼ':
		return "リ"
	case 'ㇽ':
		return "ル"
	case 'ㇾ':
		return "レ"
	case 'ㇿ':
		return "ロ"
	default:
		return string(r)
	}
}

func isFinalGreekSigma(source string, offset int) bool {
	precededByCased := false
	for i := offset; i > 0; {
		r, size := utf8.DecodeLastRuneInString(source[:i])
		i -= size
		if isCaseIgnorable(r) {
			continue
		}
		precededByCased = isCased(r)
		break
	}
	if !precededByCased {
		return false
	}
	for _, r := range source[offset+len(string('\u03a3')):] {
		if isCaseIgnorable(r) {
			continue
		}
		return !isCased(r)
	}
	return true
}

func isCased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
}

func isCaseIgnorable(r rune) bool {
	// Derived Case_Ignorable includes the Mn/Me/Cf/Lm/Sk general
	// categories plus the Word_Break MidLetter, MidNumLet, and
	// Single_Quote punctuation classes.
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) ||
		unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Lm, r) ||
		unicode.Is(unicode.Sk, r) {
		return true
	}
	switch r {
	case '\'', '\u2019', '\u00ad',
		'.', ',', ':', '\u00b7', '\u0387', '\u05f4', '\u2027',
		'\ufe13', '\ufe55', '\uff0e', '\uff1a', '\uff07':
		return true
	default:
		return false
	}
}

// isCapitalizeWordJoiner reports apostrophes that keep adjacent letters in the
// same word for CSS text-transform: capitalize.
func isCapitalizeWordJoiner(r rune) bool {
	switch r {
	case '\'', '\u2019', '\u02bc':
		return true
	default:
		return false
	}
}
