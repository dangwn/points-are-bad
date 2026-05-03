package requests

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
)

// Response wraps an HTTP response with scan-once caching.
type Response struct {
	body    io.ReadCloser
	Status  int
	scanned bool
	data    any

	RequestError error
}

func deepCopy(source, destin interface{}) {
	x := reflect.ValueOf(source)
	if x.Kind() == reflect.Ptr {
		starX := x.Elem()
		y := reflect.New(starX.Type())
		y.Elem().Set(starX)
		reflect.ValueOf(destin).Elem().Set(y.Elem())
	}
}

// Scan decodes the response body into dest, caching the result for subsequent calls.
func (r *Response) Scan(dest any) error {
	if r.scanned {
		if reflect.TypeOf(r.data) != reflect.TypeOf(dest) {
			return errors.New("destination type not the same as cache type")
		}
		deepCopy(r.data, dest)
		return nil
	}

	defer func() {
		r.data = dest
		r.scanned = true
		r.body.Close()
	}()

	return json.NewDecoder(r.body).Decode(dest)
}

// Handle checks the status code and optionally scans the body into dest.
func (r *Response) Handle(expectedStatus int, dest ...any) (int, error) {
	if r.RequestError != nil {
		return http.StatusInternalServerError, r.RequestError
	}

	if r.Status != expectedStatus {
		var data map[string]string
		if err := r.Scan(&data); err == nil {
			if msg, ok := data["error"]; ok {
				return r.Status, errors.New(msg)
			}
		}
		return r.Status, errors.New("response did not return expected status")
	}

	if len(dest) == 0 {
		return r.Status, nil
	}

	if err := r.Scan(dest[0]); err != nil {
		return http.StatusInternalServerError, err
	}
	return r.Status, nil
}
