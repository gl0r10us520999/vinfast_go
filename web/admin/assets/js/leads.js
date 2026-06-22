const tbody = document.getElementById("leadsTableBody");
const searchInput = document.getElementById("searchInput");
const exportBtn = document.getElementById("exportBtn");
const limit = 10;
function createCell(value) {
  const td = document.createElement("td");
  td.textContent = value ?? "";
  return td;
}
function createDeleteButton(leadId) {
  const button = document.createElement("button");
  button.className = "delete-btn";
  button.textContent = "Xóa";
  button.addEventListener("click", async (event) => {
    event.stopPropagation();
    await deleteLead(leadId);
  });
  return button;
}
function renderEmptyStats() {
  tbody.replaceChildren();
  const tr = document.createElement("tr");
  const td = document.createElement("td");
  td.colSpan = 7;
  td.textContent = "Không có dữ liệu";
  tr.appendChild(td);
  tbody.appendChild(tr);
}
function renderLeads(leads) {
  tbody.replaceChildren();
  if (!leads || leads.length === 0) {
    renderEmptyStats();
    return;
  }
  leads.forEach((lead) => {
    const tr = document.createElement("tr");
    tr.style.cursor = "pointer";
    tr.addEventListener("click", () => {
      openLeadDetail(lead.id);
    });
    const createdAt = lead.created_at
      ? new Date(lead.created_at).toLocaleString("vi-VN")
      : "";
    tr.appendChild(createCell(lead.id));
    tr.appendChild(createCell(lead.full_name));
    tr.appendChild(createCell(lead.phone));
    tr.appendChild(createCell(lead.email));
    tr.appendChild(createCell(lead.car_model));
    tr.appendChild(createCell(createdAt));
    const actionTd = document.createElement("td");
    actionTd.appendChild(createDeleteButton(lead.id));
    tr.appendChild(actionTd);
    tbody.appendChild(tr);
  });
}
async function loadLeads(keyword = "") {
  try {
    const response = await fetch(
      `/api/leads?page=${currentPage}&limit=${limit}&q=${encodeURIComponent(
        keyword,
      )}`,
      {
        credentials: "include",
      },
    );
    if (response.status === 401) {
      handleAuthError();
      return;
    }
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    const result = await response.json();
    document.getElementById("totalLeads").textContent = result.total;
    document.getElementById("totalPages").textContent = result.total_pages;
    renderLeads(result.leads);
    currentPage = result.page;
    totalPages = result.total_pages;
    updatePaginationButtons();
  } catch (error) {
    console.error("Load leads failed:", error);
    alert("Không thể tải danh sách lead.");
  }
}
async function deleteLead(id) {
  try {
    const confirmed = confirm(`Bạn có chắc muốn xóa lead #${id}?`);
    if (!confirmed) {
      return;
    }
    const response = await fetch(`/api/leads/${id}`, {
      method: "DELETE",
      credentials: "include",
    });
    if (response.status === 401) {
      handleAuthError();
      return;
    }
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    await loadDashboardStats();
    if (currentPage > 1 && tbody.children.length === 1) {
      currentPage--;
    }
    await loadLeads(searchInput?.value || "");
    if (currentPage > totalPages && totalPages > 0) {
      currentPage = totalPages;
      await loadLeads(searchInput?.value || "");
    }
  } catch (error) {
    console.error("Delete failed:", error);
    alert("Xóa lead thất bại.");
  }
}
let searchTimeoutId;
if (searchInput) {
  searchInput.addEventListener("input", (event) => {
    clearTimeout(searchTimeoutId);
    const keyword = event.target.value;
    searchTimeoutId = setTimeout(() => {
      currentPage = 1;
      loadLeads(keyword);
    }, 300);
  });
}
if (exportBtn) {
  exportBtn.addEventListener("click", () => {
    window.open("/api/leads/export", "_blank");
  });
}
