package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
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

	serveMux := http.NewServeMux()
	serveMux.Handle("/members", mw.Apply(MembersHandler))
	serveMux.Handle("/orgs", mw.Apply(GetOrganizationsHandler))
	serveMux.Handle("/org", mw.Apply(CreateOrganizationHandler))
	serveMux.Handle("/crossmatchtrait", mw.Apply(CrossMatchTraitHandler))
	serveMux.Handle("/rounds", mw.Apply(GetRoundsHandler))
	serveMux.Handle("/round", mw.Apply(RoundHandler))
	serveMux.Handle("/pairs", mw.Apply(GetPairsHandler))
	serveMux.Handle("/", http.FileServer(http.Dir("./static")))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	err := http.ListenAndServe(":"+port, serveMux)
	slog.Error("server stopped", "error", err)
	os.Exit(1)
}
