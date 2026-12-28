package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type user struct{ ID, Role string }
type session struct {
	user
	expires time.Time
}
type auth struct {
	local    string
	desktop  string
	roles    map[string]string
	managed  map[string]string
	oauth    oauth2.Config
	mu       sync.Mutex
	sessions map[string]session
}

func newAuth() (*auth, error) {
	a := &auth{roles: map[string]string{}, sessions: map[string]session{}, local: os.Getenv("WOLF_TOKEN")}
	if a.local != "" && len(a.local) < 32 {
		return nil, errors.New("use at least 32 random characters for WOLF_TOKEN")
	}
	if os.Getenv("WOLF_DESKTOP") == "1" {
		if a.local == "" || os.Getenv("GITHUB_CLIENT_ID") != "" || os.Getenv("WOLF_ORIGIN") != "" {
			return nil, errors.New("desktop mode requires a local token and no public origin or OAuth")
		}
		a.desktop = rand.Text()
	}
	if os.Getenv("GITHUB_CLIENT_ID") != "" {
		origin := os.Getenv("WOLF_ORIGIN")
		if a.local != "" {
			return nil, errors.New("GitHub login cannot be combined with a privileged local token")
		}
		u, e := url.Parse(origin)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.TrimSuffix(origin, "/") != "https://"+u.Host || os.Getenv("GITHUB_CLIENT_SECRET") == "" {
			return nil, errors.New("missing HTTPS origin or OAuth secret")
		}
		a.oauth = oauth2.Config{ClientID: os.Getenv("GITHUB_CLIENT_ID"), ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"), Endpoint: github.Endpoint, RedirectURL: strings.TrimSuffix(origin, "/") + "/auth/callback"}
		for _, row := range strings.Split(os.Getenv("WOLF_USERS"), ",") {
			id, role, _ := strings.Cut(row, ":")
			if n, err := strconv.ParseInt(id, 10, 64); err != nil || n <= 0 || strconv.FormatInt(n, 10) != id || a.roles[id] != "" || !(role == "admin" || role == "analyst" || role == "viewer") {
				return nil, errors.New("WOLF_USERS requires GitHub numeric IDs and roles")
			}
			a.roles[id] = role
		}
	}
	if a.oauth.ClientID == "" && (os.Getenv("WOLF_ORIGIN") != "" || os.Getenv("GITHUB_CLIENT_SECRET") != "") {
		return nil, errors.New("incomplete GitHub configuration")
	}
	if a.local == "" && a.oauth.ClientID == "" {
		return nil, errors.New("set WOLF_TOKEN or configure GitHub OAuth")
	}
	return a, nil
}
func cookie(w http.ResponseWriter, name, v string, ttl int) {
	http.SetCookie(w, &http.Cookie{Name: "__Host-wolf-" + name, Value: v, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: ttl})
}
func readCookie(r *http.Request, name string) string {
	c, e := r.Cookie("__Host-wolf-" + name)
	if e != nil {
		return ""
	}
	return c.Value
}
func (a *auth) identity(r *http.Request) user {
	if a.desktop != "" && directDesktop(r) {
		if c, err := r.Cookie("wolf-desktop"); err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(a.desktop)) == 1 {
			return user{"local", "admin"}
		}
	}
	if a.local != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+a.local)) == 1 {
		return user{"local", "admin"}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[readCookie(r, "session")]
	if time.Now().Before(s.expires) {
		return s.user
	}
	return user{}
}
func (a *auth) login(w http.ResponseWriter, r *http.Request) {
	state, v := rand.Text(), oauth2.GenerateVerifier()
	cookie(w, "login", state+"."+v, 600)
	http.Redirect(w, r, a.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(v)), 302)
}
func (a *auth) callback(w http.ResponseWriter, r *http.Request) {
	state, v, ok := strings.Cut(readCookie(r, "login"), ".")
	cookie(w, "login", "", -1)
	if !ok || state == "" || v == "" || state != r.FormValue("state") || r.FormValue("code") == "" {
		fail(w, 403, "invalid state")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	token, err := a.oauth.Exchange(ctx, r.FormValue("code"), oauth2.VerifierOption(v))
	if err != nil {
		fail(w, 403, "oauth failed")
		return
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	resp, err := a.oauth.Client(ctx, token).Do(req)
	if err != nil {
		fail(w, 502, "github unavailable")
		return
	}
	defer resp.Body.Close()
	var profile struct{ ID int64 }
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&profile) != nil {
		fail(w, 403, "invalid profile")
		return
	}
	id := strconv.FormatInt(profile.ID, 10)
	key := a.signIn(id)
	if key == "" {
		fail(w, 403, "not invited")
		return
	}
	cookie(w, "session", key, 28800)
	http.Redirect(w, r, "/", 303)
}

func (a *auth) signIn(id string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	role := a.roles[id]
	if role == "" && a.oauth.ClientID != "" {
		role = a.managed[id]
	}
	if role == "" {
		return ""
	}
	key := rand.Text()
	for k, s := range a.sessions {
		if time.Now().After(s.expires) || s.ID == id {
			delete(a.sessions, k)
		}
	}
	a.sessions[key] = session{user{id, role}, time.Now().Add(8 * time.Hour)}
	return key
}

func (a *auth) team() map[string]string {
	a.mu.Lock()
	defer a.mu.Unlock()
	members := map[string]string{}
	if a.oauth.ClientID != "" {
		for id, role := range a.managed {
			members[id] = role
		}
	}
	for id, role := range a.roles {
		members[id] = role
	}
	return members
}
