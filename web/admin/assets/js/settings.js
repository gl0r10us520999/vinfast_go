document.addEventListener("DOMContentLoaded", async () => {
  await loadSettings();
  const saveBtn = document.getElementById("saveBtn");
  saveBtn.addEventListener("click", saveSettings);
});
async function loadSettings() {
  try {
    const response = await fetch("/api/settings");
    if (!response.ok) {
      throw new Error("Load settings failed");
    }
    const settings = await response.json();
    document.getElementById("site_name").value = settings.site_name || "";
    document.getElementById("phone").value = settings.phone || "";
    document.getElementById("email").value = settings.email || "";
    document.getElementById("address").value = settings.address || "";
    document.getElementById("facebook").value = settings.facebook || "";
    document.getElementById("zalo").value = settings.zalo || "";
    document.getElementById("logo_url").value = settings.logo_url || "";
  } catch (err) {
    console.error(err);
    alert("Không tải được cấu hình website");
  }
}
async function saveSettings() {
  try {
    const payload = {
      site_name: document.getElementById("site_name").value,
      phone: document.getElementById("phone").value,
      email: document.getElementById("email").value,
      address: document.getElementById("address").value,
      facebook: document.getElementById("facebook").value,
      zalo: document.getElementById("zalo").value,
      logo_url: document.getElementById("logo_url").value,
    };
    const response = await fetch("/api/settings", {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(payload),
    });
    if (!response.ok) {
      throw new Error("Update failed");
    }
    alert("Lưu cấu hình thành công");
  } catch (err) {
    console.error(err);
    alert("Lưu cấu hình thất bại");
  }
}
