// Package web menyematkan file dashboard ke dalam binary server,
// jadi server bisa dijalankan dari folder mana saja.
package web

import "embed"

//go:embed index.html style.css app.js logo.png
var Files embed.FS
