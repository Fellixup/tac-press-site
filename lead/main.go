// lead: tiny HTTP endpoint behind Caddy that forwards quote-form requests to Telegram.
// Env: TELEGRAM_BOT_TOKEN, TELEGRAM_CHAT_ID (set in Railway, never in the repo). LEAD_ADDR (default 127.0.0.1:9000).
package main

import (
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type lead struct {
	Type, Vol, Pres, Qty, Name, Phone, Note, Lang, Page, Website string
	UTM                                                          map[string]string `json:"utm"`
}

var (
	mu   sync.Mutex
	hits = map[string][]time.Time{}
)

// allow at most 5 requests per IP per 10 minutes
func allowed(ip string) bool {
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	keep := hits[ip][:0]
	for _, t := range hits[ip] {
		if now.Sub(t) < 10*time.Minute {
			keep = append(keep, t)
		}
	}
	if len(keep) >= 5 {
		hits[ip] = keep
		return false
	}
	hits[ip] = append(keep, now)
	if len(hits) > 10000 {
		hits = map[string][]time.Time{}
	}
	return true
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > n {
		s = string([]rune(s)[:n]) + "…"
	}
	return s
}

func digits(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n++
		}
	}
	return n
}

func reply(w http.ResponseWriter, code int, ok bool) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"ok":%t}`, ok)
}

func handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, false)
		return
	}
	token, chat := os.Getenv("TELEGRAM_BOT_TOKEN"), os.Getenv("TELEGRAM_CHAT_ID")
	if token == "" || chat == "" {
		log.Print("lead: TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID is not set")
		reply(w, http.StatusServiceUnavailable, false)
		return
	}
	// Caddy copies the X-Forwarded-For it received from Railway's edge into X-Client-Chain.
	// The last entry is the one the edge itself appended, so a client cannot spoof it.
	ip := r.Header.Get("X-Client-Chain")
	if i := strings.LastIndexByte(ip, ','); i >= 0 {
		ip = ip[i+1:]
	}
	if ip = strings.TrimSpace(ip); ip == "" {
		ip = r.RemoteAddr
	}
	if !allowed(ip) {
		reply(w, http.StatusTooManyRequests, false)
		return
	}
	var l lead
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&l); err != nil {
		reply(w, http.StatusBadRequest, false)
		return
	}
	if l.Website != "" { // honeypot: bots fill every field; pretend success
		reply(w, http.StatusOK, true)
		return
	}
	if d := digits(l.Phone); d < 7 || d > 15 {
		reply(w, http.StatusBadRequest, false)
		return
	}
	e := func(s string, n int) string { return html.EscapeString(clip(s, n)) }
	var b strings.Builder
	b.WriteString("🟡 <b>TAC Press — yangi ariza</b>\n\n")
	row := func(k, v string) {
		if v != "" {
			fmt.Fprintf(&b, "<b>%s:</b> %s\n", k, v)
		}
	}
	row("Telefon", e(l.Phone, 40))
	row("Ism / kompaniya", e(l.Name, 120))
	row("Idish turi", e(l.Type, 80))
	row("Hajm", e(l.Vol, 60))
	row("Bosim", e(l.Pres, 60))
	row("Soni", e(l.Qty, 20))
	row("Izoh", e(l.Note, 1500))
	var src []string
	for _, k := range []string{"utm_source", "utm_medium", "utm_campaign", "utm_content", "utm_term", "gclid", "fbclid", "yclid"} {
		if v := l.UTM[k]; v != "" {
			src = append(src, k+"="+clip(v, 80))
		}
	}
	if len(src) > 0 {
		row("Manba", html.EscapeString(strings.Join(src, ", ")))
	} else {
		row("Manba", "to'g'ridan-to'g'ri / organik")
	}
	row("Til", e(l.Lang, 5))
	row("Sahifa", e(l.Page, 200))

	form := url.Values{"chat_id": {chat}, "text": {b.String()}, "parse_mode": {"HTML"}, "disable_web_page_preview": {"true"}}
	c := &http.Client{Timeout: 10 * time.Second}
	api := os.Getenv("TELEGRAM_API_BASE") // only for local tests
	if api == "" {
		api = "https://api.telegram.org"
	}
	resp, err := c.PostForm(api+"/bot"+token+"/sendMessage", form)
	if err != nil {
		log.Printf("lead: telegram request failed: %v", strings.ReplaceAll(err.Error(), token, "***"))
		reply(w, http.StatusBadGateway, false)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("lead: telegram answered %d", resp.StatusCode)
		reply(w, http.StatusBadGateway, false)
		return
	}
	reply(w, http.StatusOK, true)
}

func main() {
	addr := os.Getenv("LEAD_ADDR")
	if addr == "" {
		addr = "127.0.0.1:9000"
	}
	http.HandleFunc("/api/lead", handle)
	log.Printf("lead: listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
