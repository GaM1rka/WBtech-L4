package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type Handler struct{}

var jsonContentType = []string{"application/json"}

type errorResponse struct {
	Error string `json:"error"`
}

func (h Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h Handler) Sum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid body"})
		return
	}

	result, count, err := sumNumbers(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
		return
	}

	writeSumResponse(w, result, count)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header()["Content-Type"] = jsonContentType
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeSumResponse(w http.ResponseWriter, result, count int) {
	var buffer [64]byte
	body := buffer[:0]
	body = append(body, `{"result":`...)
	body = strconv.AppendInt(body, int64(result), 10)
	body = append(body, `,"count":`...)
	body = strconv.AppendInt(body, int64(count), 10)
	body = append(body, '}')

	w.Header()["Content-Type"] = jsonContentType
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func sumNumbers(body []byte) (int, int, error) {
	key := []byte(`"numbers"`)
	keyIndex := bytes.Index(body, key)
	if keyIndex == -1 {
		return 0, 0, fmt.Errorf("numbers field not found")
	}

	arrayStart := bytes.IndexByte(body[keyIndex+len(key):], '[')
	if arrayStart == -1 {
		return 0, 0, fmt.Errorf("numbers array not found")
	}
	pos := keyIndex + len(key) + arrayStart + 1

	result := 0
	count := 0
	expectNumber := true
	for pos < len(body) {
		pos = skipSpaces(body, pos)
		if pos >= len(body) {
			return 0, 0, fmt.Errorf("unexpected end of body")
		}
		if body[pos] == ']' {
			if expectNumber && count > 0 {
				return 0, 0, fmt.Errorf("number expected")
			}
			return result, count, nil
		}

		value, next, err := parseInt(body, pos)
		if err != nil {
			return 0, 0, err
		}
		result += value
		count++
		expectNumber = false

		pos = skipSpaces(body, next)
		if pos >= len(body) {
			return 0, 0, fmt.Errorf("unexpected end of body")
		}
		switch body[pos] {
		case ',':
			pos++
			expectNumber = true
		case ']':
			return result, count, nil
		default:
			return 0, 0, fmt.Errorf("unexpected character %q", body[pos])
		}
	}

	return 0, 0, fmt.Errorf("numbers array is not closed")
}

func skipSpaces(body []byte, pos int) int {
	for pos < len(body) {
		switch body[pos] {
		case ' ', '\n', '\r', '\t':
			pos++
		default:
			return pos
		}
	}
	return pos
}

func parseInt(body []byte, pos int) (int, int, error) {
	sign := 1
	if pos < len(body) && body[pos] == '-' {
		sign = -1
		pos++
	}
	if pos >= len(body) || body[pos] < '0' || body[pos] > '9' {
		return 0, 0, fmt.Errorf("number expected")
	}

	value := 0
	for pos < len(body) && body[pos] >= '0' && body[pos] <= '9' {
		value = value*10 + int(body[pos]-'0')
		pos++
	}

	return sign * value, pos, nil
}
