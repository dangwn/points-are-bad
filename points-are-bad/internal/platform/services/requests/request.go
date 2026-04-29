package requests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
)

func buildRequest(method, url string, data interface{}, headers map[string]string) (*http.Request, error) {
	if _, ok := ValidMethods[method]; !ok {
		return nil, errors.New("not valid http method")
	}

	body, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	var isContentTypeSet bool = false
	for key, value := range headers {
		if strings.ToLower(key) == "content-type" {
			isContentTypeSet = true
		}
		req.Header.Set(key, value)
	}

	// default content type is json
	if data != nil && !isContentTypeSet {
		req.Header.Set("content-type", "application/json")
	}

	return req, nil
}
