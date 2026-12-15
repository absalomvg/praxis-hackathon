package main

import (
	"context"
	"contractors-platform/backend/internal/app"
	"contractors-platform/backend/internal/modules/accounts"
	accdomain "contractors-platform/backend/internal/modules/accounts/domain"
	accinfra "contractors-platform/backend/internal/modules/accounts/infrastructure"
	"contractors-platform/backend/internal/modules/clients"
	clientsinfra "contractors-platform/backend/internal/modules/clients/infrastructure"
	"contractors-platform/backend/internal/modules/groups"
	groupsinfra "contractors-platform/backend/internal/modules/groups/infrastructure"
	"contractors-platform/backend/internal/modules/onboarding/domain"
	"contractors-platform/backend/internal/modules/onboarding/infrastructure"
	paymentsdomain "contractors-platform/backend/internal/modules/payments/domain"
	paymentsinfra "contractors-platform/backend/internal/modules/payments/infrastructure"
	"contractors-platform/backend/internal/platform/database"
	"contractors-platform/backend/internal/platform/envfile"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	loaded, err := envfile.LoadFrom(wd)
	if err != nil {
		log.Fatal(err)
	}
	if loaded != "" {
		log.Printf("loaded environment from %s", loaded)
	}

	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		log.Fatal("PORT must be an integer between 1 and 65535")
	}

	var links paymentsdomain.Links
	if strings.EqualFold(strings.TrimSpace(os.Getenv("PEY_ALLOW_PAYMENT_LINKS")), "true") {
		links = paymentsdomain.Links{
			Success: os.Getenv("PAYMENT_SUCCESS_URL"),
			Back:    os.Getenv("PAYMENT_BACK_URL"),
		}
	}
	var banks domain.BankRegistrar = infrastructure.NewUnavailablePey()
	var collector paymentsdomain.Collector = paymentsinfra.UnavailableCollector{}
	if key := os.Getenv("PEY_API_KEY"); key != "" {
		peyURL := os.Getenv("PEY_API_URL")
		if peyURL == "" {
			peyURL = "https://api.pey.mx"
		}
		client := infrastructure.NewPeyClient(peyURL, key)
		banks = client
		collector = client
		log.Printf("pey: client enabled at %s", peyURL)
		if strings.EqualFold(strings.TrimSpace(os.Getenv("PEY_ALLOW_PAYMENT_LINKS")), "true") && !paymentsdomain.LinksReady(links) {
			log.Printf("WARNING: PAYMENT_SUCCESS_URL and PAYMENT_BACK_URL must be HTTPS to create payment links")
		}
		if os.Getenv("PEY_WEBHOOK_SECRET") == "" {
			log.Printf("WARNING: PEY_WEBHOOK_SECRET is empty; Pey webhooks are rejected and payments will not settle")
		} else {
			log.Printf("pey: webhook signature required")
		}
	}
	if strings.TrimSpace(os.Getenv("SCHEDULE_TICK_SECRET")) == "" {
		log.Printf("WARNING: SCHEDULE_TICK_SECRET is empty; scheduled charges will not run until the clock can authenticate")
	}
	policy, warnings := accounts.PolicyFromEnv(os.Getenv)
	log.Printf(
		"auth policy: emailVerification=%v lockout=%v pinResetCode=%v demoAccount=%v exposeCodes=%v",
		policy.RequireEmailVerification, policy.Lockout, policy.PINResetRequiresCode, policy.DemoAccount, policy.ExposeCodes,
	)
	for _, warning := range warnings {
		log.Printf("WARNING: %s", warning)
	}

	isCloudRun := os.Getenv("K_SERVICE") != ""
	if isCloudRun {
		if os.Getenv("DATABASE_URL") == "" && os.Getenv("DATABASE_PATH") == "" {
			log.Fatal("FATAL: Cloud Run requires DATABASE_URL (Turso) or DATABASE_PATH; refusing in-memory storage")
		}
		if (policy.RequireEmailVerification || policy.PINResetRequiresCode) && os.Getenv("SMTP_HOST") == "" {
			log.Fatal("FATAL: Cloud Run strict auth requires SMTP_HOST; refusing LogMailer in production")
		}
		if os.Getenv("PEY_API_KEY") != "" && (policy.ExposeCodes || !policy.PINResetRequiresCode || policy.DemoAccount) {
			log.Fatal("FATAL: insecure auth policy flags cannot be enabled with live PEY_API_KEY in Cloud Run")
		}
	}

	mailer := accdomain.Mailer(accounts.NewLogMailer())
	if smtpHost := os.Getenv("SMTP_HOST"); smtpHost != "" {
		mailer = accounts.NewSMTPMailer(
			smtpHost,
			os.Getenv("SMTP_PORT"),
			os.Getenv("SMTP_USERNAME"),
			os.Getenv("SMTP_PASSWORD"),
			os.Getenv("MAIL_FROM"),
		)
		log.Printf("Using SMTP mailer via %s", smtpHost)
	}

	var onbRepo domain.Repository = infrastructure.NewMemoryRepository()
	var accRepo accdomain.Repository = accinfra.NewMemoryRepository()
	var clientsRepo clients.Repository = clientsinfra.NewMemoryRepository()
	var groupsRepo groups.Repository = groupsinfra.NewMemoryRepository()
	var clientVendors clients.Vendors
	var paymentsRepo paymentsdomain.Repository = paymentsinfra.NewMemoryRepository()
	var paymentVendors paymentsdomain.VendorSource

	// DATABASE_URL is one remote libSQL database for every module. DATABASE_PATH keeps the local files.
	var ready func(context.Context) error
	if remote := os.Getenv("DATABASE_URL"); remote != "" {
		shared, err := database.OpenLibSQL(remote)
		if err != nil {
			log.Fatal(err)
		}
		defer shared.Close()
		onbSQLite, err := infrastructure.NewSQLiteRepository(shared)
		if err != nil {
			log.Fatal(err)
		}
		accSQLite, err := accinfra.NewSQLiteRepository(shared)
		if err != nil {
			log.Fatal(err)
		}
		clientsSQLite, err := clientsinfra.NewSQLiteRepository(shared)
		if err != nil {
			log.Fatal(err)
		}
		paymentsSQLite, err := paymentsinfra.NewSQLiteRepository(shared)
		if err != nil {
			log.Fatal(err)
		}
		groupsSQLite, err := groupsinfra.NewSQLiteRepository(shared)
		if err != nil {
			log.Fatal(err)
		}
		onbRepo = onbSQLite
		accRepo = accSQLite
		clientsRepo = clientsSQLite
		groupsRepo = groupsSQLite
		clientVendors = clientsinfra.NewSQLiteVendors(shared)
		paymentsRepo = paymentsSQLite
		paymentVendors = paymentsinfra.NewSQLiteVendors(shared)
		host := "remote"
		if parsed, err := url.Parse(remote); err == nil && parsed.Host != "" {
			host = parsed.Host
		}
		log.Printf("Using Turso at %s", host)
		ready = func(ctx context.Context) error { return shared.PingContext(ctx) }
	} else if path := os.Getenv("DATABASE_PATH"); path != "" {
		vendors, err := database.OpenSQLite(path)
		if err != nil {
			log.Fatal(err)
		}
		defer vendors.Close()

		onbSQLite, err := infrastructure.NewSQLiteRepository(vendors)
		if err != nil {
			log.Fatal(err)
		}
		accSQLite, err := accinfra.NewSQLiteRepository(vendors)
		if err != nil {
			log.Fatal(err)
		}

		clientsPath := os.Getenv("CLIENTS_DATABASE_PATH")
		if clientsPath == "" {
			clientsPath = filepath.Join(filepath.Dir(path), "clients.db")
		}
		clientsDB, err := database.OpenSQLite(clientsPath)
		if err != nil {
			log.Fatal(err)
		}
		defer clientsDB.Close()
		clientsSQLite, err := clientsinfra.NewSQLiteRepository(clientsDB)
		if err != nil {
			log.Fatal(err)
		}

		paymentsPath := os.Getenv("PAYMENTS_DATABASE_PATH")
		if paymentsPath == "" {
			paymentsPath = filepath.Join(filepath.Dir(path), "payments.db")
		}
		paymentsDB, err := database.OpenSQLite(paymentsPath)
		if err != nil {
			log.Fatal(err)
		}
		defer paymentsDB.Close()
		paymentsSQLite, err := paymentsinfra.NewSQLiteRepository(paymentsDB)
		if err != nil {
			log.Fatal(err)
		}

		groupsPath := os.Getenv("GROUPS_DATABASE_PATH")
		if groupsPath == "" {
			groupsPath = filepath.Join(filepath.Dir(path), "groups.db")
		}
		groupsDB, err := database.OpenSQLite(groupsPath)
		if err != nil {
			log.Fatal(err)
		}
		defer groupsDB.Close()
		groupsSQLite, err := groupsinfra.NewSQLiteRepository(groupsDB)
		if err != nil {
			log.Fatal(err)
		}

		onbRepo = onbSQLite
		accRepo = accSQLite
		clientsRepo = clientsSQLite
		groupsRepo = groupsSQLite
		clientVendors = clientsinfra.NewSQLiteVendors(vendors)
		paymentsRepo = paymentsSQLite
		paymentVendors = paymentsinfra.NewSQLiteVendors(vendors)
		log.Printf("Using SQLite vendors at %s, clients at %s, payments at %s, groups at %s", path, clientsPath, paymentsPath, groupsPath)
		ready = func(ctx context.Context) error {
			if err := vendors.PingContext(ctx); err != nil {
				return err
			}
			if err := clientsDB.PingContext(ctx); err != nil {
				return err
			}
			if err := paymentsDB.PingContext(ctx); err != nil {
				return err
			}
			return groupsDB.PingContext(ctx)
		}
	}

	handler, err := app.NewWith(app.Dependencies{
		Onboardings:        onbRepo,
		Accounts:           accRepo,
		Clients:            clientsRepo,
		ClientVendors:      clientVendors,
		Groups:             groupsRepo,
		Payments:           paymentsRepo,
		PaymentVendors:     paymentVendors,
		Collector:          collector,
		Links:              links,
		WebhookSecret:      os.Getenv("PEY_WEBHOOK_SECRET"),
		ScheduleTickSecret: os.Getenv("SCHEDULE_TICK_SECRET"),
		Ready:              ready,
		PeyEnabled:         os.Getenv("PEY_API_KEY") != "",
		// PRO_CONTRACTOR_IDS: ids de negocio separados por comas que tienen plan pro.
		ProContractorIDs: strings.Split(os.Getenv("PRO_CONTRACTOR_IDS"), ","),
		Banks:            banks,
		Hasher:           accounts.NewPBKDF2Hasher(0),
		Mailer:           mailer,
		Policy:           policy,
		Clock:            time.Now,
	})
	if err != nil {
		log.Fatal(err)
	}
	if staticDir := os.Getenv("STATIC_DIR"); staticDir != "" {
		handler = app.WrapStatic(handler, staticDir)
		log.Printf("Serving SPA static assets from %s", staticDir)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := &http.Server{
		Addr:              net.JoinHostPort(host, port),
		Handler:           handler,
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      0,
		IdleTimeout:       60 * time.Second,
	}
	app.StartBankRefresh(ctx, onbRepo, banks)
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print(err)
		}
	}()
	log.Printf("API listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-shutdownDone
}
