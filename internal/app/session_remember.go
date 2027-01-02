package app

import (
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/sessions"
)

// "Stay signed in": such a session's cookie lasts SessionRememberAge from the last visit
// instead of SessionMaxAge, and it ends when the account's password changes. The session
// value is the Unix time it was signed in, which is what the password check compares.
const rememberKey = "remember"

// sessionStore is the cookie store that gives a remembered session its longer cookie on
// every read, so that each handler's plain session.Save keeps it.
type sessionStore struct{ *sessions.CookieStore }

func (s *sessionStore) Get(r *http.Request, name string) (*sessions.Session, error) {
	return sessions.GetRegistry(r).Get(s, name)
}

func (s *sessionStore) New(r *http.Request, name string) (*sessions.Session, error) {
	session, err := s.CookieStore.New(r, name)
	if _, ok := session.Values[rememberKey].(int64); ok {
		session.Options.MaxAge = SessionRememberAge
	}
	return session, err
}

// setRemembered marks or unmarks the session; the caller saves it.
func setRemembered(session *sessions.Session, on bool) {
	if on {
		session.Values[rememberKey] = time.Now().Unix()
		session.Options.MaxAge = SessionRememberAge
		return
	}
	delete(session.Values, rememberKey)
	session.Options.MaxAge = SessionMaxAge
}

func isRemembered(session *sessions.Session) bool {
	_, ok := session.Values[rememberKey].(int64)
	return ok
}

// rememberedStillValid is false for a remembered session older than the password.
func rememberedStillValid(session *sessions.Session, userID int) bool {
	since, ok := session.Values[rememberKey].(int64)
	return !ok || jwtSubjectStillValid(userID, jwt.NewNumericDate(time.Unix(since, 0)))
}
