package gtranslate

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"testing"
)

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestTranslateHTTPStatus(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	for _, tc := range []struct {
		statuses []int
		want     string
		wantErr  error
	}{
		{[]int{429}, "", errBadRequest},
		{[]int{500}, "", errBadRequest},
		{[]int{403, 403}, "", errBadRequest},
		{[]int{403, 200}, "hello", nil},
	} {
		calls := 0
		http.DefaultTransport = testTransport(func(req *http.Request) (*http.Response, error) {
			status, body := 200, ""
			if req.URL.Path == "/translate_a/single" {
				calls++
				if calls > len(tc.statuses) {
					return nil, fmt.Errorf("unexpected attempt %d", calls)
				}
				status = tc.statuses[calls-1]
				body = `[[["hello"]]]`
			}
			return &http.Response{StatusCode: status, Body: ioutil.NopCloser(strings.NewReader(body))}, nil
		})
		got, err := translate("hola", "es", "en", false, 2, 0)
		if got != tc.want || err != tc.wantErr || calls != len(tc.statuses) {
			t.Errorf("statuses %v: got %q, %v in %d calls", tc.statuses, got, err, calls)
		}
	}
}
