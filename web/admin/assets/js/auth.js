const logoutBtn = document.getElementById("logoutBtn");
function handleAuthError() {
  alert("Phiên đăng nhập đã hết hạn.");
  window.location.replace("/admin/login");
}
if (logoutBtn) {
  logoutBtn.addEventListener("click", async () => {
    try {
      const response = await fetch("/api/auth/logout", {
        method: "POST",
        credentials: "include",
      });
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
      }
      window.location.replace("/admin/login");
    } catch (error) {
      console.error("Logout failed:", error);
      alert("Đăng xuất thất bại.");
    }
  });
}