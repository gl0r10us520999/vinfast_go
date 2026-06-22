let modelChart;
let leadChart;
function renderLeadChart(data) {
  const chartCanvas = document.getElementById("leadChart");
  if (!chartCanvas) return;
  if (!Array.isArray(data) || data.length === 0) {
    if (leadChart) {
      leadChart.destroy();
      leadChart = null;
    }
    return;
  }
  const labels = data.map((item) => item.date);
  const counts = data.map((item) => item.count);
  if (leadChart) {
    leadChart.destroy();
  }
  leadChart = new Chart(chartCanvas, {
    type: "line",
    data: {
      labels,
      datasets: [
        {
          label: "Lead",
          data: counts,
          borderWidth: 3,
          tension: 0.3,
          fill: false,
        },
      ],
    },
    options: {
      responsive: true,
    },
  });
}
function renderModelChart(data) {
  const modelChartCanvas = document.getElementById("modelChart");
  if (!Array.isArray(data) || data.length === 0) {
    if (modelChart) {
      modelChart.destroy();
      modelChart = null;
    }
    return;
  }
  const labels = data.map((item) => item.model);
  const values = data.map((item) => item.count);
  if (modelChart) {
    modelChart.destroy();
  }
  modelChart = new Chart(modelChartCanvas, {
    type: "doughnut",
    data: {
      labels,
      datasets: [
        {
          data: values,
        },
      ],
    },
    options: {
      responsive: true,
      plugins: {
        legend: {
          position: "bottom",
        },
      },
    },
  });
}
