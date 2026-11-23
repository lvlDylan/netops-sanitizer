package main

import (
	"log"
	"netops-sanitizer/internal/config"
	"netops-sanitizer/internal/logging"
	"netops-sanitizer/internal/repository"
	"os"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("erreur config: %v", err)
	}

	logger, err := logging.NewLogger(cfg.Verbose)
	if err != nil {
		log.Fatalf("erreur instanciation logger: %v", err)
	}

	logger.Info("Démarrage du nettoyage de netops-db")

	db, err := config.NewDatabase(cfg.DSN())
	if err != nil {
		logger.Error("échec de la connexion à la base de donnée: %v", err)
		os.Exit(1)
	}
	logger.Debug("connexion bd ok")

	if err = repository.CleanNetops(db); err != nil {
		logger.Error("échec lors du nettoyage: %v", err)
	}

	logger.Info("Nettoyage terminé !")

	if err = db.Close(); err != nil {
		logger.Error("échec lors de la fermeture de la connexion à la base donnée: %v", err)
		os.Exit(1)
	}

	os.Exit(0)
}
