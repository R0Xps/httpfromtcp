package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/R0Xps/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, code StatusCode) error {
	switch code {
	case StatusOK:
		w.Write([]byte("HTTP/1.1 200 OK\r\n"))

	case StatusBadRequest:
		w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))

	case StatusInternalServerError:
		w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))

	default:
		w.Write([]byte(fmt.Sprintf("HTTP/1.1 %d \r\n", code)))
	}
	return nil
}

func GetDefaultHeaders(contentLength int) headers.Headers {
	headers := make(headers.Headers)
	headers.Add("Content-Length", strconv.Itoa(contentLength))
	headers.Add("Connection", "close")
	headers.Add("Content-Type", "text/plain")
	return headers
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for key, value := range headers {
		_, err := w.Write([]byte(fmt.Sprintf("%s: %s\r\n", key, value)))
		if err != nil {
			return err
		}
	}

	_, err := w.Write([]byte("\r\n"))
	if err != nil {
		return err
	}

	return nil
}
