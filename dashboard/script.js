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
        routeRowsEl.innerHTML = '<tr><td colspan="9" class="empty">No route stats yet</td></tr>';
        return;
    }

    routeRowsEl.innerHTML = stats.map((item) => {
        const prefix = escapeHtml(item.prefix ?? "unknown");
        const reqs = Number(item.requests ?? 0).toLocaleString();
        const total = Number(item.total_duration_ms ?? 0).toFixed(2);
        const avg = Number(item.average_duration_ms ?? 0).toFixed(2);
        const st5 = Number(item.status_5xx ?? 0).toFixed(2);
        const st4 = Number(item.status_4xx ?? 0).toFixed(2);
        const st3 = Number(item.status_3xx ?? 0).toFixed(2);
        const st2 = Number(item.status_2xx ?? 0).toFixed(2);

        const rawTargets = Array.isArray(item.target_stats) ? item.target_stats : [];
        const sortedTargets = [...rawTargets].sort((a, b) => {
            const hostA = String(a.host ?? "");
            const hostB = String(b.host ?? "");
            if (hostA < hostB) return -1;
            if (hostA > hostB) return 1;
            return 0;
        });

        const targetRowsHtml = sortedTargets.map((t) => {
            const host = escapeHtml(t.host ?? "unknown");
            const status = escapeHtml(t.status ?? "UNKNOWN");
            const tReqs = Number(t.requests ?? 0).toLocaleString();
            const tTotal = Number(t.total_duration_ms ?? 0).toFixed(2);
            const tAvg = Number(t.average_duration_ms ?? 0).toFixed(2);
            const tst5 = Number(t.status_5xx ?? 0).toFixed(2);
            const tst4 = Number(t.status_4xx ?? 0).toFixed(2);
            const tst3 = Number(t.status_3xx ?? 0).toFixed(2);
            const tst2 = Number(t.status_2xx ?? 0).toFixed(2);

            let statusClass = "statusDisconnected";
            if(status === "CONNECTED") statusClass = "statusConnected";

            return `
              <tr class="target-row">
                <td><code>${host}</code></td>
                <td class="${statusClass}">${status}</td>
                <td>${tReqs}</td>
                <td>${tTotal}</td>
                <td>${tAvg}</td>
                <td>${tst2}</td>
                <td>${tst3}</td>
                <td>${tst4}</td>
                <td>${tst5}</td>
              </tr>
            `;
        }).join("");

        return `
          <tr class="route-row">
            <td><code>${prefix}</code></td>
            <td></td>
            <td>${reqs}</td>
            <td>${total}</td>
            <td>${avg}</td>
            <td>${st2}</td>
            <td>${st3}</td>
            <td>${st4}</td>
            <td>${st5}</td>
          </tr>
          ${targetRowsHtml}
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