package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func testData() map[string]string {
	return map[string]string{
		"uuid":   "f9b1e9b3-41fc-4cac-8e5e-e7168fb2bf12",
		"secret": "1234",
	}
}

func TestMakeJwtReturnsSignedString(t *testing.T) {
	testData := testData()
	userId, _ := uuid.Parse(testData["uuid"])
	expiresIn := 3 * time.Hour
	secret := testData["secret"]
	signedToken, err := MakeJWT(userId, secret, expiresIn)
	if err != nil {
		t.Errorf("MakeJWT error: %v\n", err)
		return
	}
	var decodedUuid uuid.UUID
	decodedUuid, err = ValidateJWT(signedToken, secret)
	if err != nil {
		t.Errorf("ValidateJWT error: %v\n", err)
		return
	}
	if decodedUuid != userId {
		t.Errorf("Decoded UUID differs from initial user id:\n    %s != %s\n", decodedUuid.String(), userId.String())
	}
}
