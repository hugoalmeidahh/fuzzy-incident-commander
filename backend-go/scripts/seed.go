package main

import (
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

const (
	DB_HOST     = "localhost"
	DB_PORT     = 5432
	DB_USER     = "postgres"
	DB_PASSWORD = "postgres"
	DB_NAME     = "incident_commander"
)

func main() {
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = DB_HOST
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	dsn := "host=" + dbHost + " port=" + dbPort + " user=" + DB_USER + " password=" + DB_PASSWORD + " dbname=" + DB_NAME + " sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("✓ Connected to database successfully")

	adminPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	userPassword, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)

	users := []struct {
		email        string
		passwordHash string
		name         string
	}{
		{"admin@incident.com", string(adminPassword), "Admin User"},
		{"user@incident.com", string(userPassword), "Regular User"},
	}

	userIDs := make([]int, 0)

	for _, u := range users {
		var userID int
		err := db.QueryRow(`
			INSERT INTO users (email, password_hash, name, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (email) DO UPDATE SET updated_at = $5
			RETURNING id
		`, u.email, u.passwordHash, u.name, time.Now(), time.Now()).Scan(&userID)

		if err != nil {
			log.Printf("Failed to create user %s: %v", u.email, err)
			continue
		}

		userIDs = append(userIDs, userID)
		log.Printf("✓ Created user: %s", u.email)
	}

	if len(userIDs) == 0 {
		log.Fatal("No users created, cannot create accounts")
	}

	ownerID := userIDs[0]

	accounts := []struct {
		name string
	}{
		{"BLIP Technologies"},
		{"Acme Corp"},
	}

	accountIDs := make([]int, 0)

	for _, a := range accounts {
		var accountID int
		err := db.QueryRow(`
			INSERT INTO accounts (name, owner_id, created_at, updated_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING
			RETURNING id
		`, a.name, ownerID, time.Now(), time.Now()).Scan(&accountID)

		if err != nil {
			log.Printf("Failed to create account %s: %v", a.name, err)
			continue
		}

		if accountID > 0 {
			accountIDs = append(accountIDs, accountID)
			log.Printf("✓ Created account: %s", a.name)
		}
	}

	if len(userIDs) > 0 && len(accountIDs) > 0 {
		for _, userID := range userIDs {
			for _, accountID := range accountIDs {
				var exists bool
				err := db.QueryRow(`
					SELECT EXISTS(
						SELECT 1 FROM account_members 
						WHERE account_id = $1 AND user_id = $2
					)
				`, accountID, userID).Scan(&exists)

				if err != nil {
					log.Printf("Failed to check link user %d to account %d: %v", userID, accountID, err)
					continue
				}

				if !exists {
					_, err = db.Exec(`
						INSERT INTO account_members (account_id, user_id, created_at, updated_at)
						VALUES ($1, $2, $3, $4)
					`, accountID, userID, time.Now(), time.Now())

					if err != nil {
						log.Printf("Failed to link user %d to account %d: %v", userID, accountID, err)
					} else {
						log.Printf("✓ Linked user %d to account %d", userID, accountID)
					}
				}
			}
		}
		log.Println("✓ Linked users to accounts")
	}

	incidents := []struct {
		title       string
		description string
		status      string
		priority    string
		userID      int
		accountID   int
	}{
		{
			"Sistema de autenticação com falha",
			"Usuários não conseguem fazer login no sistema. Erro 500 ao tentar autenticar.",
			"open",
			"high",
			userIDs[0],
			accountIDs[0],
		},
		{
			"Performance degradada no dashboard",
			"Dashboard está muito lento ao carregar dados. Tempo de resposta > 10s.",
			"in_progress",
			"medium",
			userIDs[0],
			accountIDs[0],
		},
		{
			"Email não está sendo enviado",
			"Sistema de notificações por email parou de funcionar. Nenhum email enviado nas últimas 24h.",
			"resolved",
			"critical",
			userIDs[0],
			accountIDs[0],
		},
		{
			"Erro ao exportar relatórios",
			"Funcionalidade de exportação de relatórios em PDF está retornando erro 404.",
			"open",
			"low",
			userIDs[1],
			accountIDs[1],
		},
		{
			"Timeout em requisições API",
			"Algumas requisições para a API estão dando timeout após 30 segundos.",
			"in_progress",
			"high",
			userIDs[1],
			accountIDs[1],
		},
	}

	for _, inc := range incidents {
		_, err := db.Exec(`
			INSERT INTO incidents (title, description, status, priority, created_by, account_id, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, inc.title, inc.description, inc.status, inc.priority, inc.userID, inc.accountID, time.Now(), time.Now())

		if err != nil {
			log.Printf("Failed to create incident %s: %v", inc.title, err)
			continue
		}

		log.Printf("✓ Created incident: %s", inc.title)
	}

}
