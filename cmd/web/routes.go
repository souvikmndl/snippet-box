package main

import (
	"net/http"

	"github.com/justinas/alice"
	"github.com/souviks72/snippetbox/ui"
)

func (app *application) routes() http.Handler {
	// mux also implements the http.Handler interface
	mux := http.NewServeMux()

	/*
		Create a file server which serves files out of the "./ui/static" directory.
		The path given to the http.Dir() func is relative to the project root dir

		fileServer := http.FileServer(http.Dir("./ui/static/"))

		fileServer is being registered as the handler for all URL paths that start
		with /static/. For matching paths, we strip the /static prefix before
		the request reaches the file server

		mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))
	*/
	mux.Handle("GET /static/", http.FileServerFS(ui.Files))
	mux.Handle("GET /ping", http.HandlerFunc(app.Ping))
	//dynamic := alice.New(app.sessionManager.LoadAndSave, noSurf, app.authenticate)
	dynamic := alice.New(app.sessionManager.LoadAndSave, app.authenticate)

	mux.Handle("GET /{$}", dynamic.ThenFunc(app.home)) // Restrict this route to exact matches on / only. Without {$} at the end, / will be like /* (catch all)
	mux.Handle("GET /snippet/view/{id}", dynamic.ThenFunc(app.snippetView))
	// User auth routes
	mux.Handle("GET /user/signup", dynamic.ThenFunc(app.userSignup))
	mux.Handle("POST /user/signup", dynamic.ThenFunc(app.userSignupPost))
	mux.Handle("GET /user/login", dynamic.ThenFunc(app.userLogin))
	mux.Handle("POST /user/login", dynamic.ThenFunc(app.userLoginPost))

	// HandleFunc takes a func that matches the HandlerFunc signature
	//mux.HandleFunc("POST /snippet/create", app.snippetCreatePost)

	// original way to add middlewares without using any library
	//return app.logRequest(commonHeaders(mux))

	protected := dynamic.Append(app.requireAuthentication)
	mux.Handle("GET /snippet/create", protected.ThenFunc(app.snippetCreate))
	mux.Handle("POST /snippet/create", protected.ThenFunc(app.snippetCreatePost))
	mux.Handle("POST /user/logout", protected.ThenFunc(app.userLogoutPost))

	//using alice
	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)
	return standard.Then(mux)
}
