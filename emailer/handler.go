package emailer

import (
	"errors"
	"io"
	"log"
	"net/http"
)

// EmailPath is the only path the Emailer serves.
const EmailPath = "/Emailer/email"

// NewHandler serves POST /Emailer/email: 204 for a valid email, 400 for a malformed body, 405
// for any other method, and 404 for any other path.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(EmailPath, handleEmail)
	return mux
}

func handleEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeStatus(w, http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeStatus(w, http.StatusBadRequest)
		return
	}
	email, err := ParseEmail(body)
	if errors.Is(err, ErrMalformedEmail) {
		log.Printf("Rejected malformed email request: %v", err)
		writeStatus(w, http.StatusBadRequest)
		return
	}
	if err != nil {
		writeStatus(w, http.StatusInternalServerError)
		return
	}
	log.Printf("Received email for %s with subject %q: %s", email.Email, email.Subject, email.Body)
	writeStatus(w, http.StatusNoContent)
}

func writeStatus(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
}
