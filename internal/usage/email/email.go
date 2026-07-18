// Package email renders transactional email bodies from embedded HTML templates.
// Templates live in templates/*.html and are parsed once at init.
package email

import (
	"bytes"
	"embed"
	"html/template"
)

//go:embed templates/*.html
var files embed.FS

var tmpl = template.Must(template.ParseFS(files, "templates/*.html"))

// Data is the render context shared by every template. Fields not used by a
// given template are simply ignored.
type Data struct {
	AppName   string
	Name      string
	Link      string
	ExpiresIn string
}

// Rendered is a subject line plus the HTML body ready to send.
type Rendered struct {
	Subject string
	HTML    string
}

// ResetPassword renders the password-reset email.
func ResetPassword(d Data) (Rendered, error) {
	return render("forget-password.html", "Reset your password", d)
}

// Welcome renders the post-registration welcome email.
func Welcome(d Data) (Rendered, error) {
	return render("register.html", "Welcome to "+d.AppName, d)
}

// LoginAlert renders the new-sign-in notification email.
func LoginAlert(d Data) (Rendered, error) {
	return render("login.html", "New sign-in to your account", d)
}

func render(name, subject string, d Data) (Rendered, error) {
	if d.AppName == "" {
		d.AppName = "CheapestModel"
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, d); err != nil {
		return Rendered{}, err
	}
	return Rendered{Subject: subject, HTML: buf.String()}, nil
}
