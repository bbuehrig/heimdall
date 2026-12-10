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
let cachedDocs = [];
let currentView = "stream";
let folderMode = "browse"; // browse = one folder; columns = Miller columns
let currentFolderPath = "";
let searchQuery = "";
let searchHits = [];
let searchPending = null;
let lastSearchKey = "";
let searchSeq = 0;
let searchLoading = false;

const viewCopy = {
  stream: "Neueste Dokumente chronologisch. Klick öffnet die Datei, das Info-Icon die Metadaten.",
  folders:
    "Nur der aktuelle Ordner – wie auf dem Laufwerk. Alternative: Spalten zeigen den Pfad nebeneinander.",
  search:
    "Suche über Titel, Pfad, Typ, Tags, Felder und Volltext. Wildcards: Mega*, *suche, ?. Mehrere Wörter = UND.",
};

const matchLabels = {
  title: "Titel",
  file_name: "Dateiname",
  path: "Pfad",
  doc_type: "Typ",
  tags: "Tags",
  summary: "Summary",
  extracted: "Felder",
  full_text: "Volltext",
};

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

function splitPath(rel) {
  return String(rel || "")
    .replaceAll("\\", "/")
    .split("/")
    .map((p) => p.trim())
    .filter(Boolean);
}

function buildFolderTree(docs) {
  const root = { name: "", path: "", folders: new Map(), files: [] };
  for (const doc of docs || []) {
    const parts = splitPath(doc.relative_path || doc.file_name);
    if (parts.length === 0) {
      root.files.push(doc);
      continue;
    }
    let node = root;
    for (let i = 0; i < parts.length - 1; i++) {
      const name = parts[i];
      const path = parts.slice(0, i + 1).join("/");
      if (!node.folders.has(name)) {
        node.folders.set(name, { name, path, folders: new Map(), files: [] });
      }
      node = node.folders.get(name);
    }
    node.files.push(doc);
  }
  return root;
}

function folderGlyph(open) {
  if (open) {
    return `<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true"><path d="M3.5 9.5h17l-1.2 8.2a1.5 1.5 0 0 1-1.5 1.3H6.2a1.5 1.5 0 0 1-1.5-1.3L3.5 9.5z" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M3.5 9.5l1.3-4.2A1.5 1.5 0 0 1 6.2 4.2h3.1c.5 0 1 .3 1.3.7L12 7h7.5" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/></svg>`;
  }
  return `<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true"><path d="M3.5 7.5v11a1.5 1.5 0 0 0 1.5 1.5h14a1.5 1.5 0 0 0 1.5-1.5v-9A1.5 1.5 0 0 0 19 8H12l-1.7-1.8A1.5 1.5 0 0 0 9.2 5.5H5A1.5 1.5 0 0 0 3.5 7v.5z" fill="none" stroke="currentColor" stroke-width="1.7"/></svg>`;
}

function enterGlyph() {
  return `<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M9 6l6 6-6 6" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
}

function createDocRow(doc, { index = 0, showPath = true, compact = false, matches = null } = {}) {
  const row = document.createElement("article");
  row.className = compact ? "doc-row is-compact" : "doc-row";
  row.dataset.docId = doc.id;
  row.tabIndex = 0;
  row.style.animationDelay = `${Math.min(index, 12) * 30}ms`;
  const title = doc.title || doc.file_name;
  const ext = fileExt(doc.file_name || doc.relative_path);
  const kind = fileKind(ext);
  const badge = doc.needs_analyze
    ? `<span class="badge pending">pending</span>`
    : `<span class="badge">${escapeHtml(doc.doc_type || "ready")}</span>`;
  const matchBits = (matches || [])
    .map((m) => matchLabels[m] || m)
    .filter(Boolean);
  const matchLine =
    matchBits.length > 0
      ? `<p class="match-line">Treffer: ${matchBits.map(escapeHtml).join(" · ")}</p>`
      : "";
  const meta = showPath
    ? `${escapeHtml(doc.relative_path)} · v${doc.version_count} · ${fmtDate(doc.updated_at)}`
    : `v${doc.version_count} · ${fmtDate(doc.updated_at)}`;

  row.innerHTML = `
    <div class="type-icon kind-${escapeHtml(kind)}" title="${escapeHtml(ext ? `.${ext}` : "Datei")}">
      ${fileIcon(ext)}
    </div>
    <div class="doc-main">
      <h3>${escapeHtml(title)}</h3>
      <p class="meta">${meta}</p>
      ${matchLine}
    </div>
    ${compact ? "" : badge}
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
  return row;
}

function countTreeDocs(node) {
  let n = node.files.length;
  for (const child of node.folders.values()) n += countTreeDocs(child);
  return n;
}

function getNodeAtPath(root, path) {
  if (!path) return root;
  let node = root;
  for (const part of splitPath(path)) {
    if (!node.folders.has(part)) return null;
    node = node.folders.get(part);
  }
  return node;
}

function parentPath(path) {
  const parts = splitPath(path);
  if (parts.length <= 1) return "";
  return parts.slice(0, -1).join("/");
}

function sortedFolderEntries(node) {
  return [...node.folders.values()].sort((a, b) =>
    a.name.localeCompare(b.name, "de", { sensitivity: "base" })
  );
}

function sortedFiles(node) {
  return [...node.files].sort((a, b) => {
    const an = (a.file_name || a.title || "").toLowerCase();
    const bn = (b.file_name || b.title || "").toLowerCase();
    return an.localeCompare(bn, "de");
  });
}

function navigateToFolder(path) {
  currentFolderPath = path || "";
  renderActiveView({ force: true });
}

function syncFolderChrome(visible) {
  const chrome = document.getElementById("folderChrome");
  chrome.hidden = !visible;
  if (!visible) return;

  document.querySelectorAll("[data-folder-mode]").forEach((btn) => {
    const active = btn.dataset.folderMode === folderMode;
    btn.classList.toggle("is-active", active);
    btn.setAttribute("aria-pressed", active ? "true" : "false");
  });

  const crumbs = document.getElementById("breadcrumbs");
  crumbs.innerHTML = "";
  const parts = splitPath(currentFolderPath);
  const rootBtn = document.createElement("button");
  rootBtn.type = "button";
  rootBtn.className = `crumb ${parts.length === 0 ? "is-current" : ""}`;
  rootBtn.textContent = "Laufwerk";
  rootBtn.addEventListener("click", () => navigateToFolder(""));
  crumbs.appendChild(rootBtn);

  parts.forEach((part, i) => {
    const sep = document.createElement("span");
    sep.className = "crumb-sep";
    sep.textContent = "/";
    crumbs.appendChild(sep);
    const path = parts.slice(0, i + 1).join("/");
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = `crumb ${i === parts.length - 1 ? "is-current" : ""}`;
    btn.textContent = part;
    btn.addEventListener("click", () => navigateToFolder(path));
    crumbs.appendChild(btn);
  });
}

function createFolderEntry(child, { index = 0, selected = false, compact = false } = {}) {
  const count = countTreeDocs(child);
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = `folder-row ${selected ? "is-selected" : ""} ${compact ? "is-compact" : ""}`;
  btn.style.animationDelay = `${Math.min(index, 12) * 30}ms`;
  btn.innerHTML = `
    <span class="type-icon kind-folder">${folderGlyph(selected)}</span>
    <span class="folder-main">
      <span class="folder-name">${escapeHtml(child.name)}</span>
      <span class="meta">${count} ${count === 1 ? "Datei" : "Dateien"}</span>
    </span>
    <span class="folder-enter" aria-hidden="true">${enterGlyph()}</span>
  `;
  btn.addEventListener("click", () => navigateToFolder(child.path));
  return btn;
}

function setView(view) {
  if (view !== "stream" && view !== "folders" && view !== "search") return;
  currentView = view;
  document.querySelectorAll(".view-nav .nav-btn").forEach((btn) => {
    const active = btn.dataset.view === view;
    btn.classList.toggle("is-active", active);
    btn.setAttribute("aria-pressed", active ? "true" : "false");
  });
  const titles = { stream: "Aktivität", folders: "Ordner", search: "Suche" };
  document.getElementById("viewTitle").textContent = titles[view] || "Aktivität";
  document.getElementById("viewCopy").textContent = viewCopy[view];
  syncSearchChrome(view === "search");
  if (view === "search") {
    document.getElementById("searchInput")?.focus();
    runSearch(searchQuery, { force: true });
    return;
  }
  renderActiveView({ force: true });
}

function syncSearchChrome(visible) {
  const chrome = document.getElementById("searchChrome");
  chrome.hidden = !visible;
  if (!visible) setSearchLoading(false);
}

function setSearchHint(html) {
  const hint = document.getElementById("searchHint");
  if (hint) hint.innerHTML = html;
}

function setSearchLoading(on, query = "") {
  searchLoading = on;
  const chrome = document.getElementById("searchChrome");
  const field = document.querySelector(".search-field");
  chrome?.classList.toggle("is-loading", on);
  field?.classList.toggle("is-loading", on);
  chrome?.setAttribute("aria-busy", on ? "true" : "false");
  if (on) {
    setSearchHint(`Suche läuft${query ? ` nach „${escapeHtml(query)}“` : ""}…`);
  }
}

function renderSearchLoading(list, q) {
  list.classList.remove("is-folders", "is-columns");
  list.innerHTML = `
    <div class="search-status" role="status" aria-live="polite">
      <span class="spinner" aria-hidden="true"></span>
      <div>
        <p class="search-status-title">Dokumente werden durchsucht…</p>
        <p class="meta">Suchbegriff: „${escapeHtml(q)}“</p>
      </div>
    </div>
  `;
}

function renderSearch(list, hits) {
  const q = searchQuery.trim();
  if (!q) {
    setSearchHint(
      'Mehrere Wörter = UND. Wildcards: <code>Mega*</code> <code>*suche</code> <code>?</code> · Filter: <code>type:</code> <code>tag:</code> <code>path:</code>'
    );
    list.innerHTML = `<p class="empty">Suchbegriff eingeben — z. B. <code>Acme</code> oder <code>type:invoice steuer</code>.</p>`;
    return;
  }
  if (!hits || hits.length === 0) {
    setSearchHint(
      'Keine Treffer · UND-Suche · Filter: <code>type:</code> <code>tag:</code> <code>path:</code>'
    );
    list.innerHTML = `<p class="empty">Keine Treffer für „${escapeHtml(q)}“.</p>`;
    return;
  }
  setSearchHint(
    `${hits.length} ${hits.length === 1 ? "Treffer" : "Treffer"} · UND-Suche · Filter: <code>type:</code> <code>tag:</code> <code>path:</code>`
  );
  hits.forEach((hit, index) => {
    list.appendChild(
      createDocRow(hit, {
        index,
        showPath: true,
        matches: hit.matches || [],
      })
    );
  });
}

async function runSearch(q, { force = false } = {}) {
  searchQuery = q;
  const list = document.getElementById("list");
  const key = q.trim();
  if (!force && key === lastSearchKey && currentView === "search" && !searchLoading) {
    return;
  }
  if (!key) {
    searchSeq += 1;
    lastSearchKey = "";
    searchHits = [];
    setSearchLoading(false);
    if (currentView === "search") {
      list.classList.remove("is-folders", "is-columns");
      renderSearch(list, []);
    }
    return;
  }

  const seq = ++searchSeq;
  setSearchLoading(true, key);
  if (currentView === "search") {
    renderSearchLoading(list, key);
  }

  try {
    const res = await fetchJSON(`/api/search?q=${encodeURIComponent(key)}`);
    if (seq !== searchSeq) return;
    lastSearchKey = key;
    searchHits = res.hits || [];
    setSearchLoading(false);
    if (currentView === "search") {
      list.innerHTML = "";
      list.classList.remove("is-folders", "is-columns");
      renderSearch(list, searchHits);
    }
  } catch (err) {
    if (seq !== searchSeq) return;
    setSearchLoading(false);
    if (currentView === "search") {
      setSearchHint("Suche fehlgeschlagen");
      list.innerHTML = `<p class="empty">Fehler: ${escapeHtml(err.message)}</p>`;
    }
  }
}

function scheduleSearch(q) {
  if (searchPending) clearTimeout(searchPending);
  const key = String(q || "").trim();
  if (key && currentView === "search") {
    setSearchLoading(true, key);
    setSearchHint(`Suche wird vorbereitet…`);
  }
  searchPending = setTimeout(() => {
    searchPending = null;
    runSearch(q);
  }, 220);
}

function setFolderMode(mode) {
  if (mode !== "browse" && mode !== "columns") return;
  folderMode = mode;
  renderActiveView({ force: true });
}

function renderStream(list, docs) {
  docs.forEach((doc, index) => {
    list.appendChild(createDocRow(doc, { index, showPath: true }));
  });
}

function ensureCurrentFolder(tree) {
  if (!getNodeAtPath(tree, currentFolderPath)) {
    currentFolderPath = "";
  }
}

function renderBrowseFolder(list, tree) {
  ensureCurrentFolder(tree);
  const node = getNodeAtPath(tree, currentFolderPath) || tree;
  let index = 0;

  if (currentFolderPath) {
    const up = document.createElement("button");
    up.type = "button";
    up.className = "folder-row is-up";
    up.style.animationDelay = `${Math.min(index++, 12) * 30}ms`;
    up.innerHTML = `
      <span class="type-icon kind-folder">${folderGlyph(false)}</span>
      <span class="folder-main">
        <span class="folder-name">..</span>
        <span class="meta">Übergeordneter Ordner</span>
      </span>
    `;
    up.addEventListener("click", () => navigateToFolder(parentPath(currentFolderPath)));
    list.appendChild(up);
  }

  const folders = sortedFolderEntries(node);
  const files = sortedFiles(node);
  if (folders.length === 0 && files.length === 0) {
    list.insertAdjacentHTML(
      "beforeend",
      `<p class="empty">Dieser Ordner ist leer.</p>`
    );
    return;
  }
  for (const child of folders) {
    list.appendChild(createFolderEntry(child, { index: index++ }));
  }
  for (const doc of files) {
    list.appendChild(createDocRow(doc, { index: index++, showPath: false }));
  }
}

function renderColumnPane(node, selectedChildPath, depth) {
  const pane = document.createElement("div");
  pane.className = "miller-pane";
  pane.style.animationDelay = `${Math.min(depth, 8) * 40}ms`;

  const folders = sortedFolderEntries(node);
  const files = sortedFiles(node);
  if (folders.length === 0 && files.length === 0) {
    pane.innerHTML = `<p class="empty">Leer</p>`;
    return pane;
  }

  let index = 0;
  for (const child of folders) {
    const selected = child.path === selectedChildPath;
    pane.appendChild(
      createFolderEntry(child, { index: index++, selected, compact: true })
    );
  }
  for (const doc of files) {
    pane.appendChild(
      createDocRow(doc, { index: index++, showPath: false, compact: true })
    );
  }
  return pane;
}

function renderColumnsFolder(list, tree) {
  ensureCurrentFolder(tree);
  const wrap = document.createElement("div");
  wrap.className = "miller";

  const parts = splitPath(currentFolderPath);
  let node = tree;
  wrap.appendChild(
    renderColumnPane(node, parts[0] ? parts.slice(0, 1).join("/") : "", 0)
  );

  for (let i = 0; i < parts.length; i++) {
    const child = node.folders.get(parts[i]);
    if (!child) break;
    node = child;
    const nextSelected =
      i + 1 < parts.length ? parts.slice(0, i + 2).join("/") : "";
    wrap.appendChild(renderColumnPane(node, nextSelected, i + 1));
  }

  list.appendChild(wrap);
  requestAnimationFrame(() => {
    wrap.scrollLeft = wrap.scrollWidth;
  });
}

function renderFolders(list, docs) {
  const tree = buildFolderTree(docs);
  if (folderMode === "columns") renderColumnsFolder(list, tree);
  else renderBrowseFolder(list, tree);
}

function renderActiveView({ force = false } = {}) {
  const list = document.getElementById("list");
  const previousFocus = document.activeElement?.dataset?.docId;
  const docs = cachedDocs;
  const foldersOn = currentView === "folders";
  const searchOn = currentView === "search";

  syncFolderChrome(foldersOn && docs && docs.length > 0);
  syncSearchChrome(searchOn);

  if (searchOn) {
    list.classList.remove("is-folders", "is-columns");
    list.innerHTML = "";
    renderSearch(list, searchHits);
    return;
  }

  if (!docs || docs.length === 0) {
    list.innerHTML = `<p class="empty">Noch keine Dokumente. Lege Dateien in den Watch-Ordner.</p>`;
    list.classList.remove("is-folders", "is-columns");
    return;
  }

  list.innerHTML = "";
  list.classList.toggle("is-folders", foldersOn);
  list.classList.toggle("is-columns", foldersOn && folderMode === "columns");
  if (foldersOn) renderFolders(list, docs);
  else renderStream(list, docs);

  if (previousFocus) {
    const el = list.querySelector(`[data-doc-id="${previousFocus}"]`);
    el?.focus?.();
  }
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
  try {
    const docs = await fetchJSON("/api/documents");
    const signature = docsSignature(docs);
    if (!force && signature === lastDocsSignature) {
      return;
    }
    lastDocsSignature = signature;
    cachedDocs = docs || [];
    if (currentView === "search") {
      await runSearch(searchQuery, { force: true });
      return;
    }
    renderActiveView({ force });
  } catch (err) {
    if (currentView !== "search") {
      list.innerHTML = `<p class="empty">Fehler: ${escapeHtml(err.message)}</p>`;
    }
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
  if (currentView === "search") runSearch(searchQuery, { force: true });
  else loadDocuments({ force: true });
});
document.querySelectorAll(".view-nav .nav-btn").forEach((btn) => {
  btn.addEventListener("click", () => setView(btn.dataset.view));
});
document.querySelectorAll("[data-folder-mode]").forEach((btn) => {
  btn.addEventListener("click", () => setFolderMode(btn.dataset.folderMode));
});
document.getElementById("searchInput").addEventListener("input", (ev) => {
  if (currentView !== "search") setView("search");
  scheduleSearch(ev.target.value);
});
document.getElementById("searchInput").addEventListener("keydown", (ev) => {
  if (ev.key === "Escape") {
    ev.target.value = "";
    runSearch("", { force: true });
  }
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
