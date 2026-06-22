package models

type DashboardStats struct {
	TotalLeads  int             `json:"total_leads"`
	TodayLeads  int             `json:"today_leads"`
	WeekLeads   int             `json:"week_leads"`
	MonthLeads  int             `json:"month_leads"`
	ModelStats  []ModelStat     `json:"model_stats"`
	DailyStats  []DailyLeadStat `json:"daily_stats"`
	RecentLeads []RecentLead    `json:"recent_leads"`
}
type ModelStat struct {
	Model string `json:"model"`
	Count int    `json:"count"`
}
type DailyLeadStat struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}
type RecentLead struct {
	ID        int    `json:"id"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"`
	CarModel  string `json:"car_model"`
	CreatedAt string `json:"created_at"`
}
