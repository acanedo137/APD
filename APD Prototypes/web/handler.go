package web

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"

	domainagent "code.cdso.army.mil/ai2c/armypubs/app/internal/agent"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/home"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/legacyredirect"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/officialdocs"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/publications"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/resources"
	domainsearch "code.cdso.army.mil/ai2c/armypubs/app/internal/search"
	webagent "code.cdso.army.mil/ai2c/armypubs/app/web/agent"
	webbrowse "code.cdso.army.mil/ai2c/armypubs/app/web/browse"
	webforms "code.cdso.army.mil/ai2c/armypubs/app/web/forms"
	webhome "code.cdso.army.mil/ai2c/armypubs/app/web/home"
	weblegacyredirect "code.cdso.army.mil/ai2c/armypubs/app/web/legacyredirect"
	webofficialdocs "code.cdso.army.mil/ai2c/armypubs/app/web/officialdocs"
	webpublications "code.cdso.army.mil/ai2c/armypubs/app/web/publications"
	"code.cdso.army.mil/ai2c/armypubs/app/web/publications/viewer"
	websearch "code.cdso.army.mil/ai2c/armypubs/app/web/search"
)

var validGTMContainerID = regexp.MustCompile(`^GTM-[A-Z0-9]+$`)

// Config contains the services and process-level  options that back
// the Army Pubs application server. Services are injected rather than constructed here so
// the HTTP layer remains independent of catalog adapters and test fixtures.
// TODO(bobby) What is the difference between Config and App and can we get rid of Config?
type Config struct {
	Logger                    *slog.Logger                 // Logger records request and rendering failures.
	CatalogService            *catalog.Service             // CatalogService supplies mixed publication and form discovery.
	HomeService               *home.Service                // HomeService supplies curated homepage content.
	OfficialDocsService       *officialdocs.Service        // OfficialDocsService supplies strategic documents and guidance.
	ResourcesService          *resources.Service           // ResourcesService supplies editorial resources and directory data.
	PublicationContentService *publications.ContentService // PublicationContentService supplies extracted reader content.
	SearchService             *domainsearch.Service        // SearchService supplies optional full-text publication search.
	AgentService              *domainagent.Service         // AgentService supplies optional AI agent question answering.
	DownloadResolver          download.Resolver
	DownloadService           *download.Service
	LegacyRedirectResolver    legacyredirect.Resolver
	// TODO(bobby) investigate what GuidanceRestricted does - thanks AI
	GuidanceRestrictedAccess bool   // GuidanceRestrictedAccess chooses the browser presentation for restricted guidance.
	DisableCache             bool   // DisableCache suppresses cache headers for development and diagnostics.
	GTMContainerID           string // GTMContainerID enables Google Tag Manager when nonempty.
	CatalogNavigation        bool   // CatalogNavigation displays Forms and Publications navigation.
}

// App holds the fully validated dependencies used to build the ArmyPubs HTTP
// handler. App is assembled once at startup; Handler creates a new routing tree
// from these immutable dependencies when called.
type App struct {
	logger                    *slog.Logger
	catalogService            *catalog.Service
	homeService               *home.Service
	officialDocsService       *officialdocs.Service
	resourcesService          *resources.Service
	searchService             *domainsearch.Service
	agentService              *domainagent.Service
	guidanceRestrictedAccess  bool
	disableCache              bool
	gtmContainerID            string
	catalogNavigation         bool
	publicationContentService *publications.ContentService
	downloadResolver          download.Resolver
	downloadService           *download.Service
	legacyRedirectResolver    legacyredirect.Resolver
	staticFiles               fs.FS
}

