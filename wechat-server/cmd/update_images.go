//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"go-chain/config"
	"go-chain/database"
	"go-chain/models"
)

// TheMealDB search result
type mealResult struct {
	Meals []struct {
		ID    string `json:"idMeal"`
		Name  string `json:"strMeal"`
		Thumb string `json:"strMealThumb"`
	} `json:"meals"`
}

// Map Chinese recipe names to English search terms for TheMealDB
var searchTerms = map[string]string{
	"麻婆豆腐":     "Mapo Tofu",
	"宫保鸡丁":     "Kung Pao Chicken",
	"回锅肉":      "Twice Cooked Pork",
	"水煮鱼":      "Sichuan Boiled Fish",
	"鱼香肉丝":     "Yu Xiang Rou Si",
	"白切鸡":      "White Cut Chicken",
	"叉烧肉":      "Char Siu",
	"清蒸鲈鱼":     "Steamed Sea Bass",
	"干炒牛河":     "Beef Chow Fun",
	"煲仔饭":      "Claypot Rice",
	"剁椒鱼头":     "Steamed Fish Head",
	"小炒黄牛肉":    "Stir Fried Beef",
	"口味虾":      "Spicy Crayfish",
	"芒果糯米饭":    "Mango Sticky Rice",
	"双皮奶":      "Double Skin Milk",
	"蛋挞":       "Egg Tart",
	"鸡蛋灌饼":     "Egg Pancake",
	"皮蛋瘦肉粥":    "Congee",
	"葱油饼":      "Scallion Pancake",
	"番茄牛腩汤":    "Beef Tomato Soup",
	"玉米排骨汤":    "Pork Rib Soup",
	"冬瓜薏米老鸭汤":  "Duck Soup",
	"地三鲜":      "Di San Xian",
	"干锅花菜":     "Dry Pot Cauliflower",
	"蒜蓉空心菜":    "Garlic Water Spinach",
	"红烧牛肉面":    "Beef Noodle Soup",
	"武汉热干面":    "Hot Dry Noodles",
	"鲜肉馄饨":     "Wonton",
}

func main() {
	cfg := config.Load()
	if err := database.Init(cfg); err != nil {
		log.Fatalf("DB init failed: %v", err)
	}
	db := database.GetDB()

	var recipes []models.Recipe
	db.Find(&recipes)

	client := &http.Client{Timeout: 10 * time.Second}
	updated := 0

	for _, r := range recipes {
		// Skip recipes that already have a proper image
		if r.ImageURL != "" && strings.HasPrefix(r.ImageURL, "http") {
			fmt.Printf("  [SKIP] %s already has image: %s\n", r.Name, r.ImageURL[:60])
			continue
		}

		term, ok := searchTerms[r.Name]
		if !ok {
			term = r.Name
		}

		imgURL := searchMealDB(client, term)
		if imgURL == "" {
			// Try foodish-api fallback for any food image
			imgURL = getRandomFoodImage(client)
		}

		if imgURL != "" {
			db.Model(&r).Update("image_url", imgURL)
			fmt.Printf("  [OK] %s -> %s\n", r.Name, imgURL[:min(60, len(imgURL))])
			updated++
			time.Sleep(500 * time.Millisecond) // Rate limit
		} else {
			fmt.Printf("  [MISS] %s: no image found\n", r.Name)
		}
	}

	fmt.Printf("\nDone. Updated %d recipes.\n", updated)
}

func searchMealDB(client *http.Client, term string) string {
	url := fmt.Sprintf("https://www.themealdb.com/api/json/v1/1/search.php?s=%s", strings.ReplaceAll(term, " ", "_"))
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("TheMealDB request failed for %s: %v", term, err)
		return ""
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result mealResult
	if err := json.Unmarshal(body, &result); err != nil {
		return ""
	}

	if len(result.Meals) > 0 {
		// Return the first result's thumbnail
		thumb := result.Meals[0].Thumb
		if thumb != "" {
			// Add /preview for smaller size
			return strings.Replace(thumb, "/media/meals/", "/media/meals/preview/", 1)
		}
	}
	return ""
}

func getRandomFoodImage(client *http.Client) string {
	resp, err := client.Get("https://foodish-api.com/api/")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	var result struct {
		Image string `json:"image"`
	}
	body, _ := io.ReadAll(resp.Body)
	if json.Unmarshal(body, &result) == nil && result.Image != "" {
		return result.Image
	}
	return ""
}
