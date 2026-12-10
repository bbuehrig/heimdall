async function fetchJSON(url, opts) {
  const res = await fetch(url, opts);
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || res.statusText);
  }
  return res.json();
}

function fmtDate(v) {
  if (!v) return "—";
  try {
    return new Date(v).toLocaleString("de-DE");
  } catch {
    return v;
  }
}

async function loadHealth() {
  const el = document.getElementById("status");
  try {
    const h = await fetchJSON("/api/health");
    el.textContent = `${h.status} · ${h.huginn?.provider || "—"} / ${h.huginn?.model || "—"}`;
  } catch (err) {
    el.textContent = "offline";
  }
}

async function loadDocuments() {
  const list = document.getElementById("list");
  list.innerHTML = `<p class="empty">Lade…</p>`;
  try {
    const docs = await fetchJSON("/api/documents");
    if (!docs || docs.length === 0) {
      list.innerHTML = `<p class="empty">Noch keine Dokumente. Lege Dateien in den Watch-Ordner.</p>`;
      return;
    }
    list.innerHTML = "";
    for (const doc of docs) {
      const card = document.createElement("article");
      card.className = "card";
      const title = doc.title || doc.file_name;
      const badge = doc.needs_analyze
        ? `<span class="badge pending">pending</span>`
        : `<span class="badge">${doc.doc_type || "ready"}</span>`;
      card.innerHTML = `
        <div>
          <h2>${escapeHtml(title)}</h2>
          <p class="meta">${escapeHtml(doc.relative_path)} · v${doc.version_count} · ${fmtDate(doc.updated_at)}</p>
        </div>
        ${badge}
      `;
      card.addEventListener("click", () => showDetail(doc.id));
      list.appendChild(card);
    }
  } catch (err) {
    list.innerHTML = `<p class="empty">Fehler: ${escapeHtml(err.message)}</p>`;
  }
}

async function showDetail(id) {
  const detail = document.getElementById("detail");
  const body = document.getElementById("detailBody");
  detail.hidden = false;
  body.innerHTML = `<p class="empty">Lade…</p>`;
  try {
    const [doc, versions] = await Promise.all([
      fetchJSON(`/api/documents/${id}`),
      fetchJSON(`/api/documents/${id}/versions`),
    ]);
    const analysis = doc.analysis || {};
    body.innerHTML = `
      <h3>${escapeHtml(doc.title || doc.file_name)}</h3>
      <p class="meta">${escapeHtml(doc.relative_path)}</p>
      <p><strong>Typ:</strong> ${escapeHtml(doc.doc_type || "—")}</p>
      <p><strong>Tags:</strong> ${(doc.tags || []).map(escapeHtml).join(", ") || "—"}</p>
      <p><strong>Summary:</strong> ${escapeHtml(doc.summary || analysis.summary || "—")}</p>
      <p><strong>Versionen:</strong> ${(versions || []).length}</p>
      <button type="button" id="analyzeBtn">Erneut analysieren</button>
      <h3>Volltext / OCR</h3>
      <pre>${escapeHtml(analysis.full_text || "—")}</pre>
      <h3>Raw</h3>
      <pre>${escapeHtml(analysis.error || analysis.raw_response || JSON.stringify(analysis.extracted || {}, null, 2))}</pre>
    `;
    document.getElementById("analyzeBtn").addEventListener("click", async () => {
      body.insertAdjacentHTML("afterbegin", `<p class="empty">Analysiere…</p>`);
      try {
        await fetchJSON(`/api/documents/${id}/analyze`, { method: "POST" });
        await showDetail(id);
        await loadDocuments();
      } catch (err) {
        alert(err.message);
      }
    });
  } catch (err) {
    body.innerHTML = `<p class="empty">${escapeHtml(err.message)}</p>`;
  }
}

function escapeHtml(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

document.getElementById("reload").addEventListener("click", () => {
  loadHealth();
  loadDocuments();
});
document.getElementById("closeDetail").addEventListener("click", () => {
  document.getElementById("detail").hidden = true;
});

loadHealth();
loadDocuments();
setInterval(() => {
  loadHealth();
  loadDocuments();
}, 8000);
