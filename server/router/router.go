package router

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/contrib/static"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func Init(r *gin.Engine) {
	web(r)
	server(r)
	log.Debugf("router init done")
}

func web(r *gin.Engine) {
	execPath, err := os.Executable()
	if err != nil {
		panic("invalid executable path")
	}

	execDir := filepath.Dir(execPath)
	webPath := fmt.Sprintf("%s/web", execDir)

	r.Use(webCacheControl())
	r.Use(static.Serve("/", static.LocalFile(webPath, true)))

	r.GET("/kvm", func(c *gin.Context) {
		c.Redirect(302, "/")
	})
}

// Debian packages can preserve the same file timestamps across different builds.
// Always send the current entry document and metadata, including to browsers
// still revalidating a copy cached by an earlier build.
func webCacheControl() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case path == "/" || strings.HasSuffix(path, ".html") || path == "/manifest.webmanifest" || path == "/cec-kvm.ico":
			c.Header("Cache-Control", "no-store")
			c.Request.Header.Del("If-Modified-Since")
			c.Request.Header.Del("If-None-Match")
		case strings.HasPrefix(path, "/assets/"):
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		}
		c.Next()
	}
}

func server(r *gin.Engine) {
	routers := []func(c *gin.Engine){
		authRouter,
		applicationRouter,
		appsRouter,
		vmRouter,
		streamRouter,
		storageRouter,
		networkRouter,
		hidRouter,
		aiRouter,
		wsRouter,
		localRouter,
		extensionsRouter,
		speedtestRouter,
	}

	for _, fn := range routers {
		fn(r)
	}
}
