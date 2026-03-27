package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// sonucu paketlemek için struct oluşturma
type Response struct {
	Email string `json:"email"`
	Found bool   `json:"found"`
}

func checkEmail(email string) bool {
	// dosya açma 
	
	file, err := os.Open("../data/leaks_example.txt")

	if err != nil {
		fmt.Println("Error opening file:", err)
		return false
	}

	// dosya kapatma
	defer file.Close()

	// dosyayı satır satır okuma
	scanner := bufio.NewScanner(file)

	// Aranan email'i sağlama almak için temizle ve küçük harfe çevir
	cleanSearchEmail := strings.TrimSpace(strings.ToLower(email))

	// dosya sonuna kadar tek tek satırları okuma
	for scanner.Scan() {
		// o anki satırı alma, temizleme ve KÜÇÜK harfe çevirme (Kritik nokta)
		line := strings.TrimSpace(strings.ToLower(scanner.Text()))

		// eğer o anki satır kullanıcıdan alınan email adresine eşitse
		if line == cleanSearchEmail {
			return true // eşleşme bulunduğunda true döndürme
		}
	}

	return false // dosya sonuna kadar eşleşme bulunmazsa false döndürme
}

func handler(w http.ResponseWriter, r *http.Request) {
	// cors ayarları: Frontend'in backend'e erişebilmesi için gerekli
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// URL'den email parametresini alma
	email := r.URL.Query().Get("email")
	
	// Email parametresi varsa kontrol et
	found := false
	if email != "" {
		found = checkEmail(email)
	}

	// veriyi paketleme ve json formatında gönderme
	res := Response{
		Email: email,
		Found: found,
	}
	json.NewEncoder(w).Encode(res)
}

func main() {
	// Router ayarı
	http.HandleFunc("/check", handler)

	fmt.Println("Server is running on http://localhost:8080")

	// Sunucuyu başlatma
	http.ListenAndServe(":8080", nil)
}