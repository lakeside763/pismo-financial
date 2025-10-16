package route

import (
	"github.com/julienschmidt/httprouter"
	"github.com/lakeside763/pismo/internal/handler"
)

type AccountRoute struct {
	router *httprouter.Router
	handler *handler.AccountHandler
}

func NewAccountRoute(router *httprouter.Router, handler *handler.AccountHandler) *AccountRoute {
	r := &AccountRoute{
		router: router,
		handler: handler,
	}
	r.registerRoutes()
	return r
}

func (r *AccountRoute) registerRoutes() {
	r.router.POST("/accounts", r.handler.CreateAccount)
	r.router.GET("/accounts/:accountId", r.handler. GetAccount)
}