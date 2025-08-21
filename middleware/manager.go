package middleware

import (
	"net/http"
)

type Middleware func(http.Handler) http.Handler

type Manager struct {
	globalMiddlewares []Middleware
}

//ekta func banacchi jei func k call dile ei Manager struct er ekta object return korbe.
//  middleware =   middleware.Hudai(middleware.Logger(http.HandlerFunc(handlers.Test)))

//middleware e hudai call kore -> logger k -> logger call kore vitore vitore ei test k

func NewManager() *Manager {
	return &Manager{
		globalMiddlewares: make([]Middleware, 0),
	}
}

func (mngr *Manager) Use(middlewares ...Middleware) *Manager {
	mngr.globalMiddlewares = append(mngr.globalMiddlewares, middlewares...)
	return mngr
} //builder patter(mane jei object call dibe , sei object ta abar return korbe )

func (mngr *Manager) With(next http.Handler, middlewares ...Middleware) http.Handler {

	n := next

	//hudai(logger(http/handleFunc(GetProducts)))
	for _, middleware := range middlewares {
		n = middleware(n)
	}

	//globalMiddleware  (hudai(logger(http/handleFunc(GetProducts))))
	// n= globalMiddleware(n)
	//
	for _, globalMiddlewares := range mngr.globalMiddlewares {
		n = globalMiddlewares(n)
	}

	return n
}

//time 1:16:58

// middlewares = [hudai, logger] // idx= hudai-0, logger-1
//middleware.Hudai(middleware.Logger)

// for i := len(middlewares) - 1; i >= 0; i-- {
// 	middleware := middlewares[i]
// 	n = middleware(n)
// }

//middlewares = er vetor jodi [hudai, logger] thake
// n= logger hocche getproducts k call dicche
