package main

import (
	"encoding/json"
	"html/template"
	"os"

	"github.com/gin-contrib/sessions"
	gormsessions "github.com/gin-contrib/sessions/gorm"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Config struct {
	Port             string
	DBPath           string
	SessionSecretKey string
}

// Čita iz env uz default podešavanja.
func loadConfig() Config {
	return Config{
		Port:             getEnv("PORT", "8080"),
		DBPath:           getEnv("DATABASE_URL", "./data/orders.db"),
		SessionSecretKey: getEnv("SESSION_SECRET_KEY", "pizza-order-secret-key"),
	}
}
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

// Učitava sve templates i registruje dvije pomoćne funkcije dostupne unutar samih templates.
func loadTemplates(router *gin.Engine) error {
	functions := template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"json": func(v any) template.JS {
			b, _ := json.Marshal(v)
			return template.JS(b)
		},
	}

	tmpl, err := template.New("").Funcs(functions).ParseGlob("templates/*.tmpl")

	if err != nil {
		return err
	}

	router.SetHTMLTemplate(tmpl)

	return nil
}

// Stvara GORM sesije koje se pohranjuju u bazi podataka sa sigurnosnim postavkama. HttpOnly sprečava pristup iz JavaScripta, Secure zahtijeva HTTPS, a SameSite: 3 označava Strict način.
func setupSessionStore(db *gorm.DB, secretKey []byte) sessions.Store {
	store := gormsessions.NewStore(db, true, secretKey)
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
		Secure:   true,
		SameSite: 3,
	})

	return store
}

// Wrappers koji se koriste kako bi se izbjeglo ponavljanje sesija.
func SetSessionValue(c *gin.Context, key string, value any) error {
	sessions := sessions.Default(c)
	sessions.Set(key, value)
	return sessions.Save()
}
func GetSessionString(c *gin.Context, key string) string {
	session := sessions.Default(c)
	val := session.Get(key)
	if val == nil {
		return ""
	}

	str, _ := val.(string)
	return str
}
func ClearSession(c *gin.Context) error {
	sessions := sessions.Default(c)
	sessions.Clear()
	return sessions.Save()
}
