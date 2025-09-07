package response

import (
	"bytes"
	"fmt"
	"strconv"

	"httpy/internal/headers"
)

type (
	StatusCode  int
	writerState int
)

const (
	StatusCodeOk                 StatusCode = 200
	StatusCodeBadRequest         StatusCode = 400
	StatusCodeInteralServerError StatusCode = 500
)

const (
	writerStateStatusLine = 0
	writerStateHeaders    = 1
	writerStateBody       = 2
)

type Writer struct {
	writerState writerState
	Headers     headers.Headers
	Body        *bytes.Buffer
	Res         *bytes.Buffer
}

func NewWriter() *Writer {
	return &Writer{
		Headers:     headers.NewHeaders(),
		writerState: writerStateStatusLine,
		Res:         &bytes.Buffer{},
		Body:        &bytes.Buffer{},
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.writerState != writerStateStatusLine {
		return fmt.Errorf("incorrect writerState. Probably statusLine is written already")
	}
	var errorName string
	switch statusCode {
	case StatusCodeOk:
		errorName = "OK"
	case StatusCodeBadRequest:
		errorName = "Bad Request"
	case StatusCodeInteralServerError:
		errorName = "Internal Server Errror"
	default:
		errorName = " "
	}
	statusLine := fmt.Sprintf("HTTP/1.1 %d %s\r\n", statusCode, errorName)
	_, err := w.Res.Write([]byte(statusLine))
	w.writerState = writerStateHeaders
	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.writerState != writerStateHeaders {
		return fmt.Errorf("incorrect writerState. You need to write sttatus line first")
	}
	for k, v := range headers {
		_, err := fmt.Fprintf(w.Res, "%s: %s\r\n", k, v)
		if err != nil {
			return err
		}
	}
	w.Res.Write([]byte("\r\n"))
	w.writerState = writerStateBody
	return nil
}

func (w *Writer) WriteBody(body []byte) (int, error) {
	if w.writerState != writerStateBody {
		return 0, fmt.Errorf("incorrect writerState. You need to write headers before writing body")
	}
	written, err := w.Res.Write(body)
	return written, err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return h
}
