package httpapi

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	webassets "financial-control/web"
	"github.com/gin-gonic/gin"
)

func serveStatic(router *gin.Engine) {
	assets, err := fs.Sub(webassets.Assets, "out")
	if err != nil {
		panic(err)
	}

	router.NoRoute(func(c *gin.Context) {
		requestPath := c.Request.URL.Path
		if requestPath == "/api" || strings.HasPrefix(requestPath, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"errors": gin.H{"route": "não encontrado"}})
			return
		}

		cleanPath := path.Clean("/" + requestPath)
		if strings.HasPrefix(cleanPath, "/_next/static/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "no-cache")
		}
		filePath := strings.TrimPrefix(cleanPath, "/")
		if cleanPath == "/" {
			filePath = "index.html"
		}

		file, err := assets.Open(filePath)
		if err != nil && path.Ext(cleanPath) == "" {
			file, err = assets.Open("index.html")
			filePath = "index.html"
		}
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		if info.IsDir() {
			indexPath := path.Join(filePath, "index.html")
			indexFile, err := assets.Open(indexPath)
			if err != nil {
				c.Status(http.StatusNotFound)
				return
			}
			defer indexFile.Close()
			indexInfo, err := indexFile.Stat()
			if err != nil {
				c.Status(http.StatusNotFound)
				return
			}
			file = indexFile
			info = indexInfo
		}

		reader, ok := file.(io.ReadSeeker)
		if !ok {
			c.Status(http.StatusInternalServerError)
			return
		}
		http.ServeContent(c.Writer, c.Request, info.Name(), info.ModTime(), reader)
	})
}
