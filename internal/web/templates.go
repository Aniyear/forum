package web

import (
	"html/template"
	"log"
)

var (
	Index    *template.Template
	Login    *template.Template
	Register *template.Template
	NewPost  *template.Template
	Profile  *template.Template
)

func InitTemplates() {

	var err error

	Index, err = template.ParseFiles(
		"templates/base.html",
		"templates/index.html",
	)
	if err != nil {
		log.Fatal(err)
	}

	Login, err = template.ParseFiles(
		"templates/base.html",
		"templates/login.html",
	)
	if err != nil {
		log.Fatal(err)
	}

	Register, err = template.ParseFiles(
		"templates/base.html",
		"templates/register.html",
	)
	if err != nil {
		log.Fatal(err)
	}

	NewPost, err = template.ParseFiles(
		"templates/base.html",
		"templates/newpost.html",
	)
	if err != nil {
		log.Fatal(err)
	}

	Profile, err = template.ParseFiles(
		"templates/base.html",
		"templates/profile.html",
	)
	if err != nil {
		log.Fatal(err)
	}

}
