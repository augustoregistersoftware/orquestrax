package loki

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type LokiPayload struct {
	Streams []LokiStream `json:"streams"`
}

type LokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}

type LogEntry struct {
	Timestamp string      `json:"timestamp"`
	Message   string      `json:"message"`
	UserID    int         `json:"user_id,omitempty"`
	Extra     interface{} `json:"extra,omitempty"`
}

func createLokiPayload(level, message, service, endpoint string, userID int, extra interface{}) LokiPayload {
	// Cria log JSON
	logEntry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Message:   message,
		UserID:    userID,
		Extra:     extra,
	}

	logJSON, err := json.Marshal(logEntry)
	if err != nil {
		logJSON = []byte(fmt.Sprintf(`{"message":"%s"}`, message))
	}

	// Monta payload do Loki
	payload := LokiPayload{
		Streams: []LokiStream{
			{
				Stream: map[string]string{
					"job":      service,
					"level":    level,
					"endpoint": endpoint,
					"env":      "production",
				},
				Values: [][]string{
					{fmt.Sprintf("%d", time.Now().UnixNano()), string(logJSON)},
				},
			},
		},
	}

	return payload
}

func SendToLoki(level, message, service, endpoint string, userID int) {
	lokiURL := "http://localhost:3100/loki/api/v1/push"

	extra := map[string]interface{}{
		"extra": "null",
	}
	payload := createLokiPayload(level, message, service, endpoint, userID, extra)

	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Erro ao converter log para JSON: %v", err)
		return
	}

	resp, err := http.Post(lokiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Erro ao enviar log para Loki: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		log.Printf("Erro Loki HTTP %d", resp.StatusCode)
	}
}
