package helpers

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

type CursorPagination struct {
	LastCreatedAt time.Time `json:"last_created_at"`
	LastId        string    `json:"last_id"`
}

func EncodeCursorPagination(c CursorPagination) string {
	b, _ := json.Marshal(c)
	return base64.StdEncoding.EncodeToString(b)
}

func DecodeCursorPagination(s string) (CursorPagination, error) {
	if s == "" {
		return CursorPagination{}, nil
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return CursorPagination{}, err
	}
	var c CursorPagination
	return c, json.Unmarshal(raw, &c)
}
