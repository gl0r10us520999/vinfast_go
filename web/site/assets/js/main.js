document.addEventListener("DOMContentLoaded", () => {
  /* =====================
   HERO SLIDER
===================== */
  const slides = document.querySelectorAll(".slide");
  const dots = document.querySelectorAll(".dot");
  let currentSlide = 0;
  function showSlide(index) {
    if (slides.length === 0) {
      return;
    }
    slides.forEach((slide) => {
      slide.classList.remove("active");
    });
    dots.forEach((dot) => {
      dot.classList.remove("active");
    });
    slides[index].classList.add("active");
    dots[index]?.classList.add("active");
  }
  document.querySelector(".slider-next")?.addEventListener("click", () => {
    currentSlide++;
    if (currentSlide >= slides.length) {
      currentSlide = 0;
    }
    showSlide(currentSlide);
  });
  document.querySelector(".slider-prev")?.addEventListener("click", () => {
    currentSlide--;
    if (currentSlide < 0) {
      currentSlide = slides.length - 1;
    }
    showSlide(currentSlide);
  });
  if (slides.length > 0) {
    setInterval(() => {
      currentSlide++;
      if (currentSlide >= slides.length) {
        currentSlide = 0;
      }
      showSlide(currentSlide);
    }, 3000);
  }
  /* =====================
   POPUP
===================== */
  const popup = document.getElementById("leadPopup");
  const closePopupBtn = document.getElementById("closePopup");
  const openButtons = document.querySelectorAll("[data-open-popup]");
  function openPopup() {
    if (!popup) return;
    popup.classList.add("show");
    successBox.classList.remove("show");
    leadForm.classList.remove("hidden");
    document.body.style.overflow = "hidden";
  }
  function closePopup() {
    if (!popup) return;
    popup.classList.remove("show");
    successBox.classList.remove("show");
    leadForm.classList.remove("hidden");
    document.body.style.overflow = "";
  }
  /* Auto popup after 3 seconds */
  if (popup && !localStorage.getItem("popupShown")) {
    setTimeout(() => {
      openPopup();
      localStorage.setItem("popupShown", "true");
    }, 3000);
  }
  openButtons.forEach((btn) => {
    btn.addEventListener("click", openPopup);
  });
  closePopupBtn?.addEventListener("click", closePopup);
  popup?.addEventListener("click", (e) => {
    if (e.target === popup) {
      closePopup();
    }
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      closePopup();
    }
  });
  /* =====================
   LEAD FORM
===================== */
  const leadForm = document.getElementById("leadForm");
  const successBox = document.getElementById("leadSuccess");
  const successClose = document.getElementById("successClose");
  if (leadForm) {
  leadForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    const submitBtn = leadForm.querySelector('button[type="submit"]');
    submitBtn.disabled = true;
    const oldText = submitBtn.innerText;
    submitBtn.innerText = "Đang gửi...";
    try {
      const payload = {
        full_name: leadForm.full_name.value,
        email: leadForm.email.value,
        phone: leadForm.phone.value,
        car_model: leadForm.car_model.value,
      };
      const response = await fetch("/api/leads", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(payload),
      });
      const result = await response.json();
      if (!response.ok) {
        throw new Error(result.error || "Có lỗi xảy ra");
      }
      leadForm.classList.add("hidden");
      successBox.classList.add("show");
      leadForm.reset();
    } catch (err) {
      alert(err.message || "Không thể gửi thông tin.");
    }
    submitBtn.disabled = false;
    submitBtn.innerText = oldText;
  });
  successClose?.addEventListener("click", () => {
    successBox.classList.remove("show");
    leadForm.classList.remove("hidden");
    closePopup();
  });
}
  /* =====================
   RESPOSIVE MOBILE
===================== */
  document.querySelectorAll(".mobile-dropdown-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      const content = btn.nextElementSibling;
      content.classList.toggle("show");
    });
  });
});
const scrollTopBtn = document.getElementById("scrollTopBtn");
scrollTopBtn?.addEventListener("click", (e) => {
  e.preventDefault();
  window.scrollTo({
    top: 0,
    behavior: "smooth",
  });
});
const reveals = document.querySelectorAll(".reveal");
