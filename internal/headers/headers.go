package headers

import (
	"bytes"
	"fmt"
	"strings"
)

type Headers map[string]string

var crlf = []byte("\r\n")

const allowedSpecial = "!#$%&'*+-.^_`|~"

func (h Headers) Get(key string) string {
	return h[strings.ToLower(key)]
}

func (h Headers) Set(key, value string) string {
	existingVal, exists := h[key]
	if exists {
		value = existingVal + ", " + value
	}
	h[key] = value
	return value
}

func NewHeaders() Headers {
	return Headers{}
}

func isToken(s string) bool {
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case strings.ContainsRune(allowedSpecial, r):
			continue
		default:
			return false
		}
	}
	return true
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	clrfIdx := bytes.Index(data, crlf)
	switch clrfIdx {
	case -1:
		return 0, false, nil
	case 0:
		return 0, true, nil
	}

	header := data[:clrfIdx]
	headerSplitterIdx := bytes.Index(header, []byte(":"))
	if headerSplitterIdx == -1 {
		return 0, false, fmt.Errorf("header is malfared")
	}
	key, value := string(header[:headerSplitterIdx]), string(header[headerSplitterIdx+1:])
	if strings.HasSuffix(key, " ") {
		return 0, false, fmt.Errorf("%s header is corrupted. Found extra space in the key", key)
	}
	key = strings.TrimSpace(key)
	key = strings.ToLower(key)
	if !isToken(key) {
		return 0, false, fmt.Errorf("key contains incorrect symbols")
	}

	value = strings.TrimSpace(value)
	h.Set(key, value)
	return clrfIdx + len(crlf), false, nil
}
