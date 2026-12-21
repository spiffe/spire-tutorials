// fezzibank-webapp is the demo banking frontend used by the SPIRE Envoy
// tutorials. It renders a customer portal page built from three JSON
// documents (profile, balance and transactions) that it fetches over plain
// HTTP. In the tutorials those requests go through an Envoy sidecar, which
// handles authentication to the backend using SPIRE-issued identities.
//
// Each section of the page is shown only if its request succeeds, so the page
// reflects exactly which requests Envoy allowed through.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/hashicorp/hcl"
)

type config struct {
	Port                int    `hcl:"port"`
	Address             string `hcl:"address"`
	BalanceDataPath     string `hcl:"balanceDataPath"`
	ProfileDataPath     string `hcl:"profileDataPath"`
	TransactionDataPath string `hcl:"transactionDataPath"`
}

type profile struct {
	Name    string `json:"Name"`
	Address string `json:"Address"`
}

type balance struct {
	Balance float64 `json:"balance"`
}

type transaction struct {
	Description string   `json:"description"`
	Debit       *float64 `json:"debit"`
	Credit      *float64 `json:"credit"`
}

type transactions struct {
	Transactions []transaction `json:"transactions"`
}

// page holds whatever data could be fetched. A nil field means the request
// for it failed or was denied, and that section is left out of the page.
type page struct {
	Profile      *profile
	Balance      *balance
	Transactions *transactions
}

var client = &http.Client{Timeout: 5 * time.Second}

func main() {
	configPath := flag.String("config", "fezzibank-webapp.conf", "path to the configuration file")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		renderPage(w, fetchPage(r.Context(), cfg))
	})

	addr := net.JoinHostPort(cfg.Address, strconv.Itoa(cfg.Port))
	log.Printf("Fezzibank webapp listening on %s", addr)
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func loadConfig(path string) (*config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := new(config)
	if err := hcl.Decode(cfg, string(data)); err != nil {
		return nil, fmt.Errorf("unable to decode configuration: %w", err)
	}
	if cfg.Port == 0 {
		return nil, fmt.Errorf("port must be set")
	}
	return cfg, nil
}

func fetchPage(ctx context.Context, cfg *config) page {
	var p page
	p.Profile = fetchJSON[profile](ctx, cfg.ProfileDataPath)
	p.Balance = fetchJSON[balance](ctx, cfg.BalanceDataPath)
	p.Transactions = fetchJSON[transactions](ctx, cfg.TransactionDataPath)
	return p
}

// fetchJSON fetches url and decodes the response into a T. It returns nil,
// and logs why, if the request fails or does not return 200 OK.
func fetchJSON[T any](ctx context.Context, url string) *T {
	if url == "" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Invalid URL %q: %v", url, err)
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Request to %s failed: %v", url, err)
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("Request to %s returned %s", url, resp.Status)
		return nil
	}
	v := new(T)
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		log.Printf("Unable to decode response from %s: %v", url, err)
		return nil
	}
	return v
}

func renderPage(w http.ResponseWriter, p page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pageTemplate.Execute(w, p); err != nil {
		log.Printf("Unable to render page: %v", err)
	}
}

func formatAmount(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

var pageTemplate = template.Must(template.New("page").Funcs(template.FuncMap{
	"amount": formatAmount,
}).Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Scrooge McBank: Customer Portal</title>
<style>
  body { margin: 0; background: #fafafa; color: #333; font-family: "Helvetica Neue", Helvetica, Arial, sans-serif; }
  header { background: #fff; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.3); padding: 20px 12px; }
  header h1 { margin: 0; font-size: 26px; font-weight: 400; letter-spacing: 0.5px; text-transform: uppercase; color: #222; }
  header h1 span { font-weight: 300; color: #444; }
  main { padding: 120px 55px 40px; font-size: 16px; }
  .profile p { margin: 4px 0; }
  .balance { margin: 24px 0 0; font-weight: bold; }
  table { width: 100%; border-collapse: collapse; font-size: 14px; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.3); }
  th { background: #a9a9a9; font-weight: bold; padding: 16px; }
  td { padding: 16px; border-top: 1px solid #ddd; }
  td + td { border-left: 1px solid #ddd; text-align: right; }
  tbody tr:nth-child(odd) td { background: #f2f2f2; }
  tbody tr:nth-child(even) td { background: #fff; }
</style>
</head>
<body>
<header><h1>Scrooge McBank: <span>Customer Portal</span></h1></header>
<main>
{{- with .Profile}}
<div class="profile">
  <p><b>Name:</b> {{.Name}}</p>
  <p><b>Address:</b> {{.Address}}</p>
</div>
{{- end}}
{{- with .Balance}}
<p class="balance">Your current balance is {{amount .Balance}}</p>
{{- end}}
{{- with .Transactions}}
<table>
  <thead><tr><th>Description</th><th>Debit</th><th>Credit</th></tr></thead>
  <tbody>
  {{- range .Transactions}}
  <tr><td>{{.Description}}</td><td>{{with .Debit}}${{amount .}}{{end}}</td><td>{{with .Credit}}${{amount .}}{{end}}</td></tr>
  {{- end}}
  </tbody>
</table>
{{- end}}
</main>
</body>
</html>
`))
