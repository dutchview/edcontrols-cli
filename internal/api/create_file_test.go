package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The signed URL of an upload goes in the body: a query string ends up in the access log of every proxy.
func TestCreateFileSendsTheSignedURLInTheBody(t *testing.T) {
	const signed = "https://bucket.example/plan.pdf?X-Amz-Expires=3600&X-Amz-Signature=abc"
	var query string
	var body map[string]interface{}
	client := &Client{email: "user@example.com", httpClient: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		answer := `{"code":200,"message":"OK"}`
		if r.Method == http.MethodGet {
			answer = `{"projects":{"nl_test":{"projectId":"nl_test","couchDbId":"P1"}}}`
		} else {
			query = r.URL.RawQuery
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(answer)), Header: http.Header{}}, nil
	})}}

	if _, err := client.CreateFile(CreateFileOptions{Database: "nl_test", FileName: "plan.pdf", UploadedName: "plan-1.pdf", FileURL: signed}); err != nil {
		t.Fatal(err)
	}
	if query != "uploadedName=plan-1.pdf" {
		t.Errorf("query = %q", query)
	}
	if body["fileUrl"] != signed {
		t.Errorf("fileUrl in the body = %v", body["fileUrl"])
	}
}
