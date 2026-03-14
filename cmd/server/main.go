package main

import (
	"html/template"
	"log"
	"net/http"

	"mug-shop/internal/db"
	"mug-shop/internal/handler"
	"mug-shop/internal/repository"
)

func main() {
	database, err := db.NewMySQL()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	templates, err := template.ParseGlob("web/templates/*.html")
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepository(database)
	sessionRepo := repository.NewSessionRepository(database)
	mugRepo := repository.NewMugRepository(database)
	cartRepo := repository.NewCartRepository(database)
	orderRepo := repository.NewOrderRepository(database)

	publicHandler := handler.NewPublicHandler(templates, sessionRepo, mugRepo)
	authHandler := handler.NewAuthHandler(templates, userRepo, sessionRepo)
	adminMugHandler := handler.NewAdminMugHandler(templates, sessionRepo, mugRepo)
	adminUserHandler := handler.NewAdminUserHandler(templates, sessionRepo, userRepo, cartRepo, orderRepo)
	cartHandler := handler.NewCartHandler(templates, sessionRepo, cartRepo, mugRepo, orderRepo)
	orderHandler := handler.NewOrderHandler(templates, sessionRepo, orderRepo)

	mux := http.NewServeMux()

	staticServer := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", staticServer))

	fileServer := http.FileServer(http.Dir("./uploads"))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", fileServer))

	mux.HandleFunc("/", publicHandler.Home)
	mux.HandleFunc("/mugs/", publicHandler.MugDetails)

	mux.HandleFunc("/register", authHandler.Register)
	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/logout", authHandler.Logout)

	mux.HandleFunc("/admin/mugs", adminMugHandler.Mugs)
	mux.HandleFunc("/admin/mugs/edit", adminMugHandler.Edit)
	mux.HandleFunc("/admin/mugs/toggle-active", adminMugHandler.ToggleActive)

	mux.HandleFunc("/admin/users", adminUserHandler.Users)
	mux.HandleFunc("/admin/users/", adminUserHandler.UserDetails)
	mux.HandleFunc("/admin/orders/status", adminUserHandler.UpdateOrderStatus)

	mux.HandleFunc("/cart", cartHandler.View)
	mux.HandleFunc("/cart/add", cartHandler.Add)
	mux.HandleFunc("/cart/remove", cartHandler.Remove)
	mux.HandleFunc("/cart/confirm", cartHandler.Confirm)

	mux.HandleFunc("/my-orders", orderHandler.MyOrders)

	log.Println("Сервер запущен:")
	log.Println("Локально: http://localhost:8080")
	log.Println("По сети:  http://192.168.0.101:8080")

	err = http.ListenAndServe("0.0.0.0:8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
