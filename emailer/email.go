// Package emailer is the Emailer: an HTTP service that accepts an email request and logs it.
// It mirrors the Java and Node Emailer demos.
package emailer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// Email is the request body. A missing or null field is empty.
type Email struct {
	Email   string
	Subject string
	Body    string
}

// ErrMalformedEmail is returned when a request body cannot be read as an Email.
var ErrMalformedEmail = errors.New("malformed email")

var allowedFields = map[string]bool{"email": true, "subject": true, "body": true}

// ParseEmail reads a request body. The body must be a JSON object. Unknown properties are
// rejected. Strings, numbers and booleans are accepted; objects and arrays are not.
func ParseEmail(raw []byte) (Email, error) {
	var fields map[string]any
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&fields); err != nil {
		return Email{}, fmt.Errorf("%w: %v", ErrMalformedEmail, err)
	}
	if fields == nil {
		return Email{}, fmt.Errorf("%w: expected a JSON object", ErrMalformedEmail)
	}
	for name := range fields {
		if !allowedFields[name] {
			return Email{}, fmt.Errorf("%w: unrecognised property %q", ErrMalformedEmail, name)
		}
	}
	var email Email
	var err error
	if email.Email, err = scalar(fields, "email"); err != nil {
		return Email{}, err
	}
	if email.Subject, err = scalar(fields, "subject"); err != nil {
		return Email{}, err
	}
	if email.Body, err = scalar(fields, "body"); err != nil {
		return Email{}, err
	}
	return email, nil
}

func scalar(fields map[string]any, name string) (string, error) {
	switch value := fields[name].(type) {
	case nil:
		return "", nil
	case string:
		return value, nil
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64), nil
	case bool:
		return strconv.FormatBool(value), nil
	default:
		return "", fmt.Errorf("%w: property %q must be a scalar value", ErrMalformedEmail, name)
	}
}
