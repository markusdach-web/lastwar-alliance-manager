package app

import (
	"net/http"
	"strings"
)

// profileOnlyRoutes is all a user without view_alliance may call: what the My Profile page
// loads and saves, and the admin's way out of a rank preview. Anything not listed is
// refused, so a new route is closed to these users until it is added here.
var profileOnlyRoutes = map[string]bool{
	"GET /api/profile/me":                       true,
	"PUT /api/profile/me":                       true,
	"GET /api/profile/me/photo":                 true,
	"PUT /api/profile/me/skills":                true,
	"PUT /api/profile/me/teams":                 true,
	"GET /api/profile/me/lineup-suggestions":    true,
	"POST /api/profile/me/lineup-suggestions":   true,
	"DELETE /api/profile/me/lineup-suggestions": true,
	"GET /api/alliance-logo":                    true,
	"GET /api/heroes":                           true, // the lineup's hero list; no member data
	"GET /api/participation/me":                 true,
	"GET /api/settings":                         true, // answered with the profile page's fields alone
	"POST /api/change-password":                 true,
	"POST /api/preview-rank":                    true,
	"DELETE /api/preview-rank":                  true,
	"GET /api/mobile/capabilities":              true,
}

// heroPictureRoute is a hero's picture, which the lineup on My Profile shows.
func heroPictureRoute(r *http.Request) bool {
	return r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/heroes/") && strings.HasSuffix(r.URL.Path, "/picture")
}

// wikiReadRoute is the one opening beyond the own profile: a rank without view_alliance that
// holds view_wiki may read the wiki. The routes' own gate still checks the key.
func wikiReadRoute(r *http.Request) bool {
	return r.Method == http.MethodGet &&
		(r.URL.Path == "/api/wiki" || strings.HasPrefix(r.URL.Path, "/api/wiki/images/"))
}

// hasAllianceAccess reports whether the user may see anything beyond their own profile.
// An account linked to no member has no rank, and so no access.
func hasAllianceAccess(user *AuthUser) bool {
	return userHasPermission(user, "view_alliance")
}

// refuseProfileOnly answers 403 and returns true when the user is limited to their own
// profile and the route is not part of it. Both the session and the mobile middleware call it.
func refuseProfileOnly(w http.ResponseWriter, r *http.Request, user *AuthUser) bool {
	if profileOnlyRoutes[r.Method+" "+r.URL.Path] || heroPictureRoute(r) || wikiReadRoute(r) || hasAllianceAccess(user) {
		return false
	}
	http.Error(w, "Forbidden: You do not have permission to access this feature.", http.StatusForbidden)
	return true
}
