package main

import (
	"log"
	"os"
	"time"

	"jangkar-news/config"
	"jangkar-news/internal/models"
	"jangkar-news/internal/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.Category{}, &models.Article{}, &models.Tag{}, &models.Banner{}, &models.Setting{}); err != nil {
		log.Fatal(err)
	}
	seedCategories(db)
	seedTags(db)
	seedAdmin(db)
	seedSettings(db)
	seedDummyArticles(db)
	log.Println("Migration completed successfully")
}

func seedCategories(db *gorm.DB) {
	for _, name := range []string{"Nasional", "Daerah", "Pemerintahan", "Rakyat", "Pendidikan", "Ekonomi", "Teknologi", "Opini"} {
		db.Where("slug = ?", utils.Slugify(name)).FirstOrCreate(&models.Category{}, models.Category{Name: name, Slug: utils.Slugify(name), IsActive: true})
	}
}

func seedAdmin(db *gorm.DB) {
	var existing models.User
	if err := db.Where("email = ?", "admin@jangkar.local").First(&existing).Error; err == nil {
		return
	}
	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = "Grizly27"
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	db.Where("email = ?", "admin@jangkar.local").FirstOrCreate(&models.User{}, models.User{Name: "Admin Jangkar", Email: "admin@jangkar.local", Password: string(hash), Role: "admin", IsActive: true})
}

func seedTags(db *gorm.DB) {
	for _, name := range []string{"Bansos", "UMKM", "Desa", "Pendidikan", "Kebijakan", "Harga Pokok"} {
		db.Where("slug = ?", utils.Slugify(name)).FirstOrCreate(&models.Tag{}, models.Tag{Name: name, Slug: utils.Slugify(name)})
	}
}

func seedSettings(db *gorm.DB) {
	settings := map[string]string{"site_name": "Jangkar", "site_tagline": "Berita yang mengikat fakta", "site_email": "redaksi@jangkar.local"}
	for k, v := range settings {
		db.Where("setting_key = ?", k).FirstOrCreate(&models.Setting{}, models.Setting{SettingKey: k, SettingValue: v})
	}
}

func seedDummyArticles(db *gorm.DB) {
	var count int64
	db.Model(&models.Article{}).Count(&count)
	if count > 0 {
		return
	}
	var admin models.User
	db.Where("email = ?", "admin@jangkar.local").First(&admin)
	var nasional models.Category
	db.Where("slug = ?", "nasional").First(&nasional)
	now := timeNow()
	articles := []models.Article{
		{Title: "Jangkar Resmi Mengudara untuk Pembaca Daerah", Slug: "jangkar-resmi-mengudara-untuk-pembaca-daerah", Excerpt: "Portal berita Jangkar hadir dengan tampilan modern dan fokus pada fakta.", Content: "Jangkar hadir sebagai portal berita ringan, rapi, dan mudah diakses pembaca. Redaksi berkomitmen menghadirkan berita yang mengikat fakta.", Status: "published", IsHeadline: true, Views: 42, PublishedAt: &now, CategoryID: nasional.ID, AuthorID: admin.ID},
		{Title: "Pendidikan dan Ekonomi Lokal Jadi Sorotan", Slug: "pendidikan-dan-ekonomi-lokal-jadi-sorotan", Excerpt: "Isu pendidikan dan ekonomi lokal mendapat ruang khusus di Jangkar.", Content: "Rubrik pendidikan dan ekonomi dirancang untuk membantu pembaca memahami perubahan kebijakan dan dampaknya bagi masyarakat.", Status: "published", Views: 18, PublishedAt: &now, CategoryID: nasional.ID, AuthorID: admin.ID},
	}
	for i := range articles {
		db.Create(&articles[i])
	}
}

func timeNow() time.Time { return time.Now() }
