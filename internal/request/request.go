package request

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
)

type RequestStatus int

const (
	bufferSize int = 8
	crlf           = "\r\n"
)

const (
	RequestInitialized RequestStatus = 0
	RequestDone        RequestStatus = 1
)

type Request struct {
	RequestLine RequestLine
	Status      RequestStatus
}

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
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
		return nil, len(request), fmt.Errorf("request line is not correct. Request line should contains 3 parts instead of %d", partsLen)
	}
	method, target, version := parts[0], parts[1], parts[2]
	version = version[len(version)-3:]
	for _, v := range method {
		if !(unicode.IsLetter(v) && unicode.IsUpper(v)) {
			return nil, len(request), fmt.Errorf("method in the request line should contains non letter character or in the lower case")
		}
	}
	if version != "1.1" {
		return nil, len(request), fmt.Errorf("httpy supports only http version 1.1")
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
	r := &Request{
		Status: RequestInitialized,
	}
	b := make([]byte, bufferSize)
	readToIndex := 0
	for {
		n, err := reader.Read(b[readToIndex:])
		if err != nil {
			return nil, fmt.Errorf("can't read from the buffer %s", err)
		}
		readToIndex += n
		b = extendBuffer(b, readToIndex)
		parsedBytes, err := r.parse(b[:readToIndex])
		if err != nil {
			return nil, errors.Join(fmt.Errorf("canot parse request line"), err)
		}
		// NOTE: Probably i need to do here readToIndex -= n after if my buffer is shifted
		b = shiftBuffer(b, parsedBytes, readToIndex)
		if r.Status == RequestDone {
			break
		}
	}

	return r, nil
}

func (r *Request) parse(data []byte) (int, error) {
	if r.Status != RequestInitialized {
		return -1, fmt.Errorf("trying to parse already parsed data or request with incorrect status")
	}
	rl, parsedBytes, err := parseRequestLine(string(data))

	if parsedBytes != 0 {
		r.RequestLine = *rl
		r.Status = RequestDone
	}
	return parsedBytes, err
}
