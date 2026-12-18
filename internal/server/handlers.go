package server

import (
	"log/slog"
	"net/http"
)

func (s *Server) HelloWorldHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Hello World, from Friction Trading V2 API",
	})
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Store.Health())
}

func (s *Server) loginHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"url": s.KiteClient.GetLoginURL()})
}

func (s *Server) loginCallbackHandler(w http.ResponseWriter, r *http.Request) {
	requestToken := r.URL.Query().Get("request_token")
	if requestToken == "" {
		http.Error(w, "Missing request token", http.StatusBadRequest)
		return
	}

	data, err := s.KiteClient.GenerateSession(requestToken, s.config.Kite.API_SECRET)
	if err != nil {
		slog.Error("error generating session", "err", err)
		http.Error(w, "error generating session", http.StatusInternalServerError)
		return
	}

	s.AccessToken = data.AccessToken
	s.KiteClient.SetAccessToken(s.AccessToken)
	s.AccessTokenCh <- s.AccessToken

	writeJSON(w, http.StatusOK, map[string]string{"message": "Login Successful triggered"})
}

func (s *Server) checkLogin(w http.ResponseWriter, r *http.Request) {
	if s.AccessToken == "" {
		http.Error(w, "Login Not Completed ", http.StatusUnauthorized)
		return
	}
	_, _ = w.Write([]byte("Login Successfull ✅"))
}
