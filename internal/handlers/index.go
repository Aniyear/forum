package handlers

import (
	"forum/internal/web"
	"net/http"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	web.Index.ExecuteTemplate(w, "base.html", nil)
}
