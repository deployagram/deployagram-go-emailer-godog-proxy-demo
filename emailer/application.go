package emailer

import (
	"context"
	"net"
	"net/http"
	"time"
)

// Application is the Emailer's HTTP server.
type Application struct {
	address string
	server  *http.Server
}

// New returns an Emailer that listens on address, for example ":8080".
func New(address string) *Application {
	return &Application{address: address, server: &http.Server{Handler: NewHandler()}}
}

// Start listens on the address and serves in the background. It returns once the port is bound.
func (a *Application) Start() error {
	listener, err := net.Listen("tcp", a.address)
	if err != nil {
		return err
	}
	go func() { _ = a.server.Serve(listener) }()
	return nil
}

// Stop shuts the server down, closing idle connections.
func (a *Application) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return a.server.Shutdown(ctx)
}
