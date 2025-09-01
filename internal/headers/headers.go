package headers

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

const CRLF = "\r\n"

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte(CRLF))
	if idx == -1 {
		return 0, false, nil
	}
	if idx == 0 {
		return 2, true, nil
	}

	headerBytes := data[:idx]
	headerString := string(headerBytes)
	headerKey, headerVal, found := strings.Cut(headerString, ":")
	if !found || len(headerKey) == 0 || len(headerVal) == 0 {
		return 0, false, fmt.Errorf("invalid header: %s", headerString)
	}

	if headerKey[len(headerKey)-1] == ' ' {
		return 0, false, fmt.Errorf("invalid header name: %s", headerKey)
	}

	headerKey = strings.TrimSpace(headerKey)
	headerKey = strings.ToLower(headerKey)
	headerVal = strings.TrimSpace(headerVal)

	if !validTokens(headerKey) {
		return 0, false, fmt.Errorf("invalid header name: %s", headerKey)
	}

	val, ok := h[headerKey]
	if ok {
		headerVal = val + ", " + headerVal
	}

	h[headerKey] = headerVal

	return idx + 2, false, nil
}

var tokenChars = []byte{'!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~'}

func validTokens(str string) bool {
	for _, c := range str {
		if !isTokenChar(byte(c)) {
			return false
		}
	}
	return true
}

func isTokenChar(c byte) bool {
	if c >= 'a' && c <= 'z' ||
		c >= '0' && c <= '9' {
		return true
	}
	return slices.Contains(tokenChars, c)
}
