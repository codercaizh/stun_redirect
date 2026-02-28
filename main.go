package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

const defaultKey = "default"

type RedirectRule struct {
	RedirectURL string    `json:"redirect_url"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type WebhookRequest struct {
	Prefix      string `json:"prefix"`
	RedirectURL string `json:"redirect_url"`
}

type RuleEntry struct {
	Key         string `json:"key"`
	RedirectURL string `json:"redirect_url"`
	UpdatedAt   string `json:"updated_at"`
}

var (
	rules   = make(map[string]*RedirectRule)
	rulesMu sync.RWMutex
	apiKey  string
)

func checkAuth(r *http.Request) bool {
	if apiKey == "" {
		return true
	}
	return r.URL.Query().Get("api_key") == apiKey
}

func main() {
	apiKey = os.Getenv("LUCKY_API_KEY")
	if apiKey == "" {
		log.Println("WARNING: LUCKY_API_KEY not set, authentication disabled")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/stun-webhook", handleWebhook)
	mux.HandleFunc("/rules", handleRules)
	mux.HandleFunc("/", handleRedirect)

	addr := ":8080"
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !checkAuth(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req WebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.RedirectURL == "" {
		http.Error(w, "redirect_url is required", http.StatusBadRequest)
		return
	}

	key := strings.TrimSpace(req.Prefix)
	if key == "" {
		key = defaultKey
	}

	rulesMu.Lock()
	rules[key] = &RedirectRule{
		RedirectURL: req.RedirectURL,
		UpdatedAt:   time.Now(),
	}
	rulesMu.Unlock()

	log.Printf("rule updated: key=%s redirect_url=%s", key, req.RedirectURL)
	fmt.Fprint(w, "success")
}

func handleRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !checkAuth(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	rulesMu.RLock()
	entries := make([]RuleEntry, 0, len(rules))
	for k, v := range rules {
		entries = append(entries, RuleEntry{
			Key:         k,
			RedirectURL: v.RedirectURL,
			UpdatedAt:   v.UpdatedAt.Format(time.RFC3339),
		})
	}
	rulesMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}

func handleRedirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reqPath := strings.TrimPrefix(r.URL.Path, "/")
	parts := strings.SplitN(reqPath, "/", 2)
	prefix := parts[0]

	rulesMu.RLock()
	rule, ok := rules[prefix]
	if !ok {
		rule, ok = rules[defaultKey]
		if !ok {
			rulesMu.RUnlock()
			http.NotFound(w, r)
			return
		}
		// 使用 default key 时，不需要去掉 prefix，保留完整 path
		target := joinURL(rule.RedirectURL, reqPath)
		rulesMu.RUnlock()
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	rulesMu.RUnlock()

	remaining := ""
	if len(parts) > 1 {
		remaining = parts[1]
	}

	target := joinURL(rule.RedirectURL, remaining)
	http.Redirect(w, r, target, http.StatusFound)
}

func joinURL(base, suffix string) string {
	base = strings.TrimRight(base, "/")
	suffix = strings.TrimLeft(suffix, "/")
	if suffix == "" {
		return base
	}
	return base + "/" + path.Clean(suffix)
}
