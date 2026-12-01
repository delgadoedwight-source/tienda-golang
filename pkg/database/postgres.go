package database

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Config contiene los parámetros de conexión a PostgreSQL.
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// Connect abre la conexión a PostgreSQL y ejecuta las migraciones automáticas.
func Connect(cfg Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configurar el pool de conexiones
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Migración automática de las entidades
	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database connected and migrated successfully")
	return db, nil
}

// migrate crea/actualiza las tablas según las entidades definidas.
func migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&entity.User{},
		&entity.Category{},
		&entity.Product{},
		&entity.Order{},
		&entity.OrderItem{},
	); err != nil {
		return err
	}
	return backfillProductCategories(db)
}

// backfillProductCategories migra datos antiguos donde products.category era string.
func backfillProductCategories(db *gorm.DB) error {
	if !db.Migrator().HasColumn(&entity.Product{}, "category") {
		// BD nueva o ya normalizada; asegurar que productos tengan categoría.
		return ensureDefaultCategory(db)
	}

	type row struct {
		Category string
	}
	var rows []row
	if err := db.Raw("SELECT DISTINCT category FROM products WHERE category IS NOT NULL AND TRIM(category) <> ''").Scan(&rows).Error; err != nil {
		return err
	}

	for _, r := range rows {
		name := strings.TrimSpace(r.Category)
		if name == "" {
			continue
		}
		slug := entity.Slugify(name)
		cat := entity.Category{Name: name, Slug: slug}
		if err := db.Where("LOWER(name) = ?", strings.ToLower(name)).FirstOrCreate(&cat, entity.Category{Name: name, Slug: slug}).Error; err != nil {
			return err
		}
		if err := db.Exec("UPDATE products SET category_id = ?, category = ? WHERE (category_id IS NULL OR category_id = 0) AND LOWER(category) = ?", cat.ID, cat.Name, strings.ToLower(name)).Error; err != nil {
			return err
		}
	}

	if err := ensureDefaultCategory(db); err != nil {
		return err
	}

	// Sincronizar nombre/slug en productos ya asignados.
	return db.Exec(`
		UPDATE products
		SET category = (
			SELECT categories.name FROM categories WHERE categories.id = products.category_id
		)
		WHERE category_id IS NOT NULL AND category_id <> 0
		  AND EXISTS (SELECT 1 FROM categories WHERE categories.id = products.category_id)
	`).Error
}

func ensureDefaultCategory(db *gorm.DB) error {
	var count int64
	if err := db.Model(&entity.Product{}).Where("category_id IS NULL OR category_id = 0").Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	cat := entity.Category{Name: "General", Slug: "general"}
	if err := db.Where("slug = ?", cat.Slug).FirstOrCreate(&cat).Error; err != nil {
		return err
	}
	return db.Exec("UPDATE products SET category_id = ?, category = ? WHERE category_id IS NULL OR category_id = 0", cat.ID, cat.Name).Error
}

// LoadConfigFromEnv construye la configuración de BD desde variables de entorno.
func LoadConfigFromEnv() Config {
	return Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "ecommerce"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
