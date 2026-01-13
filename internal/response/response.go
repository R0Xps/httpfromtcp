package response

import (
	"fmt"
	"strconv"

	"github.com/R0Xps/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

var statusCodeMessages = map[StatusCode]string{
	StatusOK:                  "OK",
	StatusBadRequest:          "Bad Request",
	StatusInternalServerError: "Internal Server Error",
}

func getStatusLine(code StatusCode) string {
	return fmt.Sprintf("HTTP/1.1 %d %s\r\n", code, statusCodeMessages[code])
}

func GetDefaultHeaders(contentLength int) headers.Headers {
	headers := make(headers.Headers)
	if contentLength != -1 {
		headers.Add("Content-Length", strconv.Itoa(contentLength))
	}
	headers.Add("Connection", "close")
	headers.Add("Content-Type", "text/plain")
	return headers
}

func GetEmptyHeaders() headers.Headers {
	return make(headers.Headers)
}
