package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (a *applicationDependencies) routes() http.Handler {

	// setup a new router
	router := httprouter.New()
	router.NotFound = http.HandlerFunc(a.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(a.methodNotAllowedResponse)
	// setup routes
	router.HandlerFunc(http.MethodGet, "/v1/printinfo", a.printinfo)
	router.HandlerFunc(http.MethodPost, "/v1/departments", a.createdepartmentHandler)
	router.HandlerFunc(http.MethodGet, "/v1/departments/:id", a.displaydeptHandler)
	router.HandlerFunc(http.MethodPatch, "/v1/departments/:id", a.updatedeptHandler)
	router.HandlerFunc(http.MethodDelete, "/v1/departments/:id", a.deletedeptHandler)
	router.HandlerFunc(http.MethodGet, "/v1/alldepartments", a.listdeptHandler)

	return a.recoverPanic(router)

}
