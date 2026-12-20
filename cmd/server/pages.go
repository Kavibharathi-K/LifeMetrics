package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func renderTemplate(w http.ResponseWriter, page string, data interface{}) {
	log.Printf("component=pages event=render_started page=%s", page)

	tmpl := template.Must(template.ParseFiles("assets/templates/layout.html", "assets/templates/"+page, "assets/templates/partials/navbar.html", "assets/templates/partials/submenu.html", "assets/templates/partials/scripts.html"))

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("component=pages event=render_failed page=%s error=%q", page, err)
		http.Error(w, "failed to render page", http.StatusInternalServerError)
		return
	}
	log.Printf("component=pages event=render_succeeded page=%s", page)
}

func HomePage(w http.ResponseWriter, r *http.Request) {

	data := map[string]interface{}{
		"ActivePage": "home",
		"SubPage":    "today",
	}

	renderTemplate(w, "home.html", data)
}

func LoginPage(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles("assets/templates/login.html"))

	tmpl.ExecuteTemplate(w, "login", nil)
}

func RegisterPage(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles("assets/templates/register.html"))

	tmpl.ExecuteTemplate(w, "register", nil)
}

// Available Foods page
func FoodPage(w http.ResponseWriter, r *http.Request) {

	data := map[string]interface{}{
		"ActivePage": "food",
		"SubPage":    "foods",
	}

	renderTemplate(w, "food.html", data)
}

// Meals page
func MealsPage(w http.ResponseWriter, r *http.Request) {

	data := map[string]interface{}{
		"ActivePage": "food",
		"SubPage":    "meals",
	}

	renderTemplate(w, "food.html", data)
}

func GoalsPage(w http.ResponseWriter, r *http.Request) {

	data := map[string]interface{}{

		"ActivePage": "home",

		"SubPage": "goals",
	}

	renderTemplate(w, "goals.html", data)
}

func WorkoutPage(w http.ResponseWriter, r *http.Request) {

	data := map[string]interface{}{
		"ActivePage": "workout",
		"SubPage":    "workout",
	}

	renderTemplate(w, "workout.html", data)
}

func HealthPage(w http.ResponseWriter, r *http.Request) {
	renderHealthPage(w, "overview")
}

func HealthSectionPage(w http.ResponseWriter, r *http.Request) {
	section := chi.URLParam(r, "section")
	switch section {
	case "activity", "sleep", "vitals":
		renderHealthPage(w, section)
	default:
		http.NotFound(w, r)
	}
}

func renderHealthPage(w http.ResponseWriter, subPage string) {
	data := map[string]interface{}{
		"ActivePage": "health",
		"SubPage":    "health-" + subPage,
	}

	renderTemplate(w, "health.html", data)
}
