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
	"github.com/sp-medlink/medlink-api/internal/deptadmin/departments/mydeptmgmt"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptdocs"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydocappts"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydocschedule"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt"
	docChats "github.com/sp-medlink/medlink-api/internal/doctor/me/chats"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydepts"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/schedule"
	"github.com/sp-medlink/medlink-api/internal/doctor/users"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/departments/myorgdepts"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgdocs"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/departments"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docappts"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/doctors"
	"github.com/sp-medlink/medlink-api/internal/user/login"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg"
	userChats "github.com/sp-medlink/medlink-api/internal/user/me/chats"
	"github.com/sp-medlink/medlink-api/internal/user/me/myappts"
	"github.com/sp-medlink/medlink-api/internal/user/me/myprofile"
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

	hub := chatmsg.NewHub()

	var (
		reqAuthSvc = auth.NewService(
			auth.WithPostgres(deps.postgres),
			auth.WithJWTClient(deps.jwt),
		)

		loginSvc = login.NewService(
			login.WithPostgres(deps.postgres),
			login.WithJWTClient(deps.jwt),
		)

		myProfileSvc = myprofile.NewService(
			myprofile.WithPostgres(deps.postgres),
		)

		// ---------------ORG-ADMIN-SIDE---------------

		myOrgMgmtSvc = myorgmgmt.NewService(
			myorgmgmt.WithPostgres(deps.postgres),
		)

		myOrgDeptsSvc = myorgdepts.NewService(
			myorgdepts.WithPostgres(deps.postgres),
		)

		myOrgDocsSvc = myorgdocs.NewService(
			myorgdocs.WithPostgres(deps.postgres),
		)

		// ---------------DEPT-ADMIN-SIDE---------------

		myDeptMgmtSvc = mydeptmgmt.NewService(
			mydeptmgmt.WithPostgres(deps.postgres),
		)

		myDeptDocsSvc = mydeptdocs.NewService(
			mydeptdocs.WithPostgres(deps.postgres),
		)

		myDocApptsSvc = mydocappts.NewService(
			mydocappts.WithPostgres(deps.postgres),
		)

		myDocScheduleSvc = mydocschedule.NewService(
			mydocschedule.WithPostgres(deps.postgres),
		)

		// ---------------DOCTOR-SIDE---------------

		docAuthSvc = authdoc.NewService(
			authdoc.WithPostgres(deps.postgres),
		)

		myDocProfileSvc = mydocprofile.NewService(
			mydocprofile.WithPostgres(deps.postgres),
		)

		myDeptsSvc = mydepts.NewService(
			mydepts.WithPostgres(deps.postgres),
		)

		scheduleMgmtSvc = schedule.NewService(
			schedule.WithPostgres(deps.postgres),
		)

		apptMgmtSvc = apptmgmt.NewService(
			apptmgmt.WithPostgres(deps.postgres),
		)

		docChatsSvc = docChats.NewService(
			docChats.WithPostgres(deps.postgres),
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

		doctorsSvc = doctors.NewService(
			doctors.WithPostgres(deps.postgres),
		)

		myApptsSvc = myappts.NewService(
			myappts.WithPostgres(deps.postgres),
		)

		docScheduleSvc = docschedule.NewService(
			docschedule.WithPostgres(deps.postgres),
		)

		docApptsSvc = docappts.NewService(
			docappts.WithPostgres(deps.postgres),
		)

		userChatsSvc = userChats.NewService(
			userChats.WithPostgres(deps.postgres),
		)

		chatMessagingSvc = chatmsg.NewService(
			chatmsg.WithPostgres(deps.postgres),
			chatmsg.WithWebsockets(hub),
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

	myprofile.RegisterHTTPHandlers(
		router.PathPrefix("/user").Subrouter(),
		myprofile.MakeEndpoints(myProfileSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------ORG-ADMIN-SIDE---------------

	myorgmgmt.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations").Subrouter(),
		myorgmgmt.MakeEndpoints(myOrgMgmtSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myorgdepts.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/departments").Subrouter(),
		myorgdepts.MakeEndpoints(myOrgDeptsSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myorgdocs.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/departments/{dept_id}/doctors").Subrouter(),
		myorgdocs.MakeEndpoints(myOrgDocsSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------DEPT-ADMIN-SIDE---------------

	mydeptmgmt.RegisterHTTPHandlers(
		router.PathPrefix("/user/dept-admin/departments").Subrouter(),
		mydeptmgmt.MakeEndpoints(myDeptMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	mydeptdocs.RegisterHTTPHandlers(
		router.PathPrefix("/user/dept-admin/departments/{my_doc_dept_id}/doctors").Subrouter(),
		mydeptdocs.MakeEndpoints(myDeptDocsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	mydocappts.RegisterHTTPHandlers(
		router.PathPrefix("/user/dept-admin/departments/{my_doc_dept_id}/doctors/{doc_dept_id}/appointments").Subrouter(),
		mydocappts.MakeEndpoints(myDocApptsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	mydocschedule.RegisterHTTPHandlers(
		router.PathPrefix("/user/dept-admin/departments/{my_doc_dept_id}/doctors/{doc_dept_id}/schedule").Subrouter(),
		mydocschedule.MakeEndpoints(myDocScheduleSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------DOCTOR-SIDE---------------

	mydocprofile.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor").Subrouter(),
		mydocprofile.MakeEndpoints(myDocProfileSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	mydepts.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments").Subrouter(),
		mydepts.MakeEndpoints(myDeptsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	schedule.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/schedule").Subrouter(),
		schedule.MakeEndpoints(scheduleMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	apptmgmt.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/appointments").Subrouter(),
		apptmgmt.MakeEndpoints(apptMgmtSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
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

	docChats.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/chats").Subrouter(),
		docChats.MakeEndpoints(docChatsSvc, dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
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

	doctors.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors").Subrouter(),
		doctors.MakeEndpoints(doctorsSvc, dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	docschedule.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/schedule").Subrouter(),
		docschedule.MakeEndpoints(docScheduleSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	docappts.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments").Subrouter(),
		docappts.MakeEndpoints(docApptsSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myappts.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/appointments").Subrouter(),
		myappts.MakeEndpoints(myApptsSvc, dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	userChats.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/chats").Subrouter(),
		userChats.MakeEndpoints(userChatsSvc, dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	chatmsg.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/chats/{chat_id}/messages").Subrouter(),
		chatmsg.MakeEndpoints(chatMessagingSvc, dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	chatmsg.RegisterWebsockets(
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
