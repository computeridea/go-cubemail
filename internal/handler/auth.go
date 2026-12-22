package handler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"go-cubemail/internal/config"
	"go-cubemail/internal/imap"
	"go-cubemail/internal/session"
	"github.com/labstack/echo/v5"
)

// rememberCookieMaxAge is the cookie lifetime for a "stay signed in" login (30 days).
const rememberCookieMaxAge = 30 * 24 * 60 * 60

// AuthHandler handles user authentication: login, logout, session introspection, and IMAP quota.
type AuthHandler struct {
	cfg *config.Config
}

// DoLogin godoc
// @Summary      Authenticate user
// @Description  Logs in a user using their IMAP credentials and sets a secure session cookie.
// @Tags         auth
// @Accept       x-www-form-urlencoded
// @Produce      json
// @Param        username   formData  string  true  "Email address of the user"
// @Param        password   formData  string  true  "Password of the user"
// @Param        imap_host  formData  string  false "Optional custom IMAP host (defaults to server config)"
// @Success      200  {object}  map[string]string "Success response containing username"
// @Failure      400  {object}  map[string]string "Required parameters missing or too long"
// @Failure      401  {object}  map[string]string "Invalid credentials or IMAP server unreachable"
// @Failure      500  {object}  map[string]string "Session error"
// @Router       /auth/login [post]
func (h *AuthHandler) DoLogin(c *echo.Context) error {
	imapHost := c.FormValue("imap_host")
	username := strings.TrimSpace(c.FormValue("username"))
	password := c.FormValue("password")
	remember := c.FormValue("remember") == "1" || strings.EqualFold(c.FormValue("remember"), "true")
	// redirect=1: browser login from a native form. The response is a redirect, so Chrome sees
	// the navigation after the login form and can offer to save the password.
	redirectMode := c.FormValue("redirect") == "1"
	loginFailed := func(status int, msg string) error {
		if redirectMode {
			return c.Redirect(http.StatusSeeOther, "/?login_error=1")
		}
		return c.JSON(status, map[string]string{"error": msg})
	}

	// Input validation: reject obviously bad inputs early
	if username == "" || password == "" {
		return loginFailed(http.StatusBadRequest, "Servono nome utente e password.")
	}
	if len(username) > 254 || len(password) > 512 {
		return loginFailed(http.StatusBadRequest, "Dati troppo lunghi.")
	}

	if imapHost == "" {
		imapHost = h.cfg.IMAP.Host
	}

	conn, err := imap.Connect(
		imapHost,
		h.cfg.IMAP.Port,
		h.cfg.IMAP.TLS,
		time.Duration(h.cfg.IMAP.TimeoutSec)*time.Second,
		username,
		password,
		h.cfg.Server.Debug,
	)
	if err != nil {
		c.Logger().Error("IMAP Login failed", "user", username, "host", imapHost, "port", h.cfg.IMAP.Port, "error", err)
		return loginFailed(http.StatusUnauthorized, "Credenziali non valide o server non raggiungibile.")
	}
	conn.EnsureSystemFolders()
	conn.Close()

	sessID := newSessionID()
	s := &session.IMAPSession{
		IMAPHost: imapHost,
		IMAPPort: h.cfg.IMAP.Port,
		Username: username,
		Remember: remember,
	}
	if err := s.SetPassword(password, h.cfg.Server.SecretKey); err != nil {
		return loginFailed(http.StatusInternalServerError, "Errore di sessione.")
	}
	session.Set(sessID, s)

	maxAge := h.cfg.Session.MaxAge
	if remember && maxAge < rememberCookieMaxAge {
		maxAge = rememberCookieMaxAge
	}
	c.SetCookie(&http.Cookie{
		Name:     h.cfg.Session.Name,
		Value:    sessID,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: h.cfg.Session.HTTPOnly,
		Secure:   h.cfg.Session.Secure,
		SameSite: http.SameSiteStrictMode,
	})
	if redirectMode {
		return c.Redirect(http.StatusSeeOther, "/")
	}
	return c.JSON(http.StatusOK, map[string]string{"username": username})
}

// DoLogout godoc
// @Summary      Log out user
// @Description  Invalidates the user's active session and deletes the session cookie.
// @Tags         auth
// @Produce      json
// @Success      200  {object}  map[string]bool "Success status"
// @Router       /auth/logout [post]
func (h *AuthHandler) DoLogout(c *echo.Context) error {
	cookie, err := c.Cookie(h.cfg.Session.Name)
	if err == nil {
		session.Delete(cookie.Value)
	}
	c.SetCookie(&http.Cookie{
		Name:     h.cfg.Session.Name,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		SameSite: http.SameSiteStrictMode,
	})
	return c.JSON(http.StatusOK, map[string]bool{"ok": true})
}

// Me godoc
// @Summary      Current user profile
// @Description  Returns the active session username and global UI date/time format.
// @Tags         auth
// @Produce      json
// @Success      200  {object}  map[string]string "Session details containing username and datetime_format"
// @Security     CookieAuth
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c *echo.Context) error {
	s := c.Get("imap_session").(*session.IMAPSession)
	return c.JSON(http.StatusOK, map[string]string{
		"username":        s.Username,
		"datetime_format": h.cfg.UI.DatetimeFormat,
	})
}

// Quota godoc
// @Summary      IMAP storage quota
// @Description  Fetches the user's active IMAP mailbox storage usage and limit in bytes.
// @Tags         auth
// @Produce      json
// @Success      200  {object}  map[string]int64 "Quota details containing used and limit bytes"
// @Security     CookieAuth
// @Router       /auth/quota [get]
func (h *AuthHandler) Quota(c *echo.Context) error {
	s := c.Get("imap_session").(*session.IMAPSession)
	pass, err := s.Password(h.cfg.Server.SecretKey)
	if err != nil {
		return err
	}
	conn, err := imap.Connect(s.IMAPHost, h.cfg.IMAP.Port, h.cfg.IMAP.TLS,
		time.Duration(h.cfg.IMAP.TimeoutSec)*time.Second, s.Username, pass, h.cfg.Server.Debug)
	if err != nil {
		return err
	}
	defer conn.Close()

	q, err := conn.GetQuota()
	if err != nil {
		return err
	}
	if q == nil {
		return c.JSON(http.StatusOK, map[string]int64{"used": 0, "limit": 0})
	}
	return c.JSON(http.StatusOK, map[string]int64{"used": q.UsageBytes, "limit": q.LimitBytes})
}

// newSessionID generates a cryptographically random 16-byte session identifier as hex.
func newSessionID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
