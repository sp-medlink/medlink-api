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
	"github.com/sp-medlink/medlink-api/internal/admin/admins"
	adminaudit "github.com/sp-medlink/medlink-api/internal/admin/audit"
	"github.com/sp-medlink/medlink-api/internal/admin/departments/orgdepts"
	"github.com/sp-medlink/medlink-api/internal/admin/doctors/orgappts"
	"github.com/sp-medlink/medlink-api/internal/admin/doctors/orgdocs"
	"github.com/sp-medlink/medlink-api/internal/admin/doctors/orgsched"
	docverification "github.com/sp-medlink/medlink-api/internal/admin/doctors/verification"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgadmins"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgmgmt"
	usersForAdmin "github.com/sp-medlink/medlink-api/internal/admin/users"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/departments/mydeptmgmt"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptappts"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptdocs"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptsched"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt"
	docChats "github.com/sp-medlink/medlink-api/internal/doctor/me/chats"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/encounters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydepts"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/myverification"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mysched"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/patienthealth"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/prescriptions"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/departments/myorgdepts"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgappts"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgdocs"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgsched"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgadmins"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/departments"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docappts"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/doctors"
	"github.com/sp-medlink/medlink-api/internal/user/login"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg"
	userChats "github.com/sp-medlink/medlink-api/internal/user/me/chats"
	"github.com/sp-medlink/medlink-api/internal/notifications"
	"github.com/sp-medlink/medlink-api/internal/user/me/myappts"
	"github.com/sp-medlink/medlink-api/internal/user/me/myhealth"
	"github.com/sp-medlink/medlink-api/internal/user/me/mynotifications"
	"github.com/sp-medlink/medlink-api/internal/user/me/myprofile"
	"github.com/sp-medlink/medlink-api/internal/user/me/myrecords"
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
		WithLivekit(conf.Livekit.APIKey, conf.Livekit.APISecret, conf.Livekit.URL),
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
		// ---------------DOCTOR-SIDE---------------

		docAuthSvc = authdoc.NewService(
			authdoc.WithPostgres(deps.postgres),
		)

		// ---------------USER-SIDE---------------

		chatMessagingSvc = chatmsg.NewService(
			chatmsg.WithPostgres(deps.postgres),
			chatmsg.WithWebsockets(hub),
		)
	)

	var (
		standardMiddleware = standard.NewMiddleware(auth.NewService(
			auth.WithPostgres(deps.postgres),
			auth.WithJWTClient(deps.jwt),
		), deps.logger)
		corsMiddleware = cors.New(cors.Options{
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
		login.MakeEndpoints(login.NewService(
			login.WithPostgres(deps.postgres),
			login.WithJWTClient(deps.jwt),
		)),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------ADMIN-SIDE---------------

	admins.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/admins").Subrouter(),
		admins.MakeEndpoints(admins.NewService(
			admins.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	orgmgmt.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/organizations").Subrouter(),
		orgmgmt.MakeEndpoints(orgmgmt.NewService(
			orgmgmt.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	orgadmins.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/organizations/{org_id}/admins").Subrouter(),
		orgadmins.MakeEndpoints(orgadmins.NewService(
			orgadmins.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	orgdepts.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/organizations/{org_id}/departments").Subrouter(),
		orgdepts.MakeEndpoints(orgdepts.NewService(
			orgdepts.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	orgdocs.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/organizations/{org_id}/departments/{dept_id}/doctors").Subrouter(),
		orgdocs.MakeEndpoints(orgdocs.NewService(
			orgdocs.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	orgappts.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments").Subrouter(),
		orgappts.MakeEndpoints(orgappts.NewService(
			orgappts.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	orgsched.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/schedule").Subrouter(),
		orgsched.MakeEndpoints(orgsched.NewService(
			orgsched.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	usersForAdmin.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/users").Subrouter(),
		usersForAdmin.MakeEndpoints(usersForAdmin.NewService(
			usersForAdmin.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	docverification.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/doctors/verifications").Subrouter(),
		docverification.MakeEndpoints(docverification.NewService(
			docverification.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	adminaudit.RegisterHTTPHandlers(
		router.PathPrefix("/user/admin/audit").Subrouter(),
		adminaudit.MakeEndpoints(adminaudit.NewService(
			adminaudit.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"admin": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------ORG-ADMIN-SIDE---------------

	myorgmgmt.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations").Subrouter(),
		myorgmgmt.MakeEndpoints(myorgmgmt.NewService(
			myorgmgmt.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myorgadmins.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/admins").Subrouter(),
		myorgadmins.MakeEndpoints(myorgadmins.NewService(
			myorgadmins.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myorgdepts.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/departments").Subrouter(),
		myorgdepts.MakeEndpoints(myorgdepts.NewService(
			myorgdepts.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myorgdocs.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/departments/{dept_id}/doctors").Subrouter(),
		myorgdocs.MakeEndpoints(myorgdocs.NewService(
			myorgdocs.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myorgappts.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments").Subrouter(),
		myorgappts.MakeEndpoints(myorgappts.NewService(
			myorgappts.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myorgsched.RegisterHTTPHandlers(
		router.PathPrefix("/user/org-admin/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/schedule").Subrouter(),
		myorgsched.MakeEndpoints(myorgsched.NewService(
			myorgsched.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------DEPT-ADMIN-SIDE---------------

	mydeptmgmt.RegisterHTTPHandlers(
		router.PathPrefix("/user/dept-admin/departments").Subrouter(),
		mydeptmgmt.MakeEndpoints(mydeptmgmt.NewService(
			mydeptmgmt.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	mydeptdocs.RegisterHTTPHandlers(
		router.PathPrefix("/user/dept-admin/departments/{dept_id}/doctors").Subrouter(),
		mydeptdocs.MakeEndpoints(mydeptdocs.NewService(
			mydeptdocs.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	mydeptappts.RegisterHTTPHandlers(
		router.PathPrefix("/user/dept-admin/departments/{dept_id}/doctors/{doc_dept_id}/appointments").Subrouter(),
		mydeptappts.MakeEndpoints(mydeptappts.NewService(
			mydeptappts.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	mydeptsched.RegisterHTTPHandlers(
		router.PathPrefix("/user/dept-admin/departments/{dept_id}/doctors/{doc_dept_id}/schedule").Subrouter(),
		mydeptsched.MakeEndpoints(mydeptsched.NewService(
			mydeptsched.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------DOCTOR-SIDE---------------

	// Profile CRUD also accepts the plain "user" role because POST /user/doctor
	// is how a newly-signed-up user becomes a doctor in the first place — they
	// don't hold the "doctor" role until this handler inserts the users_roles
	// row. DELETE /user/doctor likewise strips the doctor role, so a user
	// resubmitting after a prior deletion needs the "user" fallback too.
	mydocprofile.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor").Subrouter(),
		mydocprofile.MakeEndpoints(mydocprofile.NewService(
			mydocprofile.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"user":   struct{}{},
			"doctor": struct{}{},
		})),
		kithelper.ServerOptions(serverOpts),
	)

	myverification.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/verification").Subrouter(),
		myverification.MakeEndpoints(myverification.NewService(
			myverification.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	mydepts.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments").Subrouter(),
		mydepts.MakeEndpoints(mydepts.NewService(
			mydepts.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	mysched.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/schedule").Subrouter(),
		mysched.MakeEndpoints(mysched.NewService(
			mysched.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	notifier := notifications.NewPgEmitter(deps.postgres)

	apptmgmt.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/appointments").Subrouter(),
		apptmgmt.MakeEndpoints(apptmgmt.NewService(
			apptmgmt.WithPostgres(deps.postgres),
			apptmgmt.WithLivekit(deps.livekit),
			apptmgmt.WithNotifier(notifier),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	encounters.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/encounter").Subrouter(),
		encounters.MakeEndpoints(encounters.NewService(
			encounters.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	patienthealth.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/patient-health").Subrouter(),
		patienthealth.MakeEndpoints(patienthealth.NewService(
			patienthealth.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	prescriptions.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/prescriptions").Subrouter(),
		prescriptions.MakeEndpoints(prescriptions.NewService(
			prescriptions.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	docChats.RegisterHTTPHandlers(
		router.PathPrefix("/user/doctor/departments/{doc_dept_id}/chats").Subrouter(),
		docChats.MakeEndpoints(docChats.NewService(
			docChats.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.RBACMiddleware(map[string]interface{}{
			"doctor": struct{}{},
		}), dynamic.AuthDoctorMiddleware(docAuthSvc, false)),
		kithelper.ServerOptions(serverOpts),
	)

	// ---------------USER-SIDE---------------

	myprofile.RegisterHTTPHandlers(
		router.PathPrefix("/user").Subrouter(),
		myprofile.MakeEndpoints(myprofile.NewService(
			myprofile.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	organizations.RegisterHTTPHandlers(
		router.PathPrefix("/organizations").Subrouter(),
		organizations.MakeEndpoints(organizations.NewService(
			organizations.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	departments.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments").Subrouter(),
		departments.MakeEndpoints(departments.NewService(
			departments.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	doctors.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors").Subrouter(),
		doctors.MakeEndpoints(doctors.NewService(
			doctors.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	docschedule.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/schedule").Subrouter(),
		docschedule.MakeEndpoints(docschedule.NewService(
			docschedule.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	docappts.RegisterHTTPHandlers(
		router.PathPrefix("/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments").Subrouter(),
		docappts.MakeEndpoints(docappts.NewService(
			docappts.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	myappts.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/appointments").Subrouter(),
		myappts.MakeEndpoints(myappts.NewService(
			myappts.WithPostgres(deps.postgres),
			myappts.WithLivekit(deps.livekit),
		), dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
		kithelper.ServerOptions(serverOpts),
	)

	myhealth.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/health").Subrouter(),
		myhealth.MakeEndpoints(myhealth.NewService(
			myhealth.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	mynotifications.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/notifications").Subrouter(),
		mynotifications.MakeEndpoints(mynotifications.NewService(
			mynotifications.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware()),
		kithelper.ServerOptions(serverOpts),
	)

	// myrecords: encounter + prescriptions are read-only for the
	// patient, mounted under /user/me/appointments/{appt_id}/…
	// (per-appt reads) and /user/me/prescriptions (flat history).
	{
		svc := myrecords.NewService(myrecords.WithPostgres(deps.postgres))
		eps := myrecords.MakeEndpoints(svc, dynamic.RequireUserMiddleware())
		myrecords.RegisterAppointmentSubRoutes(
			router.PathPrefix("/user/me/appointments/{appt_id}").Subrouter(),
			eps,
			kithelper.ServerOptions(serverOpts),
		)
		myrecords.RegisterPrescriptionsRoutes(
			router.PathPrefix("/user/me/prescriptions").Subrouter(),
			eps,
			kithelper.ServerOptions(serverOpts),
		)
	}

	userChats.RegisterHTTPHandlers(
		router.PathPrefix("/user/me/chats").Subrouter(),
		userChats.MakeEndpoints(userChats.NewService(
			userChats.WithPostgres(deps.postgres),
		), dynamic.RequireUserMiddleware(), dynamic.AuthDoctorMiddleware(docAuthSvc, true)),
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
