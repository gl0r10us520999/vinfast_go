const totalLeadsEl = document.getElementById("totalLeads");
const todayLeadsEl = document.getElementById("todayLeads");
const weekLeadsEl = document.getElementById("weekLeads");
const monthLeadsEl = document.getElementById("monthLeads");
const modelStatsEl = document.getElementById("modelStats");
const recentLeadsEl = document.getElementById("recentLeads");
async function loadDashboardStats() {
  try {
    const response = await fetch("/api/dashboard/stats", {
      credentials: "include",
    });
    if (response.status === 401) {
      handleAuthError();
      return;
    }
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    const stats = await response.json();
    totalLeadsEl.textContent = stats.total_leads;
    todayLeadsEl.textContent = stats.today_leads;
    weekLeadsEl.textContent = stats.week_leads;
    monthLeadsEl.textContent = stats.month_leads;
    renderModelStats(stats.model_stats || []);
    renderLeadChart(stats.daily_stats || []);
    renderModelChart(stats.model_stats || []);
    renderRecentLeads(stats.recent_leads || []);
  } catch (error) {
    console.error("Load stats failed", error);
  }
}
function renderModelStats(stats) {
  modelStatsEl.innerHTML = "";
  if (!Array.isArray(stats) || stats.length === 0) {
    modelStatsEl.innerHTML = "<p>Chưa có dữ liệu</p>";
    return;
  }
  stats.forEach((item) => {
    modelStatsEl.innerHTML += `
      <div class="model-item">
        <span>${item.model}</span>
        <strong>${item.count}</strong>
      </div>
    `;
  });
}
function renderRecentLeads(leads) {
  recentLeadsEl.innerHTML = "";
  if (!Array.isArray(leads)) {
    return;
  }
  leads.forEach((lead) => {
    recentLeadsEl.innerHTML += `
      <div class="recent-lead">
        <div class="recent-name">${lead.full_name}</div>
        <div class="recent-model">${lead.car_model}</div>
        <div class="recent-time">${lead.created_at}</div>
      </div>
    `;
  });
}