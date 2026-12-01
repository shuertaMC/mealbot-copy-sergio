package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	// StaticDirEnvVar : Environment variable naming the directory of static files served at /
	StaticDirEnvVar = "STATIC_DIR"
	// DefaultStaticDir : Static files directory, relative to the working directory
	DefaultStaticDir = "./static"
)

// HTTP server timeouts and the grace period given to in-flight requests on shutdown
const (
	ReadHeaderTimeout = 10 * time.Second
	ReadTimeout       = 30 * time.Second
	WriteTimeout      = 60 * time.Second
	IdleTimeout       = 120 * time.Second
	ShutdownTimeout   = 25 * time.Second
)

// Middleware class
type Middleware struct {
	MiddlewareHandlers [](func(handler http.Handler) http.Handler)
}

// Apply : Create a handler where the core handler is wrapped by middleware handlers
func (mw *Middleware) Apply(
	coreHandler func(w http.ResponseWriter, r *http.Request),
) http.Handler {
	handler := http.Handler(http.HandlerFunc(coreHandler))
	for _, nextHandler := range mw.MiddlewareHandlers {
		handler = nextHandler(handler)
	}

	return handler
}

// ApplyFake :
func (mw Middleware) ApplyFake(
	coreHandler func(w http.ResponseWriter, r *http.Request),
) http.Handler {
	return http.Handler(http.HandlerFunc(coreHandler))
}

func runTestSequence(testMode bool) {
	ctx := context.Background()
	err := createOrganization(ctx, "ysc", "johnamadeo.daniswara@yale.edu")
	if err != nil {
		slog.Error("command failed", "error", err)
	}

	_, err = createMembersFromCSV(ctx, "ysc", "./csv/test_john3.csv")
	if err != nil {
		slog.Error("command failed", "error", err)
		return
	}

	i := 0
	for i < 2 {
		err = addRound(ctx, "ysc", fmt.Sprintf("2019-01-02 %d:55:00", i))
		if err != nil {
			slog.Error("command failed", "error", err)
			return
		}

		// NOTE: Do you want to actually send out emails?
		err = runPairingRound(ctx, "ysc", i, testMode)
		if err != nil {
			slog.Error("command failed", "error", err)
			return
		}

		i++
	}
}

// newServeMux : Register every route. Routes that need the API middleware (auth, CORS) are wrapped with mw;
// /health and the static file server are not.
//
// The API routes are deliberately registered by path only: the handlers check the HTTP method themselves
// (and answer wrong methods with their own 405 body), and CORS preflight (OPTIONS) requests must reach the
// middleware. Method-qualified patterns would change both behaviors.
func newServeMux(mw Middleware, staticDir string) *http.ServeMux {
	serveMux := http.NewServeMux()
	serveMux.HandleFunc("GET /health", HealthHandler)
	serveMux.Handle("/members", mw.Apply(MembersHandler))
	serveMux.Handle("/orgs", mw.Apply(GetOrganizationsHandler))
	serveMux.Handle("/org", mw.Apply(CreateOrganizationHandler))
	serveMux.Handle("/crossmatchtrait", mw.Apply(CrossMatchTraitHandler))
	serveMux.Handle("/rounds", mw.Apply(GetRoundsHandler))
	serveMux.Handle("/round", mw.Apply(RoundHandler))
	serveMux.Handle("/pairs", mw.Apply(GetPairsHandler))
	serveMux.Handle("/", http.FileServer(http.Dir(staticDir)))
	return serveMux
}

// newHTTPServer : http.Server with timeouts set
func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: ReadHeaderTimeout,
		ReadTimeout:       ReadTimeout,
		WriteTimeout:      WriteTimeout,
		IdleTimeout:       IdleTimeout,
	}
}

// serve : Serve on ln until ctx is cancelled, then shut down gracefully, waiting up to ShutdownTimeout for
// in-flight requests. Returns nil after a clean shutdown.
func serve(ctx context.Context, srv *http.Server, ln net.Listener) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	args := os.Args
	if len(args) == 2 {
		if args[1] == "pair" {
			// runTestSequence(true)
			err := runPairingScheduler(false)
			if err != nil {
				slog.Error("command failed", "error", err)
			}
			return
		} else if args[1] == "migrate" {
			err := migrateToLastRoundWithForPairing()
			if err != nil {
				slog.Error("command failed", "error", err)
			}
			return
		} else {
			fmt.Printf("argument '%s' not recognized", args[1])
			return
		}
	}

	mw := Middleware{
		MiddlewareHandlers: [](func(handler http.Handler) http.Handler){
			GetAuthHandler,
			GetCorsHandler,
		},
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	staticDir := os.Getenv(StaticDirEnvVar)
	if staticDir == "" {
		staticDir = DefaultStaticDir
	}

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := newHTTPServer(ln.Addr().String(), newServeMux(mw, staticDir))
	slog.Info("server listening", "addr", ln.Addr().String())
	if err := serve(ctx, srv, ln); err != nil {
		slog.Error("server stopped", "error", err)
		stop()
		os.Exit(1)
	}
	slog.Info("server stopped")
}
