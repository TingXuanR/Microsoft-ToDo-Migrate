package web

import "embed"

// Assets contains the embedded frontend HTML, CSS, JavaScript, and guide image files.
//
//go:embed index.html style.css app.js guide.webp
var Assets embed.FS
