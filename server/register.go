package server

import (
	"errors"
	"fmt"
	"lommix/wichtelbot/server/components"
	"lommix/wichtelbot/server/store"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type RegisterForm struct {
	Username string `required:"true"`
	Password string `required:"true"`
	Retry    string `required:"true"`
	RoomKey  string
}

func (app *AppState) Register(writer http.ResponseWriter, request *http.Request) {
	var formData RegisterForm
	err := components.FromFormData(request, &formData)
	if err != nil {
		http.Error(writer, "Invalid post", http.StatusUnauthorized)
		return
	}

	if formData.Password != formData.Retry {
		msq, _ := app.Snippets.Get("error_retry", components.German)
		http.Error(writer, msq, http.StatusUnauthorized)
		return
	}

	roomKey := func() string {
		if len(formData.RoomKey) > 0 {
			return formData.RoomKey
		}
		queryParams := request.URL.Query()
		if len(queryParams.Get("roomKey")) > 0 {
			return queryParams.Get("roomKey")
		}
		return ""
	}()

	var role store.UserRole
	var party store.Party

	if len(roomKey) == 0 {
		party, err = store.CreateParty(app.Db)
		role = store.Moderator
		if err != nil {
			fmt.Println(err.Error())
			http.Error(writer, "Server busy", http.StatusBadRequest)
			return
		}
	} else {
		party, err = store.FindPartyByKey(roomKey, app.Db)
		role = store.DefaultUser
		msq, _ := app.Snippets.Get("error_party_expired", components.German)
		if err != nil {
			http.Error(writer, msq, http.StatusConflict)
			return
		}
		if party.State == store.Played {
			http.Error(writer, msq, http.StatusConflict)
			return
		}
		for _, u := range *party.Users {
			if u.Name == formData.Username {
				msq, _ := app.Snippets.Get("error_name_taken", components.German)
				http.Error(writer, msq, http.StatusConflict)
				return
			}
		}
	}


	hash, err := components.HashPassword(formData.Password)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		msq, _ := app.Snippets.Get("error_password_too_long", components.LangFromRequest(request))
		http.Error(writer, msq, http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(writer, "Server busy", http.StatusBadRequest)
		return
	}

	user, err := store.CreateUser(
		app.Db,
		party.Id,
		formData.Username,
		hash,
		"",
		role,
	)

	store.AddUserRegistered(app.Db)

	session, err := app.Sessions.CreateSession(user.Id)
	cookie := session.IntoCookie(app.Settings.SecureCookies)
	http.SetCookie(writer, &cookie)
	writer.Header().Add("HX-Redirect", "/profile")
}
