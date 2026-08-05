package sessions

import (
	"task-manager/models"
	"crypto/rand"
	"encoding/hex"
)

var Sessions = make(map[string]models.Session)

func GenerateSessionID() (string, error) {
	randomBytes := make([]byte, 32)

	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", err
	}
	
	sessionID = hex.EncodingToString(randomBytes)
	return sessionID, nil
}