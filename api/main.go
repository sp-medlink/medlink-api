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
	apptmgmt2 "github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt"
	chats2 "github.com/sp-medlink/medlink-api/internal/doctor/me/chats"
	mydepts2 "github.com/sp-medlink/medlink-api/internal/doctor/me/mydepts"
	mydocprofile2 "github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile"
	schedulemgmt2 "github.com/sp-medlink/medlink-api/internal/doctor/me/schedule"
	"github.com/sp-medlink/medlink-api/internal/doctor/users"
	myorgdepts2 "github.com/sp-medlink/medlink-api/internal/orgadmin/departments/myorgdepts"
	myorgdocs2 "github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgdocs"
	myorgmgmt2 "github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/departments"
	docappts2 "github.com/sp-medlink/medlink-api/internal/user/doctors/docappts"
	docschedule2 "github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule"
	doctors2 "github.com/sp-medlink/medlink-api/internal/user/doctors/doctors"
	"github.com/sp-medlink/medlink-api/internal/user/login"
	chatmsg2 "github.com/sp-medlink/medlink-api/internal/user/me/chatmsg"
	"github.com/sp-medlink/medlink-api/internal/user/me/chats"
	myappts2 "github.com/sp-medlink/medlink-api/internal/user/me/myappts"
	myprofile2 "github.com/sp-medlink/medlink-api/internal/user/me/myprofile"
	"github.com/sp-medlink/medlink-api/internal/user/organizations"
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

	hub := chatmsg2.NewHub()

	var (
		reqAuthSvc = auth.NewService(
			auth.WithPostgres(deps.postgres),
			auth.WithJWTClient(deps.jwt),
		)

		loginSvc = login.NewService(
			login.WithPostgres(deps.postgres),
			login.WithJWTClient(deps.jwt),
		)

		myProfileSvc = myprofile2.NewService(
			myprofile2.WithPostgres(deps.postgres),
		)

		// ---------------ORG-ADMIN-SIDE---------------

		myOrgMgmtSvc = myorgmgmt2.NewService(
			myorgmgmt2.WithPostgres(deps.postgres),
		)

		myOrgDeptsSvc = myorgdepts2.NewService(
			myorgdepts2.WithPostgres(deps.postgres),
		)

		myOrgDocsSvc = myorgdocs2.NewService(
			myorgdocs2.WithPostgres(deps.postgres),
		)

		// ---------------DEPT-ADMIN-SIDE---------------

		/*
			myDeptDocsSvc = mydeptdocs.NewService(
				mydeptdocs.WithPostgres(deps.postgres),
			)
		*/

		// ---------------DOCTOR-SIDE---------------

		docAuthSvc = authdoc.NewService(
			authdoc.WithPostgres(deps.postgres),
		)

		myDocProfileSvc = mydocprofile2.NewService(
			mydocprofile2.WithPostgres(deps.postgres),
		)

		myDeptsSvc = mydepts2.NewService(
			mydepts2.WithPostgres(deps.postgres),
		)

		scheduleMgmtSvc = schedulemgmt2.NewService(
			schedulemgmt2.WithPostgres(deps.postgres),
		)

		appointmentsSvc = apptmgmt2.NewService(
			apptmgmt2.WithPostgres(deps.postgres),
		)

		docChatsSvc = chats2.NewService(
			chats2.WithPostgres(deps.postgres),
		)

		usersSvc = users.NewService(
			users.WithPostgres(deps.postgres),
		)

		// ---------------USER-SIDE---------------

		orgsSvc = organizations.NewService(
			organizations.WithPostgres(deps.postgres),
		)

		deptsSvc = departments.NewService(
			departments.WithPostgres(deps.postgres),
		)

		doctorsSvc = doctors2.NewService(
			doctors2.WithPostgres(deps.postgres),
		)

		myApptsSvc = myappts2.NewService(
			myappts2.WithPostgres(deps.postgres),
		)

		docScheduleSvc = docschedule2.NewService(
			docschedule2.WithPostgres(deps.postgres),
		)

		docAppointmentsSvc = docappts2.NewService(
			docappts2.WithPostgres(deps.postgres),
		)

		userChatsSvc = chats.NewService(
			chats.WithPostgres(deps.postgres),
		)

		chatMessagingSvc = chatmsg2.NewService(
			chatmsg2.WithPostgres(deps.postgres),
			chatmsg2.WithWebsockets(hub),
		)
	)

	var (
		standardMiddleware = standard.NewMiddleware(reqAuthSvc, deps.logger)
		corsMiddleware     = cors.New(cors.Options{
			AllowOriginFunc: func(origin string) bool {
				return true
			},
			AllowCredentials: true,
			AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
			AllowedHeaders:   []string{"Origin", "Content-Type", "Authorization"},
		}).Handler
		serverOpts = []kithttp.ServerOption{
			kithttp.ServerErrorEncoder(kithelper.NewEncoder(deps.logger).ErrorEncoder),
		}
	)

	router := mux.NewRouter()

	login.RegisterHTTPHandlers(
		router.PathPrefix("/user").Subrouter(),
		login.MakeEndpoints(loginSvc),
		kithelper.ServerOptions(serverOpts),
	)

	myprofile2.RegisterHTTPHandlers(
		router.PathPrefix("/user").Subrouter(),
		myprofile2.MakeEndpoints(myProfileSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------ORG-ADMIN-SIDE---------------

	myorgmgmt2.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations").Subrouter(),
		myorgmgmt2.MakeEndpoints(myOrgMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"org-admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	myorgdepts2.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/departments").Subrouter(),
		myorgdepts2.MakeEndpoints(myOrgDeptsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"org-admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	myorgdocs2.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/departments/{dept_id}/doctors").Subrouter(),
		myorgdocs2.MakeEndpoints(myOrgDocsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"org-admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------DEPT-ADMIN-SIDE---------------

	/*
		mydeptdocs.RegisterHTTPHandlers(
			router.PathPrefix("/user/dept-admin/departments/{dep_id}/doctors").Subrouter(),
			mydeptdocs.MakeEndpoints(myDeptDocsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
				"dept-admin": struct{}{},
			})),
			kithelper.ServerOptions(serverOpts),
		)
	*/

	// ---------------DOCTOR-SIDE---------------

	mydocprofile2.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor").Subrouter(),
		mydocprofile2.MakeEndpoints(myDocProfileSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	mydepts2.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments").Subrouter(),
		mydepts2.MakeEndpoints(myDeptsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	schedulemgmt2.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/schedule").Subrouter(),
		schedulemgmt2.MakeEndpoints(scheduleMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	apptmgmt2.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/appointments").Subrouter(),
		apptmgmt2.MakeEndpoints(appointmentsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	users.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/users").Subrouter(),
		users.MakeEndpoints(usersSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	chats2.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/chats").Subrouter(),
		chats2.MakeEndpoints(docChatsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------USER-SIDE---------------

	organizations.RegisterHTTPHandlers(
		router.PathPrefix("/organizations").Subrouter(),
		organizations.MakeEndpoints(orgsSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	departments.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments").Subrouter(),
		departments.MakeEndpoints(deptsSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	doctors2.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors").Subrouter(),
		doctors2.MakeEndpoints(doctorsSvc, dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	docschedule2.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/schedule").Subrouter(),
		docschedule2.MakeEndpoints(docScheduleSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	docappts2.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments").Subrouter(),
		docappts2.MakeEndpoints(docAppointmentsSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myappts2.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/appointments").Subrouter(),
		myappts2.MakeEndpoints(myApptsSvc, dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	chats.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/chats").Subrouter(),
		chats.MakeEndpoints(userChatsSvc, dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	chatmsg2.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/chats/{chat_id}/messages").Subrouter(),
		chatmsg2.MakeEndpoints(chatMessagingSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	chatmsg2.RegisterWebsockets(
		router.PathPrefix("/user/ws/chats").Subrouter(),
		hub,
		chatMessagingSvc,
		deps.logger,
		alice.New(dynamic.WSRequireUserMiddleware).Then,
	)

	router.PathPrefix("/swagger/").Handler(http.StripPrefix("/swagger/", http.FileServer(http.Dir("./swagger-ui"))))

	addr := ":" + conf.Port
	server := &http.Server{
		Addr: addr,
		Handler: alice.New(
			corsMiddleware,
			standardMiddleware.RequestLogger,
			standardMiddleware.PanicRecoverer,
			standardMiddleware.RequestAuthenticator,
		).Then(router),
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
