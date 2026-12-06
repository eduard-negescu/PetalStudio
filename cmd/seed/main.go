package main

import (
	"fmt"
	"log/slog"
	"os"

	"gorm.io/gorm"

	"petalstudio/internal/auth"
	"petalstudio/internal/config"
	"petalstudio/internal/db"
	"petalstudio/internal/models"
)

type seedCategory struct {
	Name        string
	Slug        string
	Description string
}

type seedProduct struct {
	Name        string
	Slug        string
	Description string
	PriceBani   int64
	Stock       int
	Category    string
	ImageURL    string
}

var categories = []seedCategory{
	{"Aniversări", "aniversari", "zile care se numără"},
	{"Nunți", "nunti", "nunți & logodne"},
	{"Mulțumiri", "multumiri", "un gest mic, un cuvânt ales"},
	{"Dragoste", "dragoste", "trandafir roșu, ranunculus"},
	{"Condoleanțe", "condoleante", "alb, verde, discret"},
	{"Doar așa", "doar-asa", "pentru zilele fără motiv"},
}

var products = []seedProduct{
	{
		Name:        "Reverie",
		Slug:        "reverie",
		Description: "Bujor și trandafir pal, legate cu sfoară de in și eucalipt. Un buchet discret pentru zilele care se numără.",
		PriceBani:   18900,
		Stock:       12,
		Category:    "aniversari",
		ImageURL:    "https://images.unsplash.com/photo-1487530811176-3780de880c2d?w=900&q=80",
	},
	{
		Name:        "Sonet",
		Slug:        "sonet",
		Description: "Trandafir și ranunculus în tonuri de pudră. Legat manual, cu un bilet tipărit pe hârtie de bumbac.",
		PriceBani:   14900,
		Stock:       9,
		Category:    "dragoste",
		ImageURL:    "https://images.unsplash.com/photo-1518895949257-7621c3c786d7?w=900&q=80",
	},
	{
		Name:        "Freamăt",
		Slug:        "freamat",
		Description: "Protea și lalea într-un aranjament sombru. Pentru momentele care cer ceva neobișnuit.",
		PriceBani:   17900,
		Stock:       5,
		Category:    "multumiri",
		ImageURL:    "https://images.unsplash.com/photo-1457089328109-e5d9bd499191?w=900&q=80",
	},
	{
		Name:        "Grădina de vară",
		Slug:        "gradina-de-vara",
		Description: "Amestec de sezon din flori de grădină: margarete, salvie și trandafir. Compoziția urmează recolta.",
		PriceBani:   22900,
		Stock:       8,
		Category:    "nunti",
		ImageURL:    "https://images.unsplash.com/photo-1490750967868-88aa4486c946?w=900&q=80",
	},
	{
		Name:        "Scrisoare albă",
		Slug:        "scrisoare-alba",
		Description: "Alb curat și verde discret: calla, lisianthus și eucalipt. Un gest calm pentru condoleanțe.",
		PriceBani:   15900,
		Stock:       7,
		Category:    "condoleante",
		ImageURL:    "https://images.unsplash.com/photo-1563241527-3004b7be0ffd?w=900&q=80",
	},
	{
		Name:        "Umbra pădurii",
		Slug:        "umbra-padurii",
		Description: "Verde adânc, ferigă și flori de sezon. Pentru zilele fără motiv, doar așa.",
		PriceBani:   19900,
		Stock:       6,
		Category:    "doar-asa",
		ImageURL:    "https://images.unsplash.com/photo-1497250681960-ef046c08a56e?w=900&q=80",
	},
}

func main() {
	cfg := config.Load()
	gdb, err := db.Connect(cfg)
	if err != nil {
		slog.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	if err := db.Migrate(gdb); err != nil {
		slog.Error("migration failed", "err", err)
		os.Exit(1)
	}

	if err := seedAdmin(gdb, cfg); err != nil {
		slog.Error("seed admin failed", "err", err)
		os.Exit(1)
	}
	if err := seedCatalog(gdb); err != nil {
		slog.Error("seed catalog failed", "err", err)
		os.Exit(1)
	}

	fmt.Println("Seed complet.")
	fmt.Printf("  Admin: %s\n", cfg.SeedAdminEmail)
	if cfg.IsProd() {
		fmt.Println("  Parola adminului este cea din SEED_ADMIN_PASSWORD.")
	} else {
		fmt.Printf("  Parolă: %s\n", cfg.SeedAdminPassword)
	}
	fmt.Println("  Rulează serverul cu `make dev` sau `go run ./cmd/server`.")
}

func seedAdmin(gdb *gorm.DB, cfg config.Config) error {
	email := cfg.SeedAdminEmail
	if email == "" {
		return nil
	}
	var count int64
	if err := gdb.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		slog.Info("admin already exists", "email", email)
		return nil
	}
	hash, err := auth.HashPassword(cfg.SeedAdminPassword)
	if err != nil {
		return err
	}
	u := models.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     cfg.SeedAdminName,
		Role:         models.RoleAdmin,
	}
	if err := gdb.Create(&u).Error; err != nil {
		return err
	}
	slog.Info("admin created", "email", email)
	return nil
}

func seedCatalog(gdb *gorm.DB) error {
	bySlug := make(map[string]uint, len(categories))
	for _, c := range categories {
		var cat models.Category
		err := gdb.Where("slug = ?", c.Slug).First(&cat).Error
		switch {
		case err == gorm.ErrRecordNotFound:
			cat = models.Category{Name: c.Name, Slug: c.Slug, Description: c.Description}
			if err := gdb.Create(&cat).Error; err != nil {
				return err
			}
			slog.Info("category created", "slug", c.Slug)
		case err != nil:
			return err
		}
		bySlug[c.Slug] = cat.ID
	}

	for _, p := range products {
		var existing models.Product
		err := gdb.Where("slug = ?", p.Slug).First(&existing).Error
		switch {
		case err == gorm.ErrRecordNotFound:
			prod := models.Product{
				Name:        p.Name,
				Slug:        p.Slug,
				Description: p.Description,
				PriceBani:   p.PriceBani,
				Stock:       p.Stock,
				CategoryID:  bySlug[p.Category],
				ImageURL:    p.ImageURL,
				IsActive:    true,
			}
			if err := gdb.Create(&prod).Error; err != nil {
				return err
			}
			slog.Info("product created", "slug", p.Slug)
		case err != nil:
			return err
		}
	}
	return nil
}
