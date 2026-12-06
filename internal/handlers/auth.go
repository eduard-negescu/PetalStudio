package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"petalstudio/internal/auth"
	"petalstudio/internal/middleware"
	"petalstudio/internal/models"
	"petalstudio/internal/views"
)

const keyOAuthNext = "oauth_next"

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.URL.Query().Get("next"))
	if middleware.User(r.Context()) != nil {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	d := s.pageData(r)
	d.Title = "Autentificare · PetalStudio"
	s.render(w, r, http.StatusOK, views.LoginPage(d, views.AuthData{
		Next:         next,
		OAuthEnabled: s.oauth.Enabled(),
	}))
}

func (s *Server) loginPost(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.FormValue("next"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	renderErr := func(msg string) {
		d := s.pageData(r)
		d.Title = "Autentificare · PetalStudio"
		s.render(w, r, http.StatusOK, views.LoginPage(d, views.AuthData{
			Next:         next,
			Error:        msg,
			Email:        email,
			OAuthEnabled: s.oauth.Enabled(),
		}))
	}

	if email == "" || password == "" {
		renderErr("Completează emailul și parola.")
		return
	}

	var u models.User
	err := s.db.WithContext(r.Context()).Where("email = ?", email).First(&u).Error
	if err != nil || !auth.CheckPassword(u.PasswordHash, password) {
		renderErr("Email sau parolă greșită.")
		return
	}

	key := s.sm.GetString(r.Context(), auth.KeyCartKey)
	if err := auth.Login(r.Context(), s.sm, u.ID); err != nil {
		renderErr("Sesiunea nu a putut fi creată. Încearcă din nou.")
		return
	}
	s.mergeCarts(r.Context(), u.ID, key)
	s.sm.Remove(r.Context(), auth.KeyCartKey)
	auth.Flash(r.Context(), s.sm, "Bine ai revenit, "+u.FullName+".")
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Server) registerPage(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.URL.Query().Get("next"))
	if middleware.User(r.Context()) != nil {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	d := s.pageData(r)
	d.Title = "Cont nou · PetalStudio"
	s.render(w, r, http.StatusOK, views.RegisterPage(d, views.AuthData{
		Next:         next,
		OAuthEnabled: s.oauth.Enabled(),
	}))
}

func (s *Server) registerPost(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.FormValue("next"))
	fullName := strings.TrimSpace(r.FormValue("full_name"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	renderErr := func(msg string) {
		d := s.pageData(r)
		d.Title = "Cont nou · PetalStudio"
		s.render(w, r, http.StatusOK, views.RegisterPage(d, views.AuthData{
			Next:         next,
			Error:        msg,
			Email:        email,
			FullName:     fullName,
			OAuthEnabled: s.oauth.Enabled(),
		}))
	}

	switch {
	case fullName == "":
		renderErr("Completează numele complet.")
		return
	case !strings.Contains(email, "@") || len(email) < 5:
		renderErr("Introdu o adresă de email validă.")
		return
	case len(password) < 8:
		renderErr("Parola trebuie să aibă cel puțin 8 caractere.")
		return
	}

	var exists int64
	s.db.WithContext(r.Context()).Model(&models.User{}).Where("email = ?", email).Count(&exists)
	if exists > 0 {
		renderErr("Există deja un cont cu acest email. Intră în cont.")
		return
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		renderErr("Contul nu a putut fi creat. Încearcă din nou.")
		return
	}
	u := models.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
		Role:         models.RoleClient,
	}
	if err := s.db.WithContext(r.Context()).Create(&u).Error; err != nil {
		renderErr("Contul nu a putut fi creat. Încearcă din nou.")
		return
	}

	key := s.sm.GetString(r.Context(), auth.KeyCartKey)
	if err := auth.Login(r.Context(), s.sm, u.ID); err != nil {
		renderErr("Sesiunea nu a putut fi creată.")
		return
	}
	s.mergeCarts(r.Context(), u.ID, key)
	s.sm.Remove(r.Context(), auth.KeyCartKey)
	auth.Flash(r.Context(), s.sm, "Cont creat. Bine ai venit, "+u.FullName+"!")
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	auth.Logout(r.Context(), s.sm)
	auth.Flash(r.Context(), s.sm, "Ai ieșit din cont.")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) githubStart(w http.ResponseWriter, r *http.Request) {
	if !s.oauth.Enabled() {
		auth.Flash(r.Context(), s.sm, "Autentificarea GitHub nu este configurată.")
		http.Redirect(w, r, "/cont/login", http.StatusSeeOther)
		return
	}
	state, err := auth.NewState()
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la inițierea autentificării")
		return
	}
	s.sm.Put(r.Context(), auth.KeyOAuthState, state)
	if next := safeNext(r.URL.Query().Get("next")); next != "/" {
		s.sm.Put(r.Context(), keyOAuthNext, next)
	}
	http.Redirect(w, r, s.oauth.AuthCodeURL(state), http.StatusSeeOther)
}

