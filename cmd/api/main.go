
package main

import (
	"log"
	"github.com/burkebarcode/backend/services/api-users/internal/api"
	"github.com/burkebarcode/backend/services/api-users/internal/config"
)

func main() {
	cfg := config.Load()

	srv, err := api.NewServer(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("server init: %v", err)
	}
	defer srv.Close()

	log.Printf("api users listening on %s", cfg.Addr)
	if err := srv.Router.Run(cfg.Addr); err != nil {
		log.Fatalf(err.Error())
	}
}
