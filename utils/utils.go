package utils

import (
	"fmt"
	"net/http"
	"strings"
)

func GetClientIPAddr(r *http.Request) string {
	ipPort := strings.Split(r.RemoteAddr, ":")
	if len(ipPort) > 0 {
		return ipPort[0]
	}

	return ""
}

func WriteMessage(w http.ResponseWriter, message string) {
	value := fmt.Sprintf(`{"message" : "%s"}`, message)
	w.Header().Add("Content-Type", "application/json")
	w.Write([]byte(value))
}