func (s *Server) githubCallback(w http.ResponseWriter, r *http.Request) {
	if !s.oauth.Enabled() {
		http.Redirect(w, r, "/cont/login", http.StatusSeeOther)
		return
	}

	state := r.URL.Query().Get("state")
	expected := s.sm.PopString(r.Context(), auth.KeyOAuthState)
	if expected == "" || !auth.ConstantTimeEqual(state, expected) {
		auth.Flash(r.Context(), s.sm, "Sesiune OAuth invalidă. Încearcă din nou.")
		http.Redirect(w, r, "/cont/login", http.StatusSeeOther)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		auth.Flash(r.Context(), s.sm, "Autorizarea GitHub a fost anulată.")
		http.Redirect(w, r, "/cont/login", http.StatusSeeOther)
		return
	}

	tok, err := s.oauth.Exchange(r.Context(), code)
	if err != nil {
		auth.Flash(r.Context(), s.sm, "Autentificarea GitHub a eșuat.")
		http.Redirect(w, r, "/cont/login", http.StatusSeeOther)
		return
	}
	gh, err := s.oauth.FetchUser(r.Context(), tok)
	if err != nil {
		auth.Flash(r.Context(), s.sm, "Profilul GitHub nu a putut fi citit.")
		http.Redirect(w, r, "/cont/login", http.StatusSeeOther)
		return
	}

	u, err := s.findOrCreateOAuthUser(r, gh)
	if err != nil {
		auth.Flash(r.Context(), s.sm, "Contul nu a putut fi creat din GitHub.")
		http.Redirect(w, r, "/cont/login", http.StatusSeeOther)
		return
	}

	key := s.sm.GetString(r.Context(), auth.KeyCartKey)
	if err := auth.Login(r.Context(), s.sm, u.ID); err != nil {
		auth.Flash(r.Context(), s.sm, "Sesiunea nu a putut fi creată.")
		http.Redirect(w, r, "/cont/login", http.StatusSeeOther)
		return
	}
	s.mergeCarts(r.Context(), u.ID, key)
	s.sm.Remove(r.Context(), auth.KeyCartKey)

	next := s.sm.PopString(r.Context(), keyOAuthNext)
	if next == "" {
		next = "/"
	}
	auth.Flash(r.Context(), s.sm, "Autentificat cu GitHub. Bine ai venit, "+u.FullName+"!")
	http.Redirect(w, r, safeNext(next), http.StatusSeeOther)
}

func (s *Server) findOrCreateOAuthUser(r *http.Request, gh *auth.GitHubUser) (*models.User, error) {
	var u models.User
	oauthID := strconv.FormatInt(gh.ID, 10)

	err := s.db.WithContext(r.Context()).
		Where("oauth_provider = ? AND oauth_id = ?", "github", oauthID).
		First(&u).Error
	if err == nil {
		return &u, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(gh.Email))
	if email != "" {
		if err := s.db.WithContext(r.Context()).Where("email = ?", email).First(&u).Error; err == nil {
			u.OAuthProvider = "github"
			u.OAuthID = oauthID
			if u.FullName == "" {
				u.FullName = gh.Name
			}
			if err := s.db.WithContext(r.Context()).Save(&u).Error; err != nil {
				return nil, err
			}
			return &u, nil
		}
	}

	name := strings.TrimSpace(gh.Name)
	if name == "" {
		name = gh.Login
	}
	u = models.User{
		Email:         email,
		FullName:      name,
		Role:          models.RoleClient,
		OAuthProvider: "github",
		OAuthID:       oauthID,
	}
	if err := s.db.WithContext(r.Context()).Create(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
