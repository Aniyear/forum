package web

import (
	"fmt"
	"html/template"
	"log"
	"time"
)

var (
	Index    *template.Template
	Login    *template.Template
	Register *template.Template
	NewPost  *template.Template
	Profile  *template.Template
	Error    *template.Template
	PostPage *template.Template
)

var funcMap = template.FuncMap{
	"contains": func(slice []string, val string) bool {
		for _, s := range slice {
			if s == val {
				return true
			}
		}
		return false
	},
	"itoa": func(n int) string {
		return fmt.Sprintf("%d", n)
	},
	"formatDate": func(s string) string {
		loc := time.FixedZone("UTC+5", 5*60*60)
		formats := []string{
			time.RFC3339,
			"2006-01-02T15:04:05Z",
			"2006-01-02 15:04:05",
		}
		for _, f := range formats {
			if t, err := time.Parse(f, s); err == nil {
				return t.In(loc).Format("2 Jan 2006, 15:04")
			}
		}
		return s
	},
	"truncate": func(s string, n int) string {
		runes := []rune(s)
		if len(runes) <= n {
			return s
		}
		return string(runes[:n]) + "..."
	},
}

func parseWithFuncs(files ...string) *template.Template {
	t, err := template.New("").Funcs(funcMap).ParseFiles(files...)
	if err != nil {
		log.Fatal(err)
	}
	return t
}

func InitTemplates() {
	Index = parseWithFuncs("templates/base.html", "templates/index.html")
	Login = parseWithFuncs("templates/base.html", "templates/login.html")
	Register = parseWithFuncs("templates/base.html", "templates/register.html")
	NewPost = parseWithFuncs("templates/base.html", "templates/newpost.html")
	Profile = parseWithFuncs("templates/base.html", "templates/profile.html")
	Error = parseWithFuncs("templates/base.html", "templates/error.html")
	PostPage = parseWithFuncs("templates/base.html", "templates/postpage.html")
}
