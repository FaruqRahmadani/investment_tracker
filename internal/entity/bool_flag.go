// Package entity defines domain entities used across repositories, services, and handlers.
package entity

import (
	"bytes"
	"encoding/json"
	"strconv"
)

// BoolFlag is a boolean value that can be unmarshaled from multiple JSON representations.
type BoolFlag bool

// UnmarshalJSON accepts booleans, numbers, and string booleans like "true"/"false".
func (b *BoolFlag) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*b = false
		return nil
	}

	if bytes.Equal(data, []byte("true")) || bytes.Equal(data, []byte("false")) {
		var v bool
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*b = BoolFlag(v)
		return nil
	}

	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		if s == "" {
			*b = false
			return nil
		}
		if s == "true" {
			*b = true
			return nil
		}
		if s == "false" {
			*b = false
			return nil
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		*b = n != 0
		return nil
	}

	var n int
	if err := json.Unmarshal(data, &n); err == nil {
		*b = n != 0
		return nil
	}

	var f float64
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	*b = f != 0
	return nil
}
