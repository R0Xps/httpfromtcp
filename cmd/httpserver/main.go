package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/R0Xps/httpfromtcp/internal/request"
	"github.com/R0Xps/httpfromtcp/internal/response"
	"github.com/R0Xps/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}

func handler(w *response.Writer, r *request.Request) {
	if strings.HasPrefix(r.RequestLine.RequestTarget, "/httpbin") {
		proxyHandler(w, r)
		return
	}

	if r.RequestLine.RequestTarget == "/video" {
		videoHandler(w)
		return
	}

	if r.RequestLine.RequestTarget == "/yourproblem" {
		handler400(w)
		return
	}

	if r.RequestLine.RequestTarget == "/myproblem" {
		handler500(w)
		return
	}

	handler200(w)
}

func videoHandler(w *response.Writer) {
	file, err := os.ReadFile("assets/vim.mp4")
	if err != nil {
		log.Println("Error reading video file:", err)
		handler500(w)
		return
	}

	w.WriteStatusLine(response.StatusOK)
	headers := response.GetDefaultHeaders(-1)
	headers.Set("Content-Type", "video/mp4")
	w.WriteHeaders(headers)
	w.WriteBody(file)
}

func proxyHandler(w *response.Writer, r *request.Request) {
	target := strings.TrimPrefix(r.RequestLine.RequestTarget, "/httpbin")
	url := "https://httpbin.org" + target
	res, err := http.Get(url)
	if err != nil {
		log.Printf("Error downloading %s: %v\n", target, err)
		handler500(w)
		return
	}
	defer res.Body.Close()

	w.WriteStatusLine(response.StatusOK)
	headers := response.GetDefaultHeaders(-1)
	headers.Add("Transfer-Encoding", "chunked")
	headers.Add("Trailer", "X-Content-SHA256, X-Content-Length")
	w.WriteHeaders(headers)

	const maxChunkSize = 1024
	buf := make([]byte, maxChunkSize)

	fullBody := make([]byte, 0)

	for {
		n, err := res.Body.Read(buf)
		fmt.Println("Read", n, "bytes")
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Println("Error reading response body:", err)
			return
		}

		if n > 0 {
			n, err = w.WriteChunkedBody(buf[:n])
			if err != nil {
				log.Println("Error writing chunked body: ", err)
				break
			}
			fullBody = append(fullBody, buf[:n]...)
		}
	}

	_, err = w.WriteChunkedBodyDone()
	if err != nil {
		log.Println("Error writing chunked body done:", err)
		return
	}

	trailers := response.GetEmptyHeaders()
	hash := fmt.Sprintf("%x", sha256.Sum256(fullBody))
	trailers.Set("X-Content-SHA256", hash)
	trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(fullBody)))

	err = w.WriteTrailers(trailers)
	if err != nil {
		log.Println("Error writing trailers:", err)
	}
}

func handler200(w *response.Writer) {
	w.WriteStatusLine(response.StatusOK)
	body := []byte(`<html>
<head>
<title>200 OK</title>
</head>
<body>
<h1>Success!</h1>
<p>Your request was an absolute banger.</p>
</body>
</html>
`)
	h := response.GetDefaultHeaders(len(body))
	h.Set("Content-Type", "text/html")
	w.WriteHeaders(h)
	w.WriteBody(body)

}

func handler400(w *response.Writer) {
	w.WriteStatusLine(response.StatusBadRequest)
	body := []byte(`<html>
<head>
<title>400 Bad Request</title>
</head>
<body>
<h1>Bad Request</h1>
<p>Your request honestly kinda sucked.</p>
</body>
</html>
`)
	h := response.GetDefaultHeaders(len(body))
	h.Set("Content-Type", "text/html")
	w.WriteHeaders(h)
	w.WriteBody(body)
}

func handler500(w *response.Writer) {
	w.WriteStatusLine(response.StatusInternalServerError)
	body := []byte(`<html>
<head>
<title>500 Internal Server Error</title>
</head>
<body>
<h1>Internal Server Error</h1>
<p>Okay, you know what? This one is on me.</p>
</body>
</html>
`)
	h := response.GetDefaultHeaders(len(body))
	h.Set("Content-Type", "text/html")
	w.WriteHeaders(h)
	w.WriteBody(body)
}
