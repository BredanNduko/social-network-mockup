package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

var errInvalidID = errors.New("invalid id")

func person3JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func person3Error(w http.ResponseWriter, status int, message string) {
	person3JSON(w, status, map[string]string{"error": message})
}

func person3DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// newPerson3ID produces a UUID-shaped RFC 4122 v4 identifier without adding
// another dependency to the project. Existing repository dependencies can still
// use their own UUID implementation in other packages.
func newPerson3ID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	buf := make([]byte, 36)
	hex.Encode(buf[0:8], b[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], b[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], b[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], b[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], b[10:16])
	return string(buf), nil
}

func person3PathID(path, prefix string) (string, error) {
	if !strings.HasPrefix(path, prefix) {
		return "", errInvalidID
	}
	value := strings.Trim(strings.TrimPrefix(path, prefix), "/")
	if value == "" {
		return "", errInvalidID
	}
	if i := strings.IndexByte(value, '/'); i >= 0 {
		value = value[:i]
	}
	return value, nil
}

func person3PayloadString(payload any) string {
	data, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(data)
}
