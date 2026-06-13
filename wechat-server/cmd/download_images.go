//go:build ignore

package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go-chain/config"
	"go-chain/database"
	"go-chain/models"
)

func main() {
	cfg := config.Load()
	if err := database.Init(cfg); err != nil {
		log.Fatalf("DB init: %v", err)
	}
	db := database.GetDB()

	var recipes []models.Recipe
	db.Where("image_url LIKE ?", "https://www.themealdb.com%").Find(&recipes)

	// Ensure images directory exists
	os.MkdirAll("images", 0755)

	client := &http.Client{Timeout: 15 * time.Second}
	downloaded := 0

	for _, r := range recipes {
		// Generate local filename from recipe name pinyin
		ext := ".jpg"
		// Map of recipe names to safe filenames
		filename := sanitizeFilename(r.Name) + ext
		localPath := filepath.Join("images", filename)
		localURL := "/images/" + filename

		// Skip if already downloaded
		if _, err := os.Stat(localPath); err == nil {
			fmt.Printf("  [EXISTS] %s -> %s\n", r.Name, localURL)
			if !strings.HasPrefix(r.ImageURL, "/images/") {
				db.Model(&r).Update("image_url", localURL)
			}
			downloaded++
			continue
		}

		// Download from TheMealDB
		resp, err := client.Get(r.ImageURL)
		if err != nil {
			log.Printf("  [FAIL] %s: download error: %v\n", r.Name, err)
			continue
		}

		if resp.StatusCode != 200 {
			resp.Body.Close()
			log.Printf("  [FAIL] %s: HTTP %d\n", r.Name, resp.StatusCode)
			continue
		}

		file, err := os.Create(localPath)
		if err != nil {
			resp.Body.Close()
			log.Printf("  [FAIL] %s: create file error: %v\n", r.Name, err)
			continue
		}

		_, err = io.Copy(file, resp.Body)
		resp.Body.Close()
		file.Close()

		if err != nil {
			log.Printf("  [FAIL] %s: write error: %v\n", r.Name, err)
			continue
		}

		// Update DB to use local path
		db.Model(&r).Update("image_url", localURL)
		fmt.Printf("  [OK] %s -> %s (%d bytes)\n", r.Name, localURL, resp.ContentLength)
		downloaded++

		time.Sleep(300 * time.Millisecond) // be polite
	}

	fmt.Printf("\nDone. %d images ready.\n", downloaded)
}

func sanitizeFilename(name string) string {
	mappings := map[string]string{
		"麻婆豆腐":     "mapo_tofu",
		"宫保鸡丁":     "kungpao_chicken",
		"回锅肉":      "twice_cooked_pork",
		"水煮鱼":      "boiled_fish",
		"鱼香肉丝":     "yuxiang_pork",
		"白切鸡":      "white_chicken",
		"叉烧肉":      "charsiu_pork",
		"清蒸鲈鱼":     "steamed_fish",
		"干炒牛河":     "beef_chow_fun",
		"煲仔饭":      "claypot_rice",
		"剁椒鱼头":     "fish_head",
		"小炒黄牛肉":    "stir_fry_beef",
		"口味虾":      "spicy_crayfish",
		"芒果糯米饭":    "mango_rice",
		"双皮奶":      "double_milk",
		"蛋挞":       "egg_tart",
		"鸡蛋灌饼":     "egg_pancake",
		"皮蛋瘦肉粥":    "congee",
		"葱油饼":      "scallion_pancake",
		"番茄牛腩汤":    "tomato_beef_soup",
		"玉米排骨汤":    "rib_soup",
		"冬瓜薏米老鸭汤":  "duck_soup",
		"地三鲜":      "di_san_xian",
		"干锅花菜":     "dry_pot_cauliflower",
		"蒜蓉空心菜":    "garlic_spinach",
		"红烧牛肉面":    "beef_noodle_soup",
		"武汉热干面":    "hot_dry_noodles",
		"鲜肉馄饨":     "wonton",
	}

	filename, ok := mappings[name]
	if !ok {
		// Fallback: replace special chars
		filename = strings.Map(func(r rune) rune {
			if r > 127 {
				return -1 // drop non-ASCII
			}
			if r == ' ' {
				return '_'
			}
			return r
		}, name)
	}
	return filename
}
