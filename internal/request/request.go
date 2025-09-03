package request

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"httpy/internal/headers"
)

type RequestState int

const (
	bufferSize int = 8
	crlf           = "\r\n"
)

const (
	RequestInitialized    RequestState = 0
	RequestParsingHeaders RequestState = 1
	RequestDone           RequestState = 2
)

type Request struct {
	RequestLine RequestLine
	State       RequestState
	Headers     headers.Headers
}

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

func newRequest() *Request {
	return &Request{
		State:   RequestInitialized,
		Headers: headers.NewHeaders(),
	}
}

func parseRequestLine(request string) (*RequestLine, int, error) {
	endOfLine := strings.Index(request, crlf)
	if endOfLine == -1 {
		return nil, 0, nil
	}
	requestLine := request[:endOfLine]
	parts := strings.Split(requestLine, " ")
	partsLen := len(parts)
	if partsLen != 3 {
		return nil, 0, fmt.Errorf("request line is not correct. Request line should contains 3 parts instead of %d", partsLen)
	}
	method, target, version := parts[0], parts[1], parts[2]
	version = version[len(version)-3:]
	for _, v := range method {
		if !(unicode.IsLetter(v) && unicode.IsUpper(v)) {
			return nil, 0, fmt.Errorf("method in the request line should contains non letter character or in the lower case")
		}
	}
	if version != "1.1" {
		return nil, 0, fmt.Errorf("httpy supports only http version 1.1")
	}
	return &RequestLine{
		Method:        method,
		RequestTarget: target,
		HttpVersion:   version,
	}, len(request), nil
}

func extendBuffer(b []byte, readed int) []byte {
	if readed >= len(b) {
		newSize := len(b) * 2
		newBuffer := make([]byte, newSize)
		copy(newBuffer, b)
		b = newBuffer
	}
	return b
}

func shiftBuffer(b []byte, parsedBytes, readed int) []byte {
	if parsedBytes != 0 {
		newB := make([]byte, len(b))
		copy(newB, b[parsedBytes:readed])
		b = newB
	}
	return b
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	r := newRequest()
	b := make([]byte, bufferSize)
	readerIdx := 0
	for {
		n, err := reader.Read(b[readerIdx:])
		if err != nil {
			return nil, fmt.Errorf("can't read from the buffer %s", err)
		}
		readerIdx += n
		b = extendBuffer(b, readerIdx)
		parsedBytes, err := r.parse(b[:readerIdx])
		if err != nil {
			return nil, errors.Join(fmt.Errorf("canot parse request line"), err)
		}
		// If parsed we need to shift data to the start of array
		if parsedBytes != 0 {
			newB := make([]byte, len(b))
			copy(newB, b[parsedBytes:readerIdx])
			b = newB
			readerIdx -= parsedBytes
		}
		if r.State == RequestDone {
			break
		}
	}

	return r, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	var parsedBytes int
	var err error
	switch r.State {
	case RequestInitialized:
		var rl *RequestLine
		rl, parsedBytes, err = parseRequestLine(string(data))
		if parsedBytes != 0 {
			r.RequestLine = *rl
			r.State = RequestParsingHeaders
		}
	case RequestParsingHeaders:
		var done bool
		parsedBytes, done, err = r.Headers.Parse(data)
		if done {
			r.State = RequestDone
		}
	default:
		return -1, fmt.Errorf("request with this status can't be parsed")
	}
	return parsedBytes, err
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesPrased := 0
	var n int
	var err error
	for r.State != RequestDone {
		n, err = r.parseSingle(data[totalBytesPrased:])
		if n == 0 {
			break
		}
		if err != nil {
			return 0, err
		}
		totalBytesPrased += n
	}
	return totalBytesPrased, err
}
