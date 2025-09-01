package headers

import (
	"bytes"
	"fmt"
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
	headerVal = strings.TrimSpace(headerVal)

	h[headerKey] = headerVal

	return idx + 2, false, nil
}
