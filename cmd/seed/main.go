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
		Description: "Bujor, trandafir pal și eucalipt, legate cu sfoară de in. Un buchet discret pentru zilele care se numără.",
		PriceBani:   18900,
		Stock:       12,
		Category:    "aniversari",
		ImageURL:    "/static/products/reverie.jpg",
	},
	{
		Name:        "Sonet",
		Slug:        "sonet",
		Description: "Ranunculus în tonuri de pudră, legat strâns și finisat cu bilet tipărit. Pentru iubiri care nu au nevoie de cuvinte multe.",
		PriceBani:   14900,
		Stock:       9,
		Category:    "dragoste",
		ImageURL:    "/static/products/sonet.jpg",
	},
	{
		Name:        "Freamăt",
		Slug:        "freamat",
		Description: "Protea, anemone și eucalipt într-un buchet sombru. Pentru zilele în care vrei ceva neobișnuit, doar așa.",
		PriceBani:   17900,
		Stock:       5,
		Category:    "doar-asa",
		ImageURL:    "/static/products/freamat.jpg",
	},
	{
		Name:        "Caleidoscop",
		Slug:        "caleidoscop",
		Description: "Trandafiri în tonuri vii, pentru aniversări care ies din tipar. Un buchet curajos, legat manual.",
		PriceBani:   19900,
		Stock:       8,
		Category:    "aniversari",
		ImageURL:    "/static/products/caleidoscop.jpg",
	},
	{
		Name:        "Scrisoare albă",
		Slug:        "scrisoare-alba",
		Description: "Alb discret și verde: ranunculus, lisianthus și eucalipt. Un gest calm, pentru momentele grele.",
		PriceBani:   15900,
		Stock:       7,
		Category:    "condoleante",
		ImageURL:    "/static/products/scrisoare-alba.jpg",
	},
	{
		Name:        "Bucurie",
		Slug:        "bucurie",
		Description: "Un buchet vesel de trandafiri și flori de sezon, legat cu panglică. Pentru un „mulțumesc” care se vede.",
		PriceBani:   16900,
		Stock:       10,
		Category:    "multumiri",
		ImageURL:    "/static/products/bucurie.jpg",
	},
	{
		Name:        "Legământ",
		Slug:        "legamant",
		Description: "Trandafiri în tonuri de piersică și crem, pentru ziua mare. Compoziție romantică, legată manual.",
		PriceBani:   24900,
		Stock:       6,
		Category:    "nunti",
		ImageURL:    "/static/products/legamant.jpg",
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
