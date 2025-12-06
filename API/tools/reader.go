package tools

import (
	"net/http"
)

func GetRequestBody(r *http.Request) (string, error) {
	body := make([]byte, r.ContentLength)
	_, err := r.Body.Read(body)
	if err != nil && err.Error() != "EOF" {
		return "", err
	}

	return string(body), nil
}
