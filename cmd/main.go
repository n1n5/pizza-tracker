package main

import (
	"log/slog"
	"os"
	"pizza-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// Učitava konfiguraciju iz env varijabli i postavlja Go-ov strukturirani logger (slog) tako da ispisuje običan tekst na standardni izlaz (stdout).
	cfg := loadConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Otvara SQLite bazu podataka i pokreće migracije. Ako dođe do greške, program se odmah prekida jer nema smisla nastavljati bez baze podataka.
	dbModel, err := models.InitDB(cfg.DBPath)

	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}

	slog.Info("Database initialized successfully")

	// Registrira validatore za vrstu i veličinu pizze u Gin-ov mehanizam za validaciju (binding), a zatim konstruira handler sa svim njegovim dependencies.
	RegisterCustomValidators()
	h := NewHandler(dbModel)

	// Stvara Gin router, učitava HTML templates, postavlja spremište sesija i registrira sve rute.
	router := gin.Default()

	if err := loadTemplates(router); err != nil {
		slog.Error("Failed to load templates", "error", err)
		os.Exit(1)
	}

	sessionStore := setupSessionStore(dbModel.DB, []byte(cfg.SessionSecretKey))
	setupRoutes(router, h, sessionStore)
	slog.Info("Server starting", "url", "http://localhost:"+cfg.Port)

	// Pokreće server.
	router.Run(":" + cfg.Port)
}