// New creates an App after validating all feature services and the embedded
// static-file subtree. It returns an error rather than a partially functional
// handler because a missing service or asset is a startup configuration error.
func New(cfg Config) (*App, error) {
	if cfg.Logger == nil {
		return nil, errors.New("web logger must not be nil")
	}
	if cfg.HomeService == nil {
		return nil, errors.New("home service must not be nil")
	}
	if cfg.CatalogService == nil {
		return nil, errors.New("catalog service must not be nil")
	}
	if cfg.OfficialDocsService == nil {
		return nil, errors.New("official documents service must not be nil")
	}
	if cfg.ResourcesService == nil {
		return nil, errors.New("resources service must not be nil")
	}
	if cfg.PublicationContentService == nil {
		return nil, errors.New("publication content service must not be nil")
	}
	if cfg.GTMContainerID != "" && !validGTMContainerID.MatchString(cfg.GTMContainerID) {
		return nil, errors.New("GTM container ID must match GTM-[A-Z0-9]+")
	}

	staticFiles, err := staticFileSystem()
	if err != nil {
		return nil, err
	}

	return &App{
		logger:                    cfg.Logger,
		catalogService:            cfg.CatalogService,
		homeService:               cfg.HomeService,
		officialDocsService:       cfg.OfficialDocsService,
		resourcesService:          cfg.ResourcesService,
		searchService:             cfg.SearchService,
		agentService:              cfg.AgentService,
		guidanceRestrictedAccess:  cfg.GuidanceRestrictedAccess,
		disableCache:              cfg.DisableCache,
		gtmContainerID:            cfg.GTMContainerID,
		catalogNavigation:         cfg.CatalogNavigation,
		publicationContentService: cfg.PublicationContentService,
		downloadResolver:          cfg.DownloadResolver,
		downloadService:           cfg.DownloadService,
		legacyRedirectResolver:    cfg.LegacyRedirectResolver,
		staticFiles:               staticFiles,
	}, nil
}

// Handler builds the application's complete HTTP routing tree and wraps it with
// cross-cutting middleware. Feature packages register their own routes on the
// shared mux; the fallback and static routes are registered here as well
func (app *App) Handler() http.Handler {
	mux := http.NewServeMux()

	// Register feature package routes
	webhome.RegisterRoutes(mux, app.logger, app.homeService)
	webagent.RegisterRoutes(mux, app.logger, app.agentService)
	websearch.RegisterRoutes(
		mux,
		app.logger,
		app.searchService,
		websearch.Dependencies{
			Catalog:    app.catalogService,
			Resolver:   app.downloadResolver,
			PDFEnabled: app.downloadResolver != nil && app.downloadService != nil,
		},
	)
	webbrowse.RegisterRoutes(mux, app.logger, app.catalogService)
	webforms.RegisterRoutes(mux, app.logger, app.catalogService, webforms.DownloadDependencies{Resolver: app.downloadResolver, Service: app.downloadService})
	webofficialdocs.RegisterRoutes(mux, app.logger, app.officialDocsService, app.guidanceRestrictedAccess)
	// Disable resources in initial beta
	// webresources.RegisterRoutes(mux, app.logger, app.resourcesService)
	webpublications.RegisterRoutes(
		mux,
		app.logger,
		app.catalogService,
		webpublications.DownloadDependencies{Resolver: app.downloadResolver, Service: app.downloadService},
	)
	viewer.RegisterRoutes(
		mux,
		app.logger,
		app.catalogService,
		app.publicationContentService,
		viewer.PDFDependencies{Resolver: app.downloadResolver, Service: app.downloadService},
	)

	// fallback routes
	// TODO: livez and readyz need tehir own handlers, or maybe we remove them?
	mux.HandleFunc("GET /healthz", app.health)
	mux.HandleFunc("GET /livez", app.health)
	mux.HandleFunc("GET /readyz", app.health)
	mux.HandleFunc("GET /{path...}", weblegacyredirect.New(app.logger, app.legacyRedirectResolver, app.notFound))

	staticHandler := http.StripPrefix(
		"/static/",
		http.FileServerFS(app.staticFiles),
	)
	mux.Handle("GET /static/", staticHandler)

	return app.middleware(http.NewCrossOriginProtection().Handler(mux))
}

// health responds to the compatibility, liveness, and readiness endpoints. All
// three currently mean that the process constructed its handler successfully
func (app *App) health(
	writer http.ResponseWriter,
	_ *http.Request,
) {
	writer.Header().Set(
		"Content-Type",
		"text/plain; charset=utf-8",
	)
	writer.WriteHeader(http.StatusOK)

	if _, err := fmt.Fprintln(writer, "ok"); err != nil {
		app.logger.Error(
			"write health response",
			"error",
			err,
		)
	}
}
