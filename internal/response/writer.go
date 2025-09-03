package response

import (
	"fmt"
	"io"

	"github.com/R0Xps/httpfromtcp/internal/headers"
)

type writerStatus int

const (
	writerStateStatusLine writerStatus = iota
	writerStateHeaders
	writerStateBody
	writerStateTrailers
)

type Writer struct {
	writer      io.Writer
	writerState writerStatus
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		writer:      w,
		writerState: writerStateStatusLine,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.writerState != writerStateStatusLine {
		return fmt.Errorf("cannot write status line in state: %v", w.writerState)
	}
	defer func() { w.writerState = writerStateHeaders }()

	_, err := w.writer.Write([]byte(getStatusLine(statusCode)))
	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.writerState != writerStateHeaders {
		return fmt.Errorf("cannot write headers in state: %v", w.writerState)
	}
	defer func() { w.writerState = writerStateBody }()

	for k, v := range headers {
		_, err := w.writer.Write([]byte(fmt.Sprintf("%s: %s\r\n", k, v)))
		if err != nil {
			return err
		}
	}
	_, err := w.writer.Write([]byte("\r\n"))
	return err
}

func (w *Writer) WriteBody(b []byte) (int, error) {
	if w.writerState != writerStateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.writerState)
	}
	defer func() { w.writerState = writerStateTrailers }()

	return w.writer.Write(b)
}

func (w *Writer) WriteChunkedBody(b []byte) (int, error) {
	if w.writerState != writerStateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.writerState)
	}

	chunkSize := len(b)
	nTotal := 0
	n, err := fmt.Fprintf(w.writer, "%x\r\n", chunkSize)
	nTotal += n
	if err != nil {
		return nTotal, err
	}

	n, err = w.writer.Write(b)
	nTotal += n
	if err != nil {
		return nTotal, err
	}

	n, err = fmt.Fprint(w.writer, "\r\n")
	nTotal += n
	return nTotal, err
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.writerState != writerStateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.writerState)
	}
	defer func() { w.writerState = writerStateTrailers }()

	return fmt.Fprint(w.writer, "0\r\n\r\n")
}

func (w *Writer) WriteTrailers(headers headers.Headers) error {
	if w.writerState != writerStateTrailers {
		return fmt.Errorf("cannot write trailers in state: %v", w.writerState)
	}

	for k, v := range headers {
		_, err := w.writer.Write([]byte(fmt.Sprintf("%s: %s\r\n", k, v)))
		if err != nil {
			return err
		}
	}
	_, err := w.writer.Write([]byte("\r\n"))
	return err
}
