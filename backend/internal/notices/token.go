package notices

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"

	"github.com/google/uuid"
)

// unsubscribeContext keeps a signature made for unsubscribing from being valid
// for anything else signed with the same secret.
const unsubscribeContext = "unsubscribe:"

// UnsubscribeToken signs the link that turns emails off for userID:
// base64url(user id ‖ HMAC-SHA256(secret, "unsubscribe:" ‖ user id)). It is
// stateless, cannot be forged without the secret and carries no email.
func UnsubscribeToken(secret []byte, userID uuid.UUID) string {
	raw := append(userID[:], unsubscribeMAC(secret, userID)...)
	return base64.RawURLEncoding.EncodeToString(raw)
}

// VerifyUnsubscribeToken returns the user id a token was issued for, or
// ErrInvalidToken for a token that is malformed or was not signed with secret.
func VerifyUnsubscribeToken(secret []byte, token string) (uuid.UUID, error) {
	if len(secret) == 0 {
		return uuid.Nil, ErrInvalidToken
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != 16+sha256.Size {
		return uuid.Nil, ErrInvalidToken
	}
	var id uuid.UUID
	copy(id[:], raw[:16])
	if !hmac.Equal(raw[16:], unsubscribeMAC(secret, id)) {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}

func unsubscribeMAC(secret []byte, userID uuid.UUID) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(unsubscribeContext))
	mac.Write(userID[:])
	return mac.Sum(nil)
}
