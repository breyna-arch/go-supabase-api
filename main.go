package main
import (
	"encoding/json"
	"net/http"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type healthResponse struct {
	Status string `json:"status"`
}

var testName string

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
}

func detailsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(healthResponse{Status: testName})
}

func fetchTestName(baseURL, apiKey string) (string, error) {
	url := fmt.Sprintf("%s/rest/v1/testValuesExtension?id=eq.1&select=testName", baseURL)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("apikey", apiKey)
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("supabase returned status %d", resp.StatusCode)
	}

	var rows []struct {
		TestName string `json:"testName"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("no row found with id=1")
	}
	return rows[0].TestName, nil
}

func main() {
	godotenv.Load()

	baseURL := os.Getenv("SUPABASE_URL")
	if baseURL == "" {
		log.Fatal("SUPABASE_URL environment variable is missing")
	}

	apiKey := os.Getenv("SUPABASE_SECRET_KEY")
	if apiKey == "" {
		log.Fatal("SUPABASE_SECRET_KEY environment variable is missing")
	}

	name, err := fetchTestName(baseURL, apiKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fetchTestName failed: %v\n", err)
		os.Exit(1)
	}
	testName = name

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/details", detailsHandler)
	http.ListenAndServe(":8080", nil)
}
