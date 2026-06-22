const leadModal = document.getElementById("leadModal");
const closeModal = document.getElementById("closeModal");
const leadDetail = document.getElementById("leadDetail");
async function openLeadDetail(id) {
  try {
    const response = await fetch(`/api/leads/${id}`, {
      credentials: "include",
    });
    if (response.status === 401) {
      handleAuthError();
      return;
    }
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    const lead = await response.json();
    leadDetail.innerHTML = `
      <div class="detail-row">
        <span class="detail-label">
          ID:
        </span>
        ${lead.id}
      </div>
      <div class="detail-row">
        <span class="detail-label">
          Họ tên:
        </span>
        ${lead.full_name}
      </div>
      <div class="detail-row">
        <span class="detail-label">
          Điện thoại:
        </span>
        ${lead.phone}
      </div>
      <div class="detail-row">
        <span class="detail-label">
          Email:
        </span>
        ${lead.email || "-"}
      </div>
      <div class="detail-row">
        <span class="detail-label">
          Xe:
        </span>
        ${lead.car_model}
      </div>
      <div class="detail-row">
        <span class="detail-label">
          Ngày tạo:
        </span>
        ${new Date(lead.created_at).toLocaleString("vi-VN")}
      </div>
    `;
    leadModal.style.display = "block";
  } catch (error) {
    console.error(error);
    alert("Không tải được chi tiết lead");
  }
}
if (closeModal && leadModal) {
  closeModal.addEventListener("click", () => {
    leadModal.style.display = "none";
  });
  window.addEventListener("click", (event) => {
    if (event.target === leadModal) {
      leadModal.style.display = "none";
    }
  });
}