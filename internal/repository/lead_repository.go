package repository

import (
	"database/sql"
	"vinfast_go/internal/models"
)

type LeadRepository struct {
	db *sql.DB
}

func NewLeadRepository(db *sql.DB) *LeadRepository {
	return &LeadRepository{db: db}
}
func (r *LeadRepository) CreateLead(lead *models.Lead) error {
	query := `INSERT INTO leads (full_name, email, phone, car_model) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	err := r.db.QueryRow(query, lead.FullName, lead.Email, lead.Phone, lead.CarModel).Scan(&lead.ID, &lead.CreatedAt)
	return err
}
func (r *LeadRepository) GetAllLeads() ([]*models.Lead, error) {
	rows, err := r.db.Query(`SELECT id, full_name, email, phone, car_model, created_at FROM leads ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var leads []*models.Lead
	for rows.Next() {
		var lead models.Lead
		err := rows.Scan(&lead.ID, &lead.FullName, &lead.Email, &lead.Phone, &lead.CarModel, &lead.CreatedAt)
		if err != nil {
			return nil, err
		}
		leads = append(leads, &lead)
	}
	return leads, nil
}
func (r *LeadRepository) GetLeadByID(id int) (*models.Lead, error) {
	var lead models.Lead
	err := r.db.QueryRow(`SELECT id, full_name, email, phone, car_model, created_at FROM leads WHERE id = $1`, id).
		Scan(&lead.ID, &lead.FullName, &lead.Email, &lead.Phone, &lead.CarModel, &lead.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &lead, nil
}
func (r *LeadRepository) DeleteLeadByID(id int) error {
	_, err := r.db.Exec(`DELETE FROM leads WHERE id = $1`, id)
	return err
}
func (r *LeadRepository) SearchLeads(keyword string) ([]*models.Lead, error) {
	rows, err := r.db.Query(`
        SELECT
            id,
            full_name,
            email,
            phone,
            car_model,
            created_at
        FROM leads
        WHERE
            full_name ILIKE $1
            OR phone ILIKE $1
            OR email ILIKE $1
			OR car_model ILIKE $1
        ORDER BY created_at DESC
    `, "%"+keyword+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	leads := make([]*models.Lead, 0)
	for rows.Next() {
		var lead models.Lead
		if err := rows.Scan(
			&lead.ID,
			&lead.FullName,
			&lead.Email,
			&lead.Phone,
			&lead.CarModel,
			&lead.CreatedAt,
		); err != nil {
			return nil, err
		}
		leads = append(leads, &lead)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return leads, nil
}
func (r *LeadRepository) UpdateLead(
	lead *models.Lead,
) error {
	result, err := r.db.Exec(`
        UPDATE leads
        SET
            full_name = $1,
            email = $2,
            phone = $3,
            car_model = $4
        WHERE id = $5
    `,
		lead.FullName,
		lead.Email,
		lead.Phone,
		lead.CarModel,
		lead.ID,
	)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
func (r *LeadRepository) GetLeadsPaginated(
	page int,
	limit int,
	keyword string,
) ([]*models.Lead, int, error) {
	offset := (page - 1) * limit
	search := "%" + keyword + "%"
	var total int
	err := r.db.QueryRow(`
	SELECT COUNT(*)
	FROM leads
	WHERE
		$1 = '' OR
		full_name ILIKE $2 OR
		phone ILIKE $2 OR
		email ILIKE $2
`,
		keyword,
		search,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(`
	SELECT
		id,
		full_name,
		email,
		phone,
		car_model,
		created_at
	FROM leads
	WHERE
		$1 = '' OR
		full_name ILIKE $2 OR
		phone ILIKE $2 OR
		email ILIKE $2
	ORDER BY created_at DESC
	LIMIT $3
	OFFSET $4
`,
		keyword,
		search,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	leads := make([]*models.Lead, 0)
	for rows.Next() {
		var lead models.Lead
		if err := rows.Scan(
			&lead.ID,
			&lead.FullName,
			&lead.Email,
			&lead.Phone,
			&lead.CarModel,
			&lead.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		leads = append(
			leads,
			&lead,
		)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return leads, total, nil
}
func (r *LeadRepository) CountLeads() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM leads`).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
func (r *LeadRepository) GetDashboardStats() (
	*models.DashboardStats,
	error,
) {
	data := &models.DashboardStats{}
	err := r.db.QueryRow(`
		SELECT COUNT(*)
		FROM leads
	`).Scan(
		&data.TotalLeads,
	)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(`
		SELECT COUNT(*)
		FROM leads
		WHERE created_at >= CURRENT_DATE
	`).Scan(
		&data.TodayLeads,
	)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(`
		SELECT COUNT(*)
		FROM leads
		WHERE created_at >= NOW() - INTERVAL '7 days'
	`).Scan(
		&data.WeekLeads,
	)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(`
		SELECT COUNT(*)
		FROM leads
		WHERE created_at >= DATE_TRUNC(
			'month',
			NOW()
		)
	`).Scan(
		&data.MonthLeads,
	)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(`
	SELECT
		car_model,
		COUNT(*)
	FROM leads
	GROUP BY car_model
	ORDER BY COUNT(*) DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var stat models.ModelStat
		err := rows.Scan(
			&stat.Model,
			&stat.Count,
		)
		if err != nil {
			return nil, err
		}
		data.ModelStats = append(
			data.ModelStats,
			stat,
		)
	}
	rows, err = r.db.Query(`
	SELECT
		TO_CHAR(
			DATE(created_at),
			'DD/MM'
		),
		COUNT(*)
	FROM leads
	WHERE created_at >= NOW() - INTERVAL '7 days'
	GROUP BY DATE(created_at)
	ORDER BY DATE(created_at)
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var stat models.DailyLeadStat
		err := rows.Scan(
			&stat.Date,
			&stat.Count,
		)
		if err != nil {
			return nil, err
		}
		data.DailyStats = append(
			data.DailyStats,
			stat,
		)
	}
	rows, err = r.db.Query(`
	SELECT
		id,
		full_name,
		phone,
		car_model,
		TO_CHAR(
			created_at,
			'DD/MM/YYYY HH24:MI'
		)
	FROM leads
	ORDER BY created_at DESC
	LIMIT 5
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var lead models.RecentLead
		err := rows.Scan(
			&lead.ID,
			&lead.FullName,
			&lead.Phone,
			&lead.CarModel,
			&lead.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		data.RecentLeads =
			append(
				data.RecentLeads,
				lead,
			)
	}
	return data, nil
}
func (r *LeadRepository) GetAllLeadsForExport() (
	[]*models.Lead,
	error,
) {
	rows, err := r.db.Query(`
		SELECT
			id,
			full_name,
			email,
			phone,
			car_model,
			created_at
		FROM leads
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var leads []*models.Lead
	for rows.Next() {
		var lead models.Lead
		err := rows.Scan(
			&lead.ID,
			&lead.FullName,
			&lead.Email,
			&lead.Phone,
			&lead.CarModel,
			&lead.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		leads = append(
			leads,
			&lead,
		)
	}
	return leads, nil
}
