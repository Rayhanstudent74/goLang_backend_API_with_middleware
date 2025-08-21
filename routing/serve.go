package routing

import (
	"ecommerce/global_router"
	"ecommerce/middleware"
	"fmt"
	"net/http"
)

//code e cmd -> serve.go

// GET /products REST API
// POST /createproducts REST API

//controler declare korlam cntrl eta diye
// cntrl := func(w http.ResponseWriter, r *http.Request) {
// 	log.Println("ami handler , middle e print hobo (from serve)")
// }

// loggerMiddleware := middleware.Logger(http.HandlerFunc(handlers.Test))
//arekta route banacchi

func Serve() {
	manager := middleware.NewManager()

	manager.Use(middleware.Logger, middleware.Hudai)

	mux := http.NewServeMux()

	initRoutes(mux, manager)

	globalRouter := global_router.GlobalRouter(mux) //preflight request handle korte pare

	fmt.Println("Server running in : 8080")           //server run korar age print kere dilam
	err := http.ListenAndServe(":8080", globalRouter) //Faled to start the server
	if err != nil {
		fmt.Println("Error starting the server", err)
	}
	//ekhon amar prottekta product ghure ghure dekte hobe je product id ta ache kina.
}

//router banalam
// 	mux.Handle("GET /rahim", manager.With(
// 	http.HandlerFunc(handlers.Test), //3rd eta  print hobe
// 	// middleware.Logger,               //2nd print hobe
// 	// middleware.Hudai,                //1st print hobe
// ))
