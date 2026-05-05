package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Waxmard/miser/internal/repository"
)

type reportRepo struct {
	db *sql.DB
}

func (r *reportRepo) Create(ctx context.Context, report *repository.Report) error {
	var sectionsJSON *string
	if len(report.Sections) > 0 {
		b, err := json.Marshal(report.Sections)
		if err != nil {
			return fmt.Errorf("marshal sections: %w", err)
		}
		s := string(b)
		sectionsJSON = &s
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO reports (id, year, month, kind, narrative, data, sections, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		report.ID, report.Year, report.Month, report.Kind, report.Narrative, report.Data, sectionsJSON,
		report.CreatedAt.Format(timeFormat),
	)
	if err != nil {
		return fmt.Errorf("insert report: %w", err)
	}
	return nil
}

func scanReport(row *sql.Row) (*repository.Report, error) {
	var rpt repository.Report
	var createdAt string
	var sectionsJSON sql.NullString
	err := row.Scan(&rpt.ID, &rpt.Year, &rpt.Month, &rpt.Kind, &rpt.Narrative, &rpt.Data, &sectionsJSON, &createdAt)
	if err != nil {
		return nil, err
	}
	if sectionsJSON.Valid {
		if err := json.Unmarshal([]byte(sectionsJSON.String), &rpt.Sections); err != nil {
			return nil, fmt.Errorf("unmarshal sections: %w", err)
		}
	}
	rpt.CreatedAt = parseTime(createdAt)
	return &rpt, nil
}

func (r *reportRepo) GetLatest(ctx context.Context) (*repository.Report, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, year, month, kind, narrative, data, sections, created_at FROM reports ORDER BY year DESC, month DESC, created_at DESC LIMIT 1`,
	)
	rpt, err := scanReport(row)
	if err != nil {
		return nil, fmt.Errorf("get latest report: %w", err)
	}
	return rpt, nil
}

func (r *reportRepo) GetLatestByKind(ctx context.Context, kind string) (*repository.Report, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, year, month, kind, narrative, data, sections, created_at FROM reports WHERE kind = ? ORDER BY year DESC, month DESC, created_at DESC LIMIT 1`,
		kind,
	)
	rpt, err := scanReport(row)
	if err != nil {
		return nil, fmt.Errorf("get latest report by kind: %w", err)
	}
	return rpt, nil
}

func (r *reportRepo) GetByMonth(ctx context.Context, year, month int, kind string) (*repository.Report, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, year, month, kind, narrative, data, sections, created_at FROM reports WHERE year = ? AND month = ? AND kind = ?`,
		year, month, kind,
	)
	rpt, err := scanReport(row)
	if err != nil {
		return nil, fmt.Errorf("get report by month: %w", err)
	}
	return rpt, nil
}
