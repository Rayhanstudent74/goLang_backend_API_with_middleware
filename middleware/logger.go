package middleware

import (
	"log"
	"net/http"
	"time"
)

//logger middleware er kaj -> frontend -> request -> recieve -> GET -> ROUTE /products -> ekhan theke logger middleware call hobe.
//logger middleware time count suru korbe je kokhon amar kache request ashche
//dhori 10:20:21 s e request ashche , then porer j middleware take ami sathe sath call dibo. or kaj sesh howar por time ashlo 10:20:30 s
// pura process ta complete hote 9s legeche, ami ei 9s print korbo & kun method & kun route e request ashche seta print korbo.

// cntrl := func(w http.ResponseWriter, r *http.Request) {
// 	//controller hocche emon ekta func , je w & r input hishebe ney
// }

//cntrl input hisbee nisi

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now() //8.55.20 s

		next.ServeHTTP(w, r) // 10 s

		log.Println(r.Method, r.URL.Path, time.Since(start))

	})
	//o return kore http.handler.
}

//loger hocche ekta middleware , ei middleware k jodi ami serve.go theke call dei -> tahole se input nebe ami pore kunta k execute korbo seta.
//(handler http.Handler) hocche muloto controller etai next e run hobe (r etakei input hishebe nibo)
//jehetu porer ta input hishebe nilam , tai ami (handle) er jagate next diye dilam.

// output hishebe server function (handler http.Handler) kei chay, tau return type hishebe handler k diye dilam.

//So , ami input hishebe porer middleware take pacchi r output return hishebe ami ekta handler type  return koretesi,
