package routing

import (
	"ecommerce/handlers"
	"ecommerce/middleware"
	"net/http"
)

func initRoutes(mux *http.ServeMux, manager *middleware.Manager) {
	mux.Handle(
		"GET /rahim",
		manager.With(
			http.HandlerFunc(handlers.Test),
			middleware.Arekta, //3rd eta  print hobe
		),
	)

	mux.Handle(
		"GET /habib",
		manager.With(
			http.HandlerFunc(handlers.Test),
		),
	) //middleware GET Test route

	mux.Handle(
		"GET /products",
		manager.With(
			http.HandlerFunc(handlers.GetProducts),
		),
	) //middleware GET GetProducts route

	mux.Handle(
		"POST /products",
		manager.With(
			http.HandlerFunc(handlers.CreateProduct),
		),
	) // middleware POST CreateProduct route

	mux.Handle(
		"GET /products/{productId}",
		manager.With(
			http.HandlerFunc(handlers.GetProductByID),
		),
	) // middleware GET GetProductByID route
}
