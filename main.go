package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	NameCheapUser   string
	NameCheapAPIKey string
	NameCheapIP     string
}

type Telegram struct {
	ChatId    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode"`
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(".env.development"); err != nil {
		return nil, fmt.Errorf("error loading .env: %w", err)
	}

	cfg := &Config{
		NameCheapUser:   os.Getenv("NAME"),
		NameCheapAPIKey: os.Getenv("API_KEY"),
		NameCheapIP:     os.Getenv("IP_NCP"),
	}

	if cfg.NameCheapIP == "" {
		return nil, fmt.Errorf("IP_NCP is required")
	}

	return cfg, nil
}

func formatReport(data *ApiResponse) string {

	loc, _ := time.LoadLocation("Asia/Bangkok")
	now := time.Now().In(loc)

	var text string
	text = "<b>🔔โดเมนกำลังจะหมดอายุ</b>\n\n"

	for _, domain := range data.CommandResponse.DomainGetListResult.Domain {
		expires, err := time.Parse("01/02/2006", domain.Expires)
		if err != nil {
			fmt.Printf("Error parsing date: %v\n", err)
			continue
		}
		daysUntilExpiry := int(expires.Sub(now).Hours() / 24)
		text += fmt.Sprintf("โดเมน %s\n", domain.Name)
		text += fmt.Sprintf("วันที่สร้างโดเมน %s\n", domain.Created)
		text += fmt.Sprintf("วันที่หมดอายุ %s\n", domain.Expires)
		text += fmt.Sprintf("เหลือเวลา %d\n\n", daysUntilExpiry)
	}

	text += fmt.Sprintf("เตือน: กรุณาต่ออายุภายในระยะเวลาที่กำหนดเพื่อหลีกเลี่ยงการสูญหายของโดเมน!\n\n")

	return text
}

func sendTelegram(chatId string, parseMode string, data *ApiResponse) {
	token := os.Getenv("TOKEN_TELEGRAM")
	url := fmt.Sprintf("https://api.telegram.org/%s/sendMessage", token)

	text := formatReport(data)

	payload := Telegram{
		ChatId:    chatId,
		Text:      text,
		ParseMode: parseMode,
	}
	jsonData, err := json.Marshal(payload)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error sending request: %v", err)
	}

	defer resp.Body.Close()

	_, err = io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading body: %v", err)
	}
}

func fetchNameCheap(chatId string, cfg *Config, list_type string) {

	url := fmt.Sprintf("https://api.namecheap.com/xml.response?ApiUser=%s&ApiKey=%s&UserName=%s&Command=namecheap.domains.getList&ClientIp=%s&ListType=%s&PageSize=100", cfg.NameCheapUser, cfg.NameCheapAPIKey, cfg.NameCheapUser, cfg.NameCheapIP, list_type)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error sending request: %v", err)

	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading body: %v", err)
	}
	var apiResponse ApiResponse
	err = xml.Unmarshal(body, &apiResponse)
	if err != nil {
		fmt.Printf("error: %v", err)
	}

	sendTelegram(chatId, "HTML", &apiResponse)

}

func main() {
	config, err := LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	chatId := os.Getenv("CHAT_ID_DOMAIN")
	loc, _ := time.LoadLocation("Asia/Bangkok")

	fetchNameCheap(chatId, config, "EXPIRING")
	fetchNameCheap(chatId, config, "EXPIRED")

	for {
		now := time.Now().In(loc)
		targetTimes := []time.Time{
			time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, loc),
			time.Date(now.Year(), now.Month(), now.Day(), 18, 0, 0, 0, loc),
		}

		var nextTarget time.Time
		found := false

		for _, target := range targetTimes {
			if target.After(now) {
				nextTarget = target
				found = true
				break
			}
		}

		if !found {
			tomorrow := now.Add(24 * time.Hour)
			nextTarget = time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 10, 0, 0, 0, loc)
		}

		sleep := time.Until(nextTarget)
		log.Printf("จะส่งเวลา: %s (อีก %v)", nextTarget.Format("2006-01-02 15:04:05"), sleep)

		time.Sleep(sleep)

		log.Println("กำลังส่งข้อความ...")
		log.Println("ส่งข้อความเรียบร้อย")

	}

}
