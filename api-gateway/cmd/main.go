package main

import (
	"log"
	"net/http/httputil"
	"regexp"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/api-gateway/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/api-gateway/internal/middleware"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/api-gateway/internal/proxy"
)

func main() {
	cfg := config.Load()
	router := gin.Default()

	router.RedirectTrailingSlash = false

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{cfg.App.FrontendURL}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	corsConfig.AllowCredentials = true
	router.Use(cors.New(corsConfig))

	userProxy := mustCreateProxy(cfg.UserServiceURL)
	profileProxy := mustCreateProxy(cfg.ProfileServiceURL)
	fileProxy := mustCreateProxy(cfg.FileStorageServiceURL)
	docProxy := mustCreateProxy(cfg.DocumentServiceURL)
	interactionProxy := mustCreateProxy(cfg.InteractionServiceURL)
	categoryProxy := mustCreateProxy(cfg.CategoryServiceURL)

	proxyFunc := func(p *httputil.ReverseProxy) gin.HandlerFunc {
		return func(c *gin.Context) {
			p.ServeHTTP(c.Writer, c.Request)
		}
	}

	api := router.Group("/api/v1")
	{
		authRoutes := api.Group("/auth")
		{
			authRoutes.Any("", proxyFunc(userProxy))
			authRoutes.Any("/*proxyPath", proxyFunc(userProxy))
		}

		// Группа, требующая JWT аутентификации
		authorized := api.Group("/")
		authorized.Use(middleware.JWTAuthentication(cfg.JWTSecret))
		{
			authorized.Any("/users", proxyFunc(userProxy))
			authorized.Any("/users/*proxyPath", proxyFunc(userProxy))
			authorized.Any("/profile/*proxyPath", proxyFunc(profileProxy))
			authorized.Any("/profiles/*proxyPath", proxyFunc(profileProxy))
			authorized.Any("/files/*proxyPath", proxyFunc(fileProxy))
			authorized.Any("/categories", proxyFunc(categoryProxy))
			authorized.Any("/categories/*proxyPath", proxyFunc(categoryProxy))
			authorized.Any("/comments/*proxyPath", proxyFunc(interactionProxy))

			docsRouter := documentsRouter(docProxy, interactionProxy)
			authorized.Any("/documents", proxyFunc(docProxy))
			authorized.Any("/documents/*proxyPath", docsRouter)
		}
	}

	log.Printf("API Gateway is listening on port %s", cfg.GatewayPort)
	if err := router.Run(":" + cfg.GatewayPort); err != nil {
		log.Fatalf("Could not start server: %v\n", err)
	}
}

// documentsRouter - специальный обработчик для решения конфликта /documents
func documentsRouter(docProxy, interactionProxy *httputil.ReverseProxy) gin.HandlerFunc {
	interactionPathRegex := regexp.MustCompile(`^/api/v1/documents/[^/]+/(like|read|comments|read_by)$`)

	proxyFunc := func(p *httputil.ReverseProxy) gin.HandlerFunc {
		return func(c *gin.Context) {
			p.ServeHTTP(c.Writer, c.Request)
		}
	}

	return func(c *gin.Context) {
		if interactionPathRegex.MatchString(c.Request.URL.Path) {
			log.Printf("-> DocumentsRouter: Path %s matched INTERACTION service", c.Request.URL.Path)
			proxyFunc(interactionProxy)(c)
			return
		}
		log.Printf("-> DocumentsRouter: Path %s matched DOCUMENT service", c.Request.URL.Path)
		proxyFunc(docProxy)(c)
	}
}

func mustCreateProxy(targetURL string) *httputil.ReverseProxy {
	p, err := proxy.NewReverseProxy(targetURL)
	if err != nil {
		log.Fatalf("Failed to create reverse proxy for %s: %v", targetURL, err)
	}
	return p
}
