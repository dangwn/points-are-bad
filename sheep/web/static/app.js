const stateEl = document.getElementById("state");
const diagEl = document.getElementById("diag");
const pairCodeEl = document.getElementById("pair-code");
const pairTTLEl = document.getElementById("pair-ttl");
const pairForm = document.getElementById("pair-form");
const resetBtn = document.getElementById("reset");
const refreshBtn = document.getElementById("refresh");

let ttlInterval = null;

function renderStatus(status) {
  stateEl.textContent = status.state || "unknown";
  diagEl.textContent = JSON.stringify(status, null, 2);
  if (status.pair_code) {
    setPairCode(status.pair_code, status.pair_code_ttl_seconds || 0);
  }
}

function setPairCode(code, ttl) {
  pairCodeEl.textContent = code || "—";
  if (ttlInterval) {
    clearInterval(ttlInterval);
    ttlInterval = null;
  }

  let remaining = ttl;
  pairTTLEl.textContent = remaining > 0 ? `expires in ${remaining}s` : "";
  if (remaining > 0) {
    ttlInterval = setInterval(() => {
      remaining -= 1;
      if (remaining <= 0) {
        pairTTLEl.textContent = "expired";
        clearInterval(ttlInterval);
        ttlInterval = null;
        return;
      }
      pairTTLEl.textContent = `expires in ${remaining}s`;
    }, 1000);
  }
}

async function refreshStatus() {
  const res = await fetch("/api/status");
  const data = await res.json();
  renderStatus(data);
}

pairForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  const phone = new FormData(pairForm).get("phone");
  const res = await fetch("/api/pair-code", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ phone }),
  });
  const data = await res.json();
  if (!res.ok) {
    alert(data.error || "Failed to generate code");
    return;
  }
  setPairCode(data.pair_code, data.expires_in_seconds || 0);
  await refreshStatus();
});

resetBtn.addEventListener("click", async () => {
  const res = await fetch("/api/reset", { method: "POST" });
  if (!res.ok) {
    const data = await res.json();
    alert(data.error || "Reset failed");
    return;
  }
  await refreshStatus();
});

refreshBtn.addEventListener("click", refreshStatus);

const es = new EventSource("/events");
es.addEventListener("status", (ev) => {
  try {
    renderStatus(JSON.parse(ev.data));
  } catch (_) {}
});

refreshStatus().catch(() => {
  stateEl.textContent = "unavailable";
});
