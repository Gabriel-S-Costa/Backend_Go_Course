/* pacote responsável por inicilizar o projeto, com suas dependencias de configuração (env) e banco de dados. */
package application

import (
	repo "backend_go_course/internal/adapters/postgresql/sqlc"
	oService "backend_go_course/internal/orders/services"
	oHandler "backend_go_course/internal/orders/handlers"
	pHandler "backend_go_course/internal/products/handlers"
	pService "backend_go_course/internal/products/services"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

func (app *Application) Mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID) // important for rate limiting
	r.Use(middleware.RealIP)    // important for rate limiting and analytics and tracing
	r.Use(middleware.Logger)    // logs
	r.Use(middleware.Recoverer) // recover from crashs

	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health-checker", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("i'm alive."))
	})

	productService := pService.New(repo.New(app.Db))
	productHandler := pHandler.New(productService)
	r.Get("/products", productHandler.ListProducts)
	r.Get("/products/{id}", productHandler.FindProductById)

	orderService := oService.New(repo.New(app.Db), app.Db)
	orderHandler := oHandler.New(orderService)
	r.Post("/orders", orderHandler.PlaceOrder)

	http.ListenAndServe(app.Config.Addr, r)
	return r
}

func (app *Application) Run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	slog.Info("server is running on port:", "info", app.Config.Addr)

	return srv.ListenAndServe()
}

type Application struct {
	Config Config
	Db     *pgx.Conn
}

type Config struct {
	Addr string
	DB   DbConfig
}

type DbConfig struct {
	DNS string
}
