package main

import "net/http"

func main() {
	c := loadConfig()
	logs := newRouter(newServiceLogStore())
	ops := newOpsAPIServer()
	m := http.NewServeMux()
	m.Handle("/healthz", logs)
	m.Handle("/api/logs", logs)
	m.Handle("/api/logs/", logs)
	m.Handle("/api/ops/", ops.routes())
	m.Handle("/", staticHandler())
	if e := serveAddress(":"+c.Port, m); e != nil {
		panic(e)
	}
}
