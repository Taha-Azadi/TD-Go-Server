package router

import (
	"net/http"
	"strings"
)

type Handler func(http.ResponseWriter, *http.Request)

type Route struct {
	Method  string
	Path    string
	Handler Handler
}

type Router struct {
	routes      []Route
	staticPaths map[string]string
	notFound    Handler
}

func New() *Router {
	return &Router{
		routes:      make([]Route, 0),
		staticPaths: make(map[string]string),
		notFound:    defaultNotFound,
	}
}

func (r *Router) Handle(method, path string, handler Handler) {
	r.routes = append(r.routes, Route{
		Method:  strings.ToUpper(method),
		Path:    path,
		Handler: handler,
	})
}

func (r *Router) HandleFunc(method, path string, handler http.HandlerFunc) {
	r.Handle(method, path, Handler(handler))
}

func (r *Router) Static(urlPath, dir string) {
	if !strings.HasSuffix(urlPath, "/") {
		urlPath += "/"
	}
	r.staticPaths[urlPath] = dir
}

func (r *Router) SetNotFound(handler Handler) {
	r.notFound = handler
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Static files
	for prefix, dir := range r.staticPaths {
		// Match /static/... or redirect /static -> /static/
		if strings.HasPrefix(req.URL.Path, prefix) {
			fs := http.FileServer(http.Dir(dir))
			http.StripPrefix(prefix, fs).ServeHTTP(w, req)
			return
		}
		noSlash := strings.TrimSuffix(prefix, "/")
		if req.URL.Path == noSlash {
			http.Redirect(w, req, prefix, http.StatusMovedPermanently)
			return
		}
	}

	// Dynamic routes
	for _, route := range r.routes {
		if route.Method == req.Method && route.Path == req.URL.Path {
			route.Handler(w, req)
			return
		}
	}

	r.notFound(w, req)
}

func defaultNotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"error":"404 Not Found","path":"` + r.URL.Path + `"}`))
}