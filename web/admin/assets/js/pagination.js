let currentPage = 1;
let totalPages = 1;
const currentPageSpan = document.getElementById("currentPage");
const prevPageBtn = document.getElementById("prevPageBtn");
const nextPageBtn = document.getElementById("nextPageBtn");
function updatePaginationButtons() {
  if (currentPageSpan) {
    currentPageSpan.textContent = `Trang ${currentPage} / ${totalPages}`;
  }
  if (prevPageBtn) {
    prevPageBtn.disabled = currentPage <= 1;
  }
  if (nextPageBtn) {
    nextPageBtn.disabled = currentPage >= totalPages;
  }
}
if (prevPageBtn) {
  prevPageBtn.addEventListener("click", () => {
    if (currentPage > 1) {
      currentPage--;
      loadLeads(searchInput?.value || "");
    }
  });
}
if (nextPageBtn) {
  nextPageBtn.addEventListener("click", () => {
    if (currentPage < totalPages) {
      currentPage++;
      loadLeads(searchInput?.value || "");
    }
  });
}
updatePaginationButtons();