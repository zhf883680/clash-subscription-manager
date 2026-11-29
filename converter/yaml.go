package converter

import (
	"regexp"
	"strconv"
	"unicode/utf8"
)

var yamlUnicodeEscapePattern = regexp.MustCompile(`\\U[0-9A-Fa-f]{8}|\\u[0-9A-Fa-f]{4}`)

// DecodeYAMLUnicodeEscapes restores UTF-8 characters that yaml.Marshal emits
// as escaped code points, such as emoji in proxy names.
func DecodeYAMLUnicodeEscapes(value string) string {
	return yamlUnicodeEscapePattern.ReplaceAllStringFunc(value, func(match string) string {
		hex := match[2:]
		codePoint, err := strconv.ParseInt(hex, 16, 32)
		if err != nil {
			return match
		}
		r := rune(codePoint)
		if !utf8.ValidRune(r) {
			return match
		}
		return string(r)
	})
}
