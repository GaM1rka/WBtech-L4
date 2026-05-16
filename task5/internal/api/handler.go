package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Handler struct{}

type sumResponse struct {
	Result int `json:"result"`
	Count  int `json:"count"`
}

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

	writeJSON(w, http.StatusOK, sumResponse{
		Result: result,
		Count:  count,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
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
