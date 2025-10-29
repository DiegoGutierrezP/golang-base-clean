package utils

import (
	"encoding/json"
	"strings"
)

func StructToMapJSON(obj any) (map[string]any, error) {
	var result map[string]any
	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(jsonBytes, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func MaskEmail(email string) string {
	parts := strings.Split(email, "@")

	if len(parts) != 2 {
		return email
	}

	username := parts[0]
	domain := parts[1]

	if len(username) <= 1 {
		return "***@" + domain
	}

	masked := string(username[0]) + strings.Repeat("*", len(username)-1)
	return masked + "@" + domain

}

func MaskPhone(phone string) string {
	n := len(phone)
	if n <= 4 {
		return strings.Repeat("*", n)
	}
	return strings.Repeat("*", n-4) + phone[n-4:]
}
