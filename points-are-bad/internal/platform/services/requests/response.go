package requests

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
)

type Response struct {
	// IO body reader from http response
	body io.ReadCloser
	// Status code of response
	Status int

	// Internal flag to say that the body has already been scanned and should
	// deep copy the existing data
	scanned bool

	// Scanned response body data
	data any

	// Any error returned when building or sending request
	RequestError error
}

// Taken from https://stackoverflow.com/questions/21011023/copy-pointer-values-a-b-in-golang
func deepCopy(source interface{}, destin interface{}) {
	x := reflect.ValueOf(source)
	if x.Kind() == reflect.Ptr {
		starX := x.Elem()
		y := reflect.New(starX.Type())
		starY := y.Elem()
		starY.Set(starX)
		reflect.ValueOf(destin).Elem().Set(y.Elem())
	} else {
		destin = x.Interface()
	}
}

// Method to scan the response body io reader onto a given destination
// If the body has already been scanned, the data is deep copied from
// the internal data store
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

// Handles the created response against an expected status code with option to
// scan the response body against a given destination, and returns a status code
// for the response
func (r *Response) Handle(expectedStatus int, dest ...any) (int, error) {
	// Request errors return internal server errors
	if r.RequestError != nil {
		return http.StatusInternalServerError, r.RequestError
	}

	// If the status is not what it's expecting, check to see if the response body
	// is of the form {"error": string}, and return that message as the error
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
