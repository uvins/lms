package auth

type AuthWithEmailRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthWithPhoneRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_at"`
}

type TokenNotValidError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
