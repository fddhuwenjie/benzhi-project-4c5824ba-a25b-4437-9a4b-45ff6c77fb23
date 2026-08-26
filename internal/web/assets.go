package web

import "embed"

//go:embed index.html app.css app.js
var assets embed.FS

func IndexHTML() ([]byte, error)  { return assets.ReadFile("index.html") }
func CSS() ([]byte, error)        { return assets.ReadFile("app.css") }
func JavaScript() ([]byte, error) { return assets.ReadFile("app.js") }
