package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Update struct {
	ID        string   `json:"id"`
	Executive string   `json:"executive"`
	Role      string   `json:"role"`
	Company   string   `json:"company"`
	Ticker    string   `json:"ticker"`
	Exchange  string   `json:"exchange"`
	Platform  string   `json:"platform"`
	PostedAt  string   `json:"postedAt"`
	Summary   string   `json:"summary"`
	Themes    []string `json:"themes"`
	Signal    string   `json:"signal"`
	Initials  string   `json:"initials"`
	Color     string   `json:"color"`
}

var sampleUpdates = []Update{
	{
		ID: "update-01", Executive: "Ananya Rao", Role: "Chief Executive Officer",
		Company: "Aster Mobility", Ticker: "ASTERMOB", Exchange: "NSE", Platform: "LinkedIn",
		PostedAt: "2026-12-11T09:15:00+05:30",
		Summary: "Outlined plans to expand the electric vehicle charging network into 40 new cities, with a focus on improving access along major intercity routes.",
		Themes:  []string{"EV infrastructure", "Expansion"}, Signal: "Growth", Initials: "AM", Color: "violet",
	},
	{
		ID: "update-02", Executive: "Rohan Mehta", Role: "Managing Director",
		Company: "Northstar Financial", Ticker: "NORTHFIN", Exchange: "BSE", Platform: "X",
		PostedAt: "2026-12-10T16:40:00+05:30",
		Summary: "Shared a perspective on widening access to digital banking in smaller cities, highlighting the role of local-language tools and assisted services.",
		Themes:  []string{"Digital banking", "Inclusion"}, Signal: "Strategy", Initials: "NF", Color: "teal",
	},
	{
		ID: "update-03", Executive: "Mira Sen", Role: "Chief Sustainability Officer",
		Company: "Kite Consumer", Ticker: "KITECONS", Exchange: "NSE", Platform: "LinkedIn",
		PostedAt: "2026-12-10T11:05:00+05:30",
		Summary: "Announced a packaging pilot designed to reduce virgin plastic use across three product lines, with results to be reviewed after the next quarter.",
		Themes:  []string{"Sustainability", "Packaging"}, Signal: "Operations", Initials: "KC", Color: "coral",
	},
	{
		ID: "update-04", Executive: "Dev Khanna", Role: "Founder & CEO",
		Company: "Orchid Renewables", Ticker: "ORCHIDRE", Exchange: "BSE", Platform: "X",
		PostedAt: "2026-12-09T14:25:00+05:30",
		Summary: "Discussed commissioning a new solar facility and the team's priorities for connecting upcoming capacity to regional transmission infrastructure.",
		Themes:  []string{"Renewables", "Capacity"}, Signal: "Execution", Initials: "OR", Color: "blue",
	},
	{
		ID: "update-05", Executive: "Ishita Kapoor", Role: "Chief Technology Officer",
		Company: "Juniper Systems", Ticker: "JUNIPER", Exchange: "NSE", Platform: "LinkedIn",
		PostedAt: "2026-12-08T10:30:00+05:30",
		Summary: "Reflected on responsible AI adoption, emphasizing internal testing, clear human oversight and incremental deployment in customer-facing workflows.",
		Themes:  []string{"Artificial intelligence", "Governance"}, Signal: "Technology", Initials: "JS", Color: "gold",
	},
	{
		ID: "update-06", Executive: "Kabir Suri", Role: "Executive Director",
		Company: "Meridian Retail", Ticker: "MERIDIAN", Exchange: "BSE", Platform: "X",
		PostedAt: "2026-12-07T17:10:00+05:30",
		Summary: "Highlighted early results from a refreshed store format and plans to use customer feedback to guide the next phase of the retail rollout.",
		Themes:  []string{"Retail", "Customer experience"}, Signal: "Growth", Initials: "MR", Color: "rose",
	},
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("GET /api/updates", updatesHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	shutdownContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-shutdownContext.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("server shutdown failed: %v", err)
		}
	}()

	log.Printf("MarketPulse API listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func updatesHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, sampleUpdates)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("failed to encode API response: %v", err)
	}
}
