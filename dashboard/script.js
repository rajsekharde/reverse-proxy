const statusDot = document.getElementById("statusDot");
const statusText = document.getElementById("statusText");
const requestsEl = document.getElementById("requests");
const totalDurationEl = document.getElementById("totalDuration");
const avgDurationEl = document.getElementById("avgDuration");
const lastUpdateEl = document.getElementById("lastUpdate");
const routeRowsEl = document.getElementById("routeRows");

// Adjust URL if serving this page from a different port/origin than :8081.
const streamUrl = "/analytics/stream";
const source = new EventSource(streamUrl);

source.onopen = () => {
    statusDot.className = "dot live";
    statusText.textContent = "Connected";
};

source.onerror = () => {
    statusDot.className = "dot err";
    statusText.textContent = "Disconnected (retrying...)";
};

source.addEventListener("metric", (event) => {
    try {
        const data = JSON.parse(event.data);
        renderPayload(data);
    } catch (err) {
        console.error("Failed to parse SSE payload:", err);
    }
});

function renderPayload(data) {
    requestsEl.textContent = Number(data.requests ?? 0).toLocaleString();
    totalDurationEl.textContent = Number(data.total_duration_ms ?? 0).toFixed(2);
    avgDurationEl.textContent = Number(data.average_duration_ms ?? 0).toFixed(2);

    if (data.timestamp) {
        const dt = new Date(data.timestamp);
        lastUpdateEl.textContent = Number.isNaN(dt.getTime())
            ? data.timestamp
            : dt.toLocaleTimeString();
    }

    const rawStats = Array.isArray(data.route_stats) ? data.route_stats : [];
    const stats = [...rawStats].sort((a, b) => {
        const prefixA = String(a.prefix ?? "unknown");
        const prefixB = String(b.prefix ?? "unknown");
        if (prefixA < prefixB) return -1;
        if (prefixA > prefixB) return 1;
        return 0;
    });
    if (stats.length === 0) {
        routeRowsEl.innerHTML = '<tr><td colspan="4" class="empty">No route stats yet</td></tr>';
        return;
    }

    routeRowsEl.innerHTML = stats.map((item) => {
        const prefix = escapeHtml(item.prefix ?? "unknown");
        const target = escapeHtml(item.target ?? item.upstream ?? item.backend ?? "—");
        const reqs = Number(item.requests ?? 0).toLocaleString();
        const total = Number(item.total_duration_ms ?? 0).toFixed(2);
        const avg = Number(item.average_duration_ms ?? 0).toFixed(2);
        return `
          <tr class="route-row">
            <td>${prefix}</td>
            <td>${""}</td>
            <td>${reqs}</td>
            <td>${total}</td>
            <td>${avg}</td>
          </tr>
          <tr class="target-row">
            <td>${"Server 1"}</td>
            <td>${"Disconnected"}</td>
            <td>${reqs}</td>
            <td>${total}</td>
            <td>${avg}</td>
          </tr>
        `;
    }).join("");
}

function escapeHtml(str) {
    return String(str)
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#39;");
}