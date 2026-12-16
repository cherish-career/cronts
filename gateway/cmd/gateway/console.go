package main

import (
	"embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed web/*
var console embed.FS

func registerConsole(router *gin.Engine) {
	serve := func(route, file, contentType string) {
		asset, err := console.ReadFile("web/" + file)
		if err != nil {
			panic(err)
		}
		router.GET(route, func(c *gin.Context) {
			c.Header("Cache-Control", "no-cache")
			c.Header("Content-Security-Policy", "default-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
			c.Data(http.StatusOK, contentType, asset)
		})
	}
	serve("/", "index.html", "text/html; charset=utf-8")
	serve("/app.js", "app.js", "text/javascript; charset=utf-8")
	serve("/app.css", "app.css", "text/css; charset=utf-8")
	serve("/mark.svg", "mark.svg", "image/svg+xml")
}
