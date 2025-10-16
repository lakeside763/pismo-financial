package route

import (
	"github.com/julienschmidt/httprouter"
	"github.com/lakeside763/pismo/internal/handler"
)

type TransactionRoute struct {
	router *httprouter.Router
	handler *handler.TransactionHandler
}

func NewTransactionRoute(router *httprouter.Router, handler *handler.TransactionHandler) *TransactionRoute {
	r := &TransactionRoute{
		router: router,
		handler: handler,
	}
	r.registerRoutes()
	return r
}

func (r *TransactionRoute) registerRoutes() {
	r.router.POST("/transactions", r.handler.CreateTransaction)
}