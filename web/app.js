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

function escapeHtml(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function fileExt(name) {
  const base = String(name || "").split(/[\\/]/).pop() || "";
  const i = base.lastIndexOf(".");
  if (i < 0) return "";
  return base.slice(i + 1).toLowerCase();
}

function fileKind(ext) {
  switch (ext) {
    case "pdf":
      return "pdf";
    case "png":
    case "jpg":
    case "jpeg":
    case "gif":
    case "webp":
    case "tif":
    case "tiff":
      return "image";
    case "txt":
    case "md":
      return "text";
    case "csv":
      return "csv";
    case "rtf":
      return "rtf";
    case "eml":
      return "eml";
    case "doc":
    case "dot":
    case "docx":
    case "docm":
    case "dotx":
    case "odt":
    case "ott":
    case "fodt":
    case "odm":
    case "pages":
      return "word";
    case "xls":
    case "xlt":
    case "xlsx":
    case "xlsm":
    case "xltx":
    case "ods":
    case "ots":
    case "fods":
    case "numbers":
      return "sheet";
    case "ppt":
    case "pot":
    case "pps":
    case "pptx":
    case "pptm":
    case "potx":
    case "ppsx":
    case "odp":
    case "otp":
    case "fodp":
    case "key":
      return "slides";
    case "odg":
    case "otg":
      return "draw";
    default:
      return "file";
  }
}

function fileIcon(ext) {
  const kind = fileKind(ext);
  const label = (ext || "?").toUpperCase().slice(0, 4);
  const glyphs = {
    pdf: `<path d="M7 3h7l3 3v15H7V3z" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M14 3v4h4" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M9 13h6M9 16h4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>`,
    image: `<rect x="4" y="5" width="16" height="14" rx="2" fill="none" stroke="currentColor" stroke-width="1.7"/><circle cx="9" cy="10" r="1.6" fill="currentColor"/><path d="M5.5 16l4-3.5 3 2.5 3.5-4L18.5 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>`,
    text: `<path d="M6 3h9l3 3v15H6V3z" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M15 3v4h4M9 11h6M9 14h6M9 17h4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>`,
    csv: `<path d="M5 4h14v16H5V4z" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M9 4v16M15 4v16M5 10h14M5 15h14" fill="none" stroke="currentColor" stroke-width="1.5"/>`,
    rtf: `<path d="M6 3h9l3 3v15H6V3z" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M15 3v4h4M9 12h6M9 15h5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>`,
    eml: `<rect x="3.5" y="6" width="17" height="12" rx="2" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M4.5 8l7.5 5.5L19.5 8" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>`,
    word: `<path d="M6 3h9l3 3v15H6V3z" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M15 3v4h4M9 12l1.5 5L12 13l1.5 4L15 12" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>`,
    sheet: `<path d="M5 4h14v16H5V4z" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M5 9h14M10 9v11" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M12.5 13h4M12.5 16h4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>`,
    slides: `<rect x="4" y="5" width="16" height="12" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M9 19h6M12 17v2" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/><path d="M8 9h8M8 12h5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>`,
    draw: `<rect x="4" y="4" width="16" height="16" rx="2" fill="none" stroke="currentColor" stroke-width="1.7"/><circle cx="9" cy="10" r="2" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M6 17l4-3 3 2 4-5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>`,
    file: `<path d="M7 3h7l3 3v15H7V3z" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M14 3v4h4" fill="none" stroke="currentColor" stroke-width="1.7"/>`,
  };
  return `
    <span class="file-glyph" aria-hidden="true">
      <svg viewBox="0 0 24 24" width="20" height="20">${glyphs[kind] || glyphs.file}</svg>
    </span>
    <span class="file-ext">${escapeHtml(label)}</span>
  `;
}

const drawerRoot = document.getElementById("drawerRoot");
const drawerBody = document.getElementById("drawerBody");
const drawerTitle = document.getElementById("drawerTitle");

function openDrawer() {
  drawerRoot.classList.add("is-open");
  drawerRoot.setAttribute("aria-hidden", "false");
  document.body.style.overflow = "hidden";
}

function closeDrawer() {
  drawerRoot.classList.remove("is-open");
  drawerRoot.setAttribute("aria-hidden", "true");
  document.body.style.overflow = "";
}

function openDocumentFile(id) {
  window.open(`/api/documents/${id}/file`, "_blank", "noopener,noreferrer");
}

let lastHealthText = "";
let lastDocsSignature = "";

function docsSignature(docs) {
  if (!docs || docs.length === 0) return "empty";
  return docs
    .map((d) =>
      [
        d.id,
        d.updated_at || "",
        d.needs_analyze ? "1" : "0",
        d.doc_type || "",
        d.title || "",
        d.file_name || "",
        d.relative_path || "",
        d.version_count ?? 0,
      ].join(":")
    )
    .join("|");
}

async function loadHealth() {
  const el = document.getElementById("status");
  try {
    const h = await fetchJSON("/api/health");
    const bits = [h.status, h.version ? `v${h.version}` : null, h.huginn?.model || null]
      .filter(Boolean);
    const text = bits.join(" · ");
    if (text !== lastHealthText) {
      lastHealthText = text;
      el.textContent = text;
    }
  } catch {
    if (lastHealthText !== "offline") {
      lastHealthText = "offline";
      el.textContent = "offline";
    }
  }
}

async function loadDocuments({ force = false } = {}) {
  const list = document.getElementById("list");
  const previousFocus = document.activeElement?.dataset?.docId;
  try {
    const docs = await fetchJSON("/api/documents");
    const signature = docsSignature(docs);
    if (!force && signature === lastDocsSignature) {
      return;
    }
    lastDocsSignature = signature;

    if (!docs || docs.length === 0) {
      list.innerHTML = `<p class="empty">Noch keine Dokumente. Lege Dateien in den Watch-Ordner.</p>`;
      return;
    }
    list.innerHTML = "";
    docs.forEach((doc, index) => {
      const row = document.createElement("article");
      row.className = "doc-row";
      row.dataset.docId = doc.id;
      row.tabIndex = 0;
      row.style.animationDelay = `${Math.min(index, 12) * 30}ms`;
      const title = doc.title || doc.file_name;
      const ext = fileExt(doc.file_name || doc.relative_path);
      const kind = fileKind(ext);
      const badge = doc.needs_analyze
        ? `<span class="badge pending">pending</span>`
        : `<span class="badge">${escapeHtml(doc.doc_type || "ready")}</span>`;

      row.innerHTML = `
        <div class="type-icon kind-${escapeHtml(kind)}" title="${escapeHtml(ext ? `.${ext}` : "Datei")}">
          ${fileIcon(ext)}
        </div>
        <div class="doc-main">
          <h3>${escapeHtml(title)}</h3>
          <p class="meta">${escapeHtml(doc.relative_path)} · v${doc.version_count} · ${fmtDate(doc.updated_at)}</p>
        </div>
        ${badge}
        <button type="button" class="icon-btn info-btn" data-info="${escapeHtml(doc.id)}" aria-label="Daten anzeigen" title="Daten anzeigen">
          <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
            <circle cx="12" cy="12" r="8.25" fill="none" stroke="currentColor" stroke-width="1.8"/>
            <path d="M12 11v5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/>
            <circle cx="12" cy="8.2" r="1" fill="currentColor"/>
          </svg>
        </button>
      `;

      row.addEventListener("click", (ev) => {
        if (ev.target.closest(".info-btn")) return;
        openDocumentFile(doc.id);
      });
      row.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          ev.preventDefault();
          openDocumentFile(doc.id);
        }
      });
      row.querySelector(".info-btn").addEventListener("click", (ev) => {
        ev.stopPropagation();
        showDetail(doc.id);
      });

      list.appendChild(row);
    });

    if (previousFocus) {
      const el = list.querySelector(`[data-doc-id="${previousFocus}"]`);
      el?.focus?.();
    }
  } catch (err) {
    list.innerHTML = `<p class="empty">Fehler: ${escapeHtml(err.message)}</p>`;
  }
}

async function showDetail(id) {
  drawerTitle.textContent = "Lade…";
  drawerBody.innerHTML = `<p class="empty">Lade…</p>`;
  openDrawer();
  try {
    const [doc, versions] = await Promise.all([
      fetchJSON(`/api/documents/${id}`),
      fetchJSON(`/api/documents/${id}/versions`),
    ]);
    const analysis = doc.analysis || {};
    const extracted = doc.extracted || analysis.extracted || {};
    drawerTitle.textContent = doc.title || doc.file_name || "Dokument";
    drawerBody.innerHTML = `
      <p class="meta">${escapeHtml(doc.relative_path)}</p>
      <p><strong>Typ:</strong> ${escapeHtml(doc.doc_type || "—")}</p>
      <p><strong>Tags:</strong> ${(doc.tags || []).map(escapeHtml).join(", ") || "—"}</p>
      <p><strong>Summary:</strong> ${escapeHtml(doc.summary || analysis.summary || "—")}</p>
      <p><strong>Versionen:</strong> ${(versions || []).length}</p>
      <div class="drawer-actions">
        <button type="button" class="btn" id="openFileBtn">Dokument öffnen</button>
        <button type="button" class="btn" id="analyzeBtn">Erneut analysieren</button>
        <button type="button" class="btn btn-danger" id="deleteBtn">Löschen</button>
      </div>
      <h3>Extrahierte Felder</h3>
      <pre>${escapeHtml(JSON.stringify(extracted, null, 2))}</pre>
      <h3>Volltext / OCR</h3>
      <pre>${escapeHtml(analysis.full_text || "—")}</pre>
      <h3>Raw Response</h3>
      <pre>${escapeHtml(analysis.error || analysis.raw_response || "—")}</pre>
      <h3>Dokument JSON</h3>
      <pre>${escapeHtml(JSON.stringify(doc, null, 2))}</pre>
    `;
    document.getElementById("openFileBtn").addEventListener("click", () => openDocumentFile(id));
    document.getElementById("analyzeBtn").addEventListener("click", async () => {
      const btn = document.getElementById("analyzeBtn");
      btn.disabled = true;
      btn.textContent = "Analysiere…";
      try {
        await fetchJSON(`/api/documents/${id}/analyze`, { method: "POST" });
        await showDetail(id);
        await loadDocuments();
      } catch (err) {
        alert(err.message);
        btn.disabled = false;
        btn.textContent = "Erneut analysieren";
      }
    });
    document.getElementById("deleteBtn").addEventListener("click", async () => {
      const name = doc.title || doc.file_name || id;
      const ok = window.confirm(
        `Dokument wirklich löschen?\n\n${name}\n\nDatei, Metadaten und Versionen werden entfernt.`
      );
      if (!ok) return;
      const btn = document.getElementById("deleteBtn");
      btn.disabled = true;
      btn.textContent = "Lösche…";
      try {
        await fetchJSON(`/api/documents/${id}`, { method: "DELETE" });
        closeDrawer();
        await loadDocuments();
      } catch (err) {
        alert(err.message);
        btn.disabled = false;
        btn.textContent = "Löschen";
      }
    });
  } catch (err) {
    drawerBody.innerHTML = `<p class="empty">${escapeHtml(err.message)}</p>`;
  }
}

document.getElementById("reload").addEventListener("click", () => {
  loadHealth();
  loadDocuments({ force: true });
});
document.getElementById("closeDrawer").addEventListener("click", closeDrawer);
document.getElementById("drawerBackdrop").addEventListener("click", closeDrawer);
document.addEventListener("keydown", (ev) => {
  if (ev.key === "Escape" && drawerRoot.classList.contains("is-open")) {
    closeDrawer();
  }
});

loadHealth();
loadDocuments();
setInterval(() => {
  loadHealth();
  loadDocuments();
}, 8000);
