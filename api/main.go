package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/justinas/alice"
	"github.com/rs/cors"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	docdep2 "github.com/sp-medlink/medlink-api/internal/doctor/docdep"
	personaldoc2 "github.com/sp-medlink/medlink-api/internal/doctor/personaldoc"
	schedule2 "github.com/sp-medlink/medlink-api/internal/doctor/schedule"
	depmgmt2 "github.com/sp-medlink/medlink-api/internal/orgadmin/depmgmt"
	orgmgmt2 "github.com/sp-medlink/medlink-api/internal/orgadmin/orgmgmt"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	login2 "github.com/sp-medlink/medlink-api/internal/user/login"
	personal2 "github.com/sp-medlink/medlink-api/internal/user/personal"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
	"github.com/sp-medlink/medlink-api/pkg/middleware/dynamic"
	"github.com/sp-medlink/medlink-api/pkg/middleware/standard"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	conf, err := newConfig(ctx)
	if err != nil {
		slog.Error("Unable to get configuration", "error", err)
		return
	}

	deps, err := NewDependencies(
		ctx,
		WithPostgres(conf.Postgres.Host, conf.Postgres.Port, conf.Postgres.User, conf.Postgres.Pass, conf.Postgres.DB),
		WithJWTClient(conf.JWTSecret),
		WithLogger(conf.ENV),
	)
	if err != nil {
		slog.Error("Unable to initialize dependencies", "error", err)
		return
	}
	defer deps.Close()

	var (
		reqAuthSvc = auth.NewService(
			auth.WithPostgres(deps.postgres),
			auth.WithJWTClient(deps.jwt),
		)

		docAuthSvc = authdoc.NewService(
			authdoc.WithPostgres(deps.postgres),
		)

		loginSvc = login2.NewService(
			login2.WithPostgres(deps.postgres),
			login2.WithJWTClient(deps.jwt),
		)

		personalProfileSvc = personal2.NewService(
			personal2.WithPostgres(deps.postgres),
		)

		orgMgmtSvc = orgmgmt2.NewService(
			orgmgmt2.WithPostgres(deps.postgres),
		)

		depMgmtSvc = depmgmt2.NewService(
			depmgmt2.WithPostgres(deps.postgres),
		)

		docPersonalProfileSvc = personaldoc2.NewService(
			personaldoc2.WithPostgres(deps.postgres),
		)

		docDepMgmtSvc = docdep2.NewService(
			docdep2.WithPostgres(deps.postgres),
		)

		docScheduleMgmtSvc = schedule2.NewService(
			schedule2.WithPostgres(deps.postgres),
		)
	)

	var (
		standardMiddleware = standard.NewMiddleware(reqAuthSvc, deps.logger)
		corsMiddleware     = cors.New(cors.Options{
			AllowOriginFunc: func(origin string) bool {
				return true
			},
			AllowCredentials: true,
			AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Origin", "Content-Type", "Authorization"},
		}).Handler
		serverOpts = []kithttp.ServerOption{
			kithttp.ServerErrorEncoder(kithelper.NewEncoder(deps.logger).ErrorEncoder),
		}
	)

	router := mux.NewRouter()

	login2.RegisterHTTPHandlers(
		router.PathPrefix("/user").Subrouter(),
		login2.MakeEndpoints(loginSvc),
		kithelper.ServerOptions(serverOpts),
	)

	personal2.RegisterHTTPHandlers(
		router.PathPrefix("/user").Subrouter(),
		personal2.MakeEndpoints(personalProfileSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	orgmgmt2.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/organizations").Subrouter(),
		orgmgmt2.MakeEndpoints(orgMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"org_admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	depmgmt2.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/organizations/{org_id}/departments").Subrouter(),
		depmgmt2.MakeEndpoints(depMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"org_admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	personaldoc2.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/doctor").Subrouter(),
		personaldoc2.MakeEndpoints(docPersonalProfileSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	docdep2.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/doctor/departments").Subrouter(),
		docdep2.MakeEndpoints(docDepMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.DoctorAuthMiddleware(docAuthSvc)),
		kithelper.ServerOptions(serverOpts),
	)

	schedule2.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/doctor/departments/{doc_dep_id}").Subrouter(),
		schedule2.MakeEndpoints(docScheduleMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	handler := alice.New(corsMiddleware, standardMiddleware.PanicRecoverer, standardMiddleware.RequestLogger, standardMiddleware.RequestAuthenticator).Then(router)
	addr := ":" + conf.Port
	server := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	errs := make(chan error, 2)
	go func() {
		slog.Info(
			"listening",
			"address", addr,
		)

		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errs <- err
		}
		slog.Info("Stopped serving new connections")
	}()

	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		sig := <-c

		slog.Info("received shutdown signal", "signal", sig)

		shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownRelease()

		if err := server.Shutdown(shutdownCtx); err != nil {
			errs <- err
			return
		}

		errs <- nil
	}()

	if err := <-errs; err != nil {
		slog.Error("terminated with error", "err", err)
	} else {
		slog.Info("terminated gracefully")
	}
}
