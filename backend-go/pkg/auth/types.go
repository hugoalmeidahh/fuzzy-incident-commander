package auth

type TokenPayload struct {
	UserID          int64  `json:"user_id"`
	Email           string `json:"email"`
	AccountID       int64  `json:"account_id"`
	FingerprintHash string `json:"fingerprint_hash"`
}
