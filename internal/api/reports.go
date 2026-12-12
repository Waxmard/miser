package api

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/Waxmard/miser/internal/repository"
)

type reportResponse struct {
	ID        string                     `json:"id"`
	Year      int                        `json:"year"`
	Month     int                        `json:"month"`
	Narrative string                     `json:"narrative"`
	Sections  []repository.ReportSection `json:"sections,omitempty"`
}

func (s *Server) handleLatestReport(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	report, err := s.repo.Reports().GetLatestByKind(ctx, "monthly")
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			jsonOK(w, nil)
			return
		}
		jsonError(w, http.StatusInternalServerError, "failed to get report")
		return
	}

	jsonOK(w, reportResponse{
		ID:        report.ID,
		Year:      report.Year,
		Month:     report.Month,
		Narrative: report.Narrative,
		Sections:  report.Sections,
	})
}
