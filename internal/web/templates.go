package web

import (
	"fmt"
	"html/template"
	"log"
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
