package handlers

import (
	"fmt"
	"net/http"

	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// PortfolioHandler handles portfolio API endpoints.
type PortfolioHandler struct {
	portfolio *service.PortfolioService
}

// NewPortfolioHandler creates a new portfolio handler.
func NewPortfolioHandler(portfolio *service.PortfolioService) *PortfolioHandler {
	return &PortfolioHandler{portfolio: portfolio}
}

// Summary handles GET /api/v1/portfolio/summary.
func (h *PortfolioHandler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.portfolio.GetSummary(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

// ReviewExport handles GET /api/v1/portfolio/review-export.
func (h *PortfolioHandler) ReviewExport(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}

	summary, err := h.portfolio.GetSummary(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if format == "html" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		renderReviewHTML(w, summary)
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

func renderReviewHTML(w http.ResponseWriter, summary *service.PortfolioSummary) {
	w.Write([]byte(`<!DOCTYPE html>
<html><head><title>AI Experiment Hub - Portfolio Review</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, sans-serif; max-width: 900px; margin: 0 auto; padding: 20px; }
h1 { border-bottom: 2px solid #333; padding-bottom: 10px; }
.kpis { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; margin: 20px 0; }
.kpi { background: #f5f5f5; padding: 16px; border-radius: 8px; text-align: center; }
.kpi .value { font-size: 2em; font-weight: bold; color: #2563eb; }
.kpi .label { color: #666; font-size: 0.85em; }
table { width: 100%; border-collapse: collapse; margin: 20px 0; }
th, td { padding: 8px 12px; text-align: left; border-bottom: 1px solid #ddd; }
th { background: #f5f5f5; font-weight: 600; }
.flag { background: #fef3c7; color: #92400e; padding: 2px 6px; border-radius: 4px; font-size: 0.8em; margin: 0 2px; }
@media print { .kpis { grid-template-columns: repeat(4, 1fr); } body { font-size: 11px; } }
</style></head><body>`))

	w.Write([]byte(`<h1>Portfolio Review Summary</h1>`))
	w.Write([]byte(`<p>Generated: ` + summary.GeneratedAt.Format("2006-01-02 15:04") + `</p>`))

	// KPIs
	w.Write([]byte(`<div class="kpis">`))
	writeKPI(w, "Total", summary.KPIs.TotalExperiments)
	writeKPI(w, "Active", summary.KPIs.ActiveExperiments)
	writeKPI(w, "Missing Baseline", summary.KPIs.ExperimentsMissingBaseline)
	writeKPI(w, "Stale", summary.KPIs.StaleExperiments)
	w.Write([]byte(`</div>`))

	// Table
	w.Write([]byte(`<table><thead><tr><th>Title</th><th>Owner</th><th>Team</th><th>Status</th><th>Score</th><th>Spend</th><th>Decision</th><th>Flags</th></tr></thead><tbody>`))
	for _, exp := range summary.Experiments {
		score := "-"
		if exp.CompositeScore != nil {
			score = fmt.Sprintf("%.1f", *exp.CompositeScore)
		}
		decision := "-"
		if exp.LatestDecision != nil {
			decision = *exp.LatestDecision
		}
		flags := ""
		for _, f := range exp.Flags {
			flags += `<span class="flag">` + f + `</span>`
		}
		w.Write([]byte(`<tr><td>` + exp.Title + `</td><td>` + exp.OwnerName + `</td><td>` + exp.Team + `</td><td>` + exp.Status + `</td><td>` + score + `</td><td>$` + fmt.Sprintf("%.0f", exp.TotalSpend) + `</td><td>` + decision + `</td><td>` + flags + `</td></tr>`))
	}
	w.Write([]byte(`</tbody></table></body></html>`))
}

func writeKPI(w http.ResponseWriter, label string, value int) {
	w.Write([]byte(fmt.Sprintf(`<div class="kpi"><div class="value">%d</div><div class="label">%s</div></div>`, value, label)))
}
