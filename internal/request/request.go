package request

import (
	"errors"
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

func parseRequestLine(requestLine string) (RequestLine, error) {
	parsedRequestLine := RequestLine{}
	if requestLine == "" {
		return RequestLine{}, errors.New("must not be empty")
	}
	parts := strings.Split(requestLine, " ")
	if len(parts) != 3 {
		return RequestLine{}, errors.New("must be 3 sections for Request Line")
	}

	for _, r := range parts[0] {
		if r < 'A' || r > 'Z' {
			return RequestLine{}, errors.New("must be upper case char only")
		}
	}
	parsedRequestLine.Method = parts[0]

	parsedRequestLine.RequestTarget = parts[1]

	versionParts := strings.Split(parts[2], "/")
	if len(versionParts) != 2 {
		return RequestLine{}, errors.New("version must only have protocol and version")
	}
	if versionParts[0] != "HTTP" {
		return RequestLine{}, errors.New("must be HTTP")
	}
	if versionParts[1] != "1.1" {
		return RequestLine{}, errors.New("must be version 1.1")
	}
	parsedRequestLine.HttpVersion = versionParts[1]

	return parsedRequestLine, nil

}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := &Request{}

	b, err := io.ReadAll(reader)
	if err != nil {
		return request, err
	}

	requestParts := strings.Split(string(b), "\r\n")
	requestLine, err := parseRequestLine(requestParts[0])
	if err != nil {
		return request, err
	}

	request.RequestLine = requestLine

	return request, nil
}
