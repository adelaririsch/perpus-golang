package controllers

import (
	"fmt"
	"errors"
	"html/template"
	"net/http"

	"github.com/jeypc/go-auth/config"
	"github.com/jeypc/go-auth/entities"
	"github.com/jeypc/go-auth/models"
)

type UserInput struct {
	Username string `validate:"required"`
	Password string `validate:"required"`
}

var userModel = models.NewUserModel()

func Index(w http.ResponseWriter, r *http.Request) {
	session, _ := config.Store.Get(r, config.SESSION_ID)

	if len(session.Values) == 0 || session.Values["loggedIn"] != true {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Ambil nama pengguna dari sesi
	data := map[string]interface{}{
		"nama_lengkap": session.Values["nama_lengkap"],
	}

	// Parse template dengan data
	temp, err := template.ParseFiles("views/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	temp.Execute(w, data)
}


func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		temp, err := template.ParseFiles("views/login.html")
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		temp.Execute(w, nil)
	} else if r.Method == http.MethodPost {
		// Proses login
		r.ParseForm()
		userInput := &UserInput{
			Username: r.Form.Get("username"),
			Password: r.Form.Get("password"),
		}

		var user entities.User
		userModel.Where(&user, "username", userInput.Username)

		var message error
		if user.Username == "" {
			message = errors.New("Username atau Password salah!")
		} else {
			// Pengecekan password tanpa bcrypt
			if user.Password != userInput.Password {
				message = errors.New("Username atau Password salah!")
			}
		}

		if message != nil {
			data := map[string]interface{}{
				"error": message,
			}
			temp, err := template.ParseFiles("views/login.html")
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			temp.Execute(w, data)
		} else {
			// Set session
			session, _ := config.Store.Get(r, config.SESSION_ID)

			session.Values["loggedIn"] = true
			session.Values["email"] = user.Email
			session.Values["username"] = user.Username
			session.Values["nama_lengkap"] = user.NamaLengkap

			session.Save(r, w)

			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
		fmt.Println("Username Input:", user.Username)
		fmt.Printf("User Retrieved: %+v\n", user)
	}
	

}


