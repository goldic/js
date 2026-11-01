package js

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/textproto"
	url2 "net/url"
	"os"
	"path/filepath"
	"strings"
)

// HTTPError is an error caused by an unsuccessful HTTP response status.
type HTTPError interface {
	error
	// StatusCode returns the HTTP response status code.
	StatusCode() int
}

// HTTPClient is the client used by Request and the HTTP convenience functions.
// Configure it before making requests; do not reassign it concurrently with requests.
var HTTPClient = http.DefaultClient

const http2Proto = "http2:"

var http2Transport = &http.Transport{ // use HTTP/2
	TLSNextProto: make(map[string]func(string, *tls.Conn) http.RoundTripper),
}

// Load performs an HTTP GET and parses the response body as JSON.
func Load(url string) (Value, error) {
	return RequestValue(http.MethodGet, url, nil, nil)
}

// LoadObject performs an HTTP GET, parses JSON, and converts the result to an Object.
func LoadObject(url string) (Object, error) {
	v, err := Load(url)
	return v.Object(), err
}

// PostData sends an HTTP POST using the body encoding rules of Request
// and parses the response as JSON.
func PostData(url string, jsonPostData any) (Value, error) {
	return RequestValue(http.MethodPost, url, nil, jsonPostData)
}

// RequestValue sends a request using Request and parses the response as JSON.
// HTTP and decoding errors are returned; HTTP errors may be wrapped.
func RequestValue(method, url string, headers Object, body any) (val Value, err error) {
	defer catch(&err)
	return Parse(must(Request(method, url, headers, body)))
}

// Request sends an HTTP request and returns its decoded response body.
// An empty method selects GET without a body or POST with a body.
// Bodies of type url.Values are form-encoded; strings, bytes, and readers are
// sent directly; other bodies are JSON-encoded. Headers override the defaults.
// Responses support gzip and deflate decoding. After reading the body, any
// status other than 200 returns both the body and an HTTPError. Transport,
// encoding, and decoding failures may return other error types.
// Appending #trace to the URL logs request and response details, including body data.
func Request(method, url string, headers Object, body any) (data []byte, err error) {
	defer catch(&err)

	client := HTTPClient
	if strings.HasPrefix(url, http2Proto) {
		c2 := *client // copy client
		c2.Transport = http2Transport
		client, url = &c2, "https:"+strings.TrimPrefix(url, http2Proto)
	}
	trace := strings.HasSuffix(url, "#trace")
	url = strings.TrimSuffix(url, "#trace")
	var contType = ""
	var reqBody io.Reader
	if !isNil(body) {
		if method == "" {
			method = http.MethodPost
		}
		switch v := body.(type) {
		case url2.Values:
			reqBody, contType = bytes.NewBufferString(v.Encode()), "application/x-www-form-urlencoded"
		case io.Reader:
			reqBody = v
		case []byte:
			reqBody = bytes.NewBuffer(v)
		case string:
			reqBody = bytes.NewBufferString(v)
		default:
			reqBody, contType = bytes.NewBuffer(must(json.Marshal(body))), "application/json"
		}
	}
	if method == "" {
		method = http.MethodGet
	}
	req := must(http.NewRequest(method, url, reqBody))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	if contType != "" {
		req.Header.Set("Content-Type", contType)
	}
	if headers != nil {
		for name := range headers {
			if v := headers.Get(name); v.IsArray() {
				req.Header[textproto.CanonicalMIMEHeaderKey(name)] = v.Array().Strings()
			} else {
				req.Header.Set(name, headers.GetStr(name))
			}
		}
	}
	if trace {
		log.Printf("js> %s %s %s %s", req.Proto, method, url, encHeader(req.Header))
		if !isNil(reqBody) {
			log.Printf("js> http-Request-Body: %s", reqBody)
		}
	}
	resp := must(client.Do(req))
	defer resp.Body.Close()
	if trace {
		log.Printf("js> http-Response: %v `%v` %s", resp.StatusCode, resp.Status, encHeader(resp.Header))
	}
	var respReader io.ReadCloser
	switch resp.Header.Get("Content-Encoding") {
	case "":
		respReader = resp.Body
	case "gzip":
		respReader = must(gzip.NewReader(resp.Body))
		defer respReader.Close()
	case "deflate":
		respReader = flate.NewReader(resp.Body)
		defer respReader.Close()
	//case "br":
	//	respReader = must(brotli.NewReader(resp.Body, nil))
	//	defer respReader.Close()
	//case "compress": ...
	//case "sdch": ...
	default:
		check(fmt.Errorf("js.Request: Unknown Content-Encoding `%s`", resp.Header.Get("Content-Encoding")))
	}
	data = readAll(respReader)
	if trace {
		log.Printf("js> http-Response:\n%s", string(data))
	}
	if resp.StatusCode != 200 {
		return data, &httpError{statusCode: resp.StatusCode, status: resp.Status, body: string(data)}
	}
	return
}

// PostMultipart sends form fields and local files as multipart/form-data
// and parses the response as JSON. The files map associates field names with
// local file paths. An empty method defaults to POST.
func PostMultipart(method, url string, headers Object, params Object, files map[string]string) (res Value, err error) {
	defer catch(&err)
	contType, body := makeMultipartBody(params, files)
	headers = headers.Set("Content-Type", contType)
	return RequestValue(method, url, headers, body)
}

func encHeader(h http.Header) (res string) {
	for name, vv := range h {
		for _, v := range vv {
			res += fmt.Sprintf("\n - %s: %s", name, v)
		}
	}
	return
}

func makeMultipartBody(params Object, files map[string]string) (contType string, body io.Reader) {
	b := bytes.NewBuffer(nil)
	w := multipart.NewWriter(b)
	if params != nil {
		for key, value := range params {
			part := must(w.CreateFormField(key))
			must(part.Write([]byte(ToStr(value))))
		}
	}
	if files != nil {
		for key, filePath := range files {
			file := must(os.Open(filePath))
			defer file.Close()
			part := must(w.CreateFormFile(key, filepath.Base(file.Name())))
			must(io.Copy(part, file))
		}
	}
	check(w.Close())
	return w.FormDataContentType(), b
}

type httpError struct {
	statusCode int
	status     string
	body       string
}

// Error returns the response status and body as a diagnostic message.
func (err *httpError) Error() string {
	return fmt.Sprintf("js> http-ERROR: StatusCode=%v `%s` RESPONSE: %s", err.statusCode, err.status, err.body)
}

// StatusCode returns the HTTP response status code.
func (err *httpError) StatusCode() int {
	return err.statusCode
}

// IsHTTPError reports whether err or a wrapped error implements HTTPError.
func IsHTTPError(err error) bool {
	var httpErr HTTPError
	return errors.As(err, &httpErr)
}

// HTTPStatusCode returns 200 for nil, the status code of an HTTPError
// found in the error chain, or 500 for any other error.
func HTTPStatusCode(err error) int {
	if err == nil {
		return http.StatusOK
	}
	var httpErr HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.StatusCode()
	}
	return http.StatusInternalServerError
}
