package auth

import (
	"net/http"
)

type CookieConfig struct {
	Domain   string
	Path     string
	HttpOnly bool
	Secure   bool
	SameSite http.SameSite
}

func DefaultCookieConfig(domain string) CookieConfig {
	return CookieConfig{
		Domain:   "." + domain,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

type CookieService struct {
	config CookieConfig
}

// NewCookieService manges client cookies
func NewCookieService(config CookieConfig) *CookieService {
	return &CookieService{
		config: config,
	}
}

// SetCookie sets a client cookie
//
// The cookie name, age, and value must be supplied
// Other configurations such as the path, and domain are set when initializing the cookie service
func (s *CookieService) SetCookie(w http.ResponseWriter, name string, maxAge int, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    token,
		Path:     s.config.Path,
		Domain:   s.config.Domain,
		MaxAge:   maxAge,
		HttpOnly: s.config.HttpOnly,
		Secure:   s.config.Secure,
		SameSite: s.config.SameSite,
	})
}

// ClearCookie clears the specified client cookie
func (s *CookieService) ClearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     s.config.Path,
		Domain:   s.config.Domain,
		MaxAge:   -1,
		HttpOnly: s.config.HttpOnly,
		Secure:   s.config.Secure,
		SameSite: s.config.SameSite,
	})
}

// GetCookies gets the value of a client cookie
//
// Returns an empty string and an error if the cookie is not found
func (s *CookieService) GetCookie(r *http.Request, name string) (string, error) {
	cookie, err := r.Cookie(name)
	if err != nil {
		return "", err
	}
	return cookie.Value, nil
}
