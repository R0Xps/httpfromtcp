package request

import (
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const CRLF = "\r\n"

func RequestFromReader(r io.Reader) (*Request, error) {
	bytes, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	return parseRequest(bytes)
}

func parseRequest(data []byte) (*Request, error) {
	idx := strings.Index(string(data), CRLF)
	if idx == -1 {
		return nil, fmt.Errorf("invalid request. could not find CRLF")
	}

	requestLineString := string(data[:idx])
	requestLine, err := parseRequestLine(requestLineString)
	if err != nil {
		return nil, err
	}

	request := Request{
		RequestLine: *requestLine,
	}
	return &request, nil
}

func parseRequestLine(line string) (*RequestLine, error) {
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return nil, fmt.Errorf("poorly formatted request-line: %s", line)
	}

	method := parts[0]
	for _, c := range method {
		if c < 'A' || c > 'Z' {
			return nil, fmt.Errorf("invalid method: %s", method)
		}
	}

	target := parts[1]

	versionParts := strings.Split(parts[2], "/")
	if len(versionParts) != 2 {
		return nil, fmt.Errorf("invalid version: %s", parts[2])
	}

	if versionParts[0] != "HTTP" {
		return nil, fmt.Errorf("unrecognized HTTP version: %s", versionParts[0])
	}
	if versionParts[1] != "1.1" {
		return nil, fmt.Errorf("unrecognized HTTP version: %s", versionParts[1])
	}

	requestLine := RequestLine{
		Method:        method,
		RequestTarget: target,
		HttpVersion:   versionParts[1],
	}

	return &requestLine, nil
}
