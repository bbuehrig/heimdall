async function fetchJSON(url, opts) {
  const res = await fetch(url, opts);
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || res.statusText);
  }
  return res.json();
}

function fmtDate(v) {
  if (!v) return t("emDash");
  try {
    const loc = (window.HeimdallI18n && HeimdallI18n.locale) || "en";
    const tag = loc === "zh" ? "zh-Hans" : loc;
    return new Date(v).toLocaleString(tag);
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

/** Fixed English doc_type enum used in storage and `type:` search. */
const DOC_TYPE_KEYS = [
  "invoice",
  "receipt",
  "contract",
  "letter",
  "email",
  "id",
  "bank",
  "recruiting",
  "tax",
  "other",
];

function formatDocType(type) {
  const key = String(type || "").trim().toLowerCase();
  if (!key) return t("unknown");
  const i18nKey = `doc_type_${key}`;
  const en = (window.HeimdallI18n && HeimdallI18n.locales && HeimdallI18n.locales.en) || {};
  if (en[i18nKey]) return t(i18nKey);
  return key;
}

function activeTypeFilter(query = searchQuery) {
  const m = String(query || "").match(/(?:^|\s)type:([^\s]+)/i);
  return m ? m[1].toLowerCase() : "";
}

function toggleTypeFilter(typeKey) {
  const input = document.getElementById("searchInput");
  if (!input) return;
  const token = `type:${typeKey}`;
  let q = (input.value || "").trim();
  const current = activeTypeFilter(q);
  q = q.replace(/(^|\s)type:\S+/gi, " ").replace(/\s+/g, " ").trim();
  if (current !== typeKey) {
    q = q ? `${q} ${token}` : token;
  }
  input.value = q;
  searchQuery = q;
  saveUIState();
  renderTypeFilters();
  runSearch(q);
}

function renderTypeFilters() {
  const el = document.getElementById("typeFilters");
  if (!el) return;
  el.setAttribute("aria-label", t("typeFilters"));
  const active = activeTypeFilter();
  el.innerHTML = DOC_TYPE_KEYS.map((key) => {
    const label = formatDocType(key);
    const token = `type:${key}`;
    const pressed = active === key;
    return `<button type="button" class="type-chip${pressed ? " is-active" : ""}" data-type="${escapeHtml(key)}" aria-pressed="${pressed ? "true" : "false"}" title="${escapeHtml(t("typeFilterTitle", { token }))}">${escapeHtml(label)}</button>`;
  }).join("");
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

function openDrawer({ help = false } = {}) {
  drawerRoot.classList.toggle("is-help", !!help);
  const langSwitch = document.getElementById("helpLangSwitch");
  if (langSwitch) langSwitch.hidden = !help;
  drawerRoot.classList.add("is-open");
  drawerRoot.setAttribute("aria-hidden", "false");
  document.body.style.overflow = "hidden";
}

function closeDrawer() {
  drawerRoot.classList.remove("is-open", "is-help");
  const langSwitch = document.getElementById("helpLangSwitch");
  if (langSwitch) langSwitch.hidden = true;
  drawerRoot.setAttribute("aria-hidden", "true");
  document.body.style.overflow = "";
}

function docsLangFromUI() {
  const loc = (window.HeimdallI18n && HeimdallI18n.locale) || document.documentElement.lang || "en";
  const base = String(loc).toLowerCase().split(/[-_]/)[0];
  return base === "de" ? "de" : "en";
}

function docsAssetUrl(src) {
  const s = String(src || "").trim();
  if (!s) return s;
  if (/^(https?:|data:|\/)/i.test(s)) return s;
  // Handbook markdown lives under docs/{en,de}/ and references ../images/...
  return "/docs/" + s.replace(/^\.\.\//, "").replace(/^\.\//, "");
}

function inlineMarkdown(text) {
  let s = escapeHtml(text);
  s = s.replace(/`([^`]+)`/g, "<code>$1</code>");
  s = s.replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>");
  s = s.replace(
    /!\[([^\]]*)\]\(([^)]+)\)/g,
    (_, alt, src) =>
      `<img class="help-shot" src="${escapeHtml(docsAssetUrl(src))}" alt="${escapeHtml(alt)}" loading="lazy" />`
  );
  s = s.replace(/\[([^\]]+)\]\(([^)]+)\)/g, (_, label, href) => {
    const url = docsAssetUrl(href);
    const external = /^(https?:)/i.test(url);
    return `<a href="${escapeHtml(url)}"${external ? ' target="_blank" rel="noopener noreferrer"' : ""}>${label}</a>`;
  });
  return s;
}

function renderMarkdown(src) {
  const lines = String(src || "").replace(/\r\n/g, "\n").split("\n");
  const html = [];
  let i = 0;
  let inCode = false;
  let codeLang = "";
  let code = [];
  let table = null;

  const flushTable = () => {
    if (!table) return;
    html.push("<table>");
    table.forEach((row, idx) => {
      const tag = idx === 0 ? "th" : "td";
      if (idx === 1 && row.every((c) => /^:?-+:?$/.test(c.trim()))) return;
      html.push("<tr>");
      row.forEach((cell) => html.push(`<${tag}>${inlineMarkdown(cell.trim())}</${tag}>`));
      html.push("</tr>");
    });
    html.push("</table>");
    table = null;
  };

  while (i < lines.length) {
    const line = lines[i];
    if (line.startsWith("```")) {
      flushTable();
      if (!inCode) {
        inCode = true;
        codeLang = line.slice(3).trim();
        code = [];
      } else {
        html.push(`<pre class="md-code"${codeLang ? ` data-lang="${escapeHtml(codeLang)}"` : ""}><code>${escapeHtml(code.join("\n"))}</code></pre>`);
        inCode = false;
        codeLang = "";
      }
      i += 1;
      continue;
    }
    if (inCode) {
      code.push(line);
      i += 1;
      continue;
    }
    if (/^\|/.test(line.trim())) {
      const cells = line.replace(/^\|/, "").replace(/\|$/, "").split("|");
      if (!table) table = [];
      table.push(cells);
      i += 1;
      continue;
    }
    flushTable();
    if (!line.trim()) {
      i += 1;
      continue;
    }
    const onlyImg = line.trim().match(/^!\[([^\]]*)\]\(([^)]+)\)$/);
    if (onlyImg) {
      const alt = onlyImg[1];
      const src = docsAssetUrl(onlyImg[2]);
      html.push(
        `<figure class="help-figure"><img class="help-shot" src="${escapeHtml(src)}" alt="${escapeHtml(alt)}" loading="lazy" />` +
          (alt ? `<figcaption class="help-caption">${escapeHtml(alt)}</figcaption>` : "") +
          `</figure>`
      );
      i += 1;
      continue;
    }
    if (line.startsWith("### ")) {
      html.push(`<h3>${inlineMarkdown(line.slice(4))}</h3>`);
    } else if (line.startsWith("## ")) {
      html.push(`<h2>${inlineMarkdown(line.slice(3))}</h2>`);
    } else if (line.startsWith("# ")) {
      html.push(`<h1>${inlineMarkdown(line.slice(2))}</h1>`);
    } else if (/^---+$/.test(line.trim())) {
      html.push("<hr />");
    } else if (/^[-*] /.test(line)) {
      html.push("<ul>");
      while (i < lines.length && /^[-*] /.test(lines[i])) {
        html.push(`<li>${inlineMarkdown(lines[i].replace(/^[-*] /, ""))}</li>`);
        i += 1;
      }
      html.push("</ul>");
      continue;
    } else if (/^\d+\. /.test(line)) {
      html.push("<ol>");
      while (i < lines.length && /^\d+\. /.test(lines[i])) {
        html.push(`<li>${inlineMarkdown(lines[i].replace(/^\d+\. /, ""))}</li>`);
        i += 1;
      }
      html.push("</ol>");
      continue;
    } else {
      html.push(`<p>${inlineMarkdown(line)}</p>`);
    }
    i += 1;
  }
  flushTable();
  if (inCode) {
    html.push(`<pre class="md-code"><code>${escapeHtml(code.join("\n"))}</code></pre>`);
  }
  return html.join("\n");
}

async function openHelp(lang) {
  const chosen = lang || docsLangFromUI();
  drawerTitle.textContent = t("helpTitle");
  drawerBody.innerHTML = `<p class="empty">${escapeHtml(t("loading"))}</p>`;
  openDrawer({ help: true });
  document.querySelectorAll("[data-help-lang]").forEach((btn) => {
    const on = btn.dataset.helpLang === chosen;
    btn.classList.toggle("is-active", on);
    btn.setAttribute("aria-pressed", on ? "true" : "false");
  });
  try {
    const guide = await fetchJSON(`/api/docs/${encodeURIComponent(chosen)}`);
    drawerTitle.textContent = guide.title || t("helpTitle");
    drawerBody.innerHTML = `<article class="help-doc">${renderMarkdown(guide.markdown || "")}</article>`;
  } catch (err) {
    drawerBody.innerHTML = `<p class="empty">${escapeHtml(err.message || t("emptyError", { msg: "docs" }))}</p>`;
  }
}

function renderArchiveRuleRow(rule = {}, index = 0) {
  const types = Array.isArray(rule.doc_types) ? rule.doc_types.join(", ") : "";
  const age = rule.older_than || "";
  return `
    <div class="settings-rule" data-rule-index="${index}">
      <label>
        <span>${escapeHtml(t("settingsRuleTypes"))}</span>
        <input type="text" class="settings-rule-types" value="${escapeHtml(types)}" placeholder="${escapeHtml(t("settingsDocTypesHint"))}" />
      </label>
      <label>
        <span>${escapeHtml(t("settingsRuleAge"))}</span>
        <input type="text" class="settings-rule-age" value="${escapeHtml(age)}" placeholder="365d" />
      </label>
      <button type="button" class="btn settings-rule-remove" data-i18n-fallback="${escapeHtml(t("settingsRemoveRule"))}">${escapeHtml(t("settingsRemoveRule"))}</button>
    </div>`;
}

async function openSettings() {
  drawerTitle.textContent = t("settingsTitle");
  drawerBody.innerHTML = `<p class="empty">${escapeHtml(t("loading"))}</p>`;
  openDrawer({ help: false });
  try {
    const s = await fetchJSON("/api/settings/archive");
    const rules = Array.isArray(s.archive_rules) ? s.archive_rules : [];
    drawerBody.innerHTML = `
      <section class="settings-panel">
        <h3>${escapeHtml(t("settingsArchiveHeading"))}</h3>
        <p class="meta">${escapeHtml(t("settingsArchiveIntro"))}</p>
        <label class="settings-check">
          <input type="checkbox" id="settingsAutoArchive" ${s.auto_archive ? "checked" : ""} />
          <span>${escapeHtml(t("settingsAutoArchive"))}</span>
        </label>
        <label class="settings-field">
          <span>${escapeHtml(t("settingsAutoEvery"))}</span>
          <input type="text" id="settingsAutoEvery" value="${escapeHtml(s.auto_archive_every || "24h")}" />
        </label>
        <label class="settings-field">
          <span>${escapeHtml(t("settingsArchiveDir"))}</span>
          <input type="text" id="settingsArchiveDir" value="${escapeHtml(s.archive_dir || "Archiv")}" />
        </label>
        <h4>${escapeHtml(t("settingsRules"))}</h4>
        <div id="settingsRulesList">${rules.map((r, i) => renderArchiveRuleRow(r, i)).join("") || renderArchiveRuleRow({}, 0)}</div>
        <div class="drawer-actions settings-actions">
          <button type="button" class="btn" id="settingsAddRuleBtn">${escapeHtml(t("settingsAddRule"))}</button>
          <button type="button" class="btn" id="settingsSaveBtn">${escapeHtml(t("settingsSave"))}</button>
          <span class="archive-rules-status" id="settingsSaveStatus"></span>
        </div>
      </section>`;
    bindSettingsForm();
  } catch (err) {
    drawerBody.innerHTML = `<p class="empty">${escapeHtml(err.message)}</p>`;
  }
}

function collectArchiveSettingsFromForm() {
  const rules = [];
  document.querySelectorAll("#settingsRulesList .settings-rule").forEach((row) => {
    const typesRaw = row.querySelector(".settings-rule-types")?.value || "";
    const age = (row.querySelector(".settings-rule-age")?.value || "").trim();
    if (!age && !typesRaw.trim()) return;
    const doc_types = typesRaw
      .split(",")
      .map((x) => x.trim())
      .filter(Boolean);
    rules.push({ doc_types, older_than: age || "365d" });
  });
  return {
    auto_archive: !!document.getElementById("settingsAutoArchive")?.checked,
    auto_archive_every: document.getElementById("settingsAutoEvery")?.value?.trim() || "24h",
    archive_dir: document.getElementById("settingsArchiveDir")?.value?.trim() || "Archiv",
    archive_rules: rules,
  };
}

function bindSettingsForm() {
  document.getElementById("settingsAddRuleBtn")?.addEventListener("click", () => {
    const list = document.getElementById("settingsRulesList");
    if (!list) return;
    const wrap = document.createElement("div");
    wrap.innerHTML = renderArchiveRuleRow({}, list.children.length);
    list.appendChild(wrap.firstElementChild);
    bindSettingsRemoveButtons();
  });
  bindSettingsRemoveButtons();
  document.getElementById("settingsSaveBtn")?.addEventListener("click", async () => {
    const btn = document.getElementById("settingsSaveBtn");
    const status = document.getElementById("settingsSaveStatus");
    const payload = collectArchiveSettingsFromForm();
    if (btn) {
      btn.disabled = true;
      btn.textContent = t("settingsSaving");
    }
    try {
      await fetchJSON("/api/settings/archive", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      if (status) status.textContent = t("settingsSaved");
    } catch (err) {
      if (status) status.textContent = err.message || String(err);
    } finally {
      if (btn) {
        btn.disabled = false;
        btn.textContent = t("settingsSave");
      }
    }
  });
}

function bindSettingsRemoveButtons() {
  document.querySelectorAll(".settings-rule-remove").forEach((btn) => {
    btn.onclick = () => {
      const list = document.getElementById("settingsRulesList");
      const row = btn.closest(".settings-rule");
      if (!list || !row) return;
      row.remove();
      if (!list.children.length) {
        list.innerHTML = renderArchiveRuleRow({}, 0);
        bindSettingsRemoveButtons();
      }
    };
  });
}

function openDocumentFile(id) {
  window.open(`/api/documents/${id}/file`, "_blank", "noopener,noreferrer");
}

function fileManagerLabel(os) {
  switch (os) {
    case "darwin":
      return t("revealFinder");
    case "windows":
      return t("revealExplorer");
    default:
      return t("revealFileManager");
  }
}

function desktopHintText() {
  return t("desktopHint");
}

async function revealDocument(id) {
  return fetchJSON(`/api/documents/${id}/reveal`, { method: "POST" });
}

async function launchDocument(id) {
  return fetchJSON(`/api/documents/${id}/launch`, { method: "POST" });
}

function launchWarningText(payload) {
  const res = payload?.result || payload || {};
  return res.warning || "";
}

async function launchDocumentOrAlert(id) {
  try {
    const payload = await launchDocument(id);
    const warn = launchWarningText(payload);
    if (warn) {
      alert(warn);
    }
  } catch (err) {
    alert(`${err.message}\n\n${desktopHintText()}`);
  }
}

let lastHealthText = "";
let hostOS = "";
let lastDocsSignature = "";
let cachedDocs = [];
const UI_STATE_KEY = "heimdall_ui_state";
let currentView = "folders";
let previousView = "folders";
let folderMode = "browse"; // browse = one folder; columns = Miller columns
let currentFolderPath = "";
let searchQuery = "";
let searchHits = [];
let searchPending = null;
let lastSearchKey = "";
let searchSeq = 0;
let searchLoading = false;
let searchScopeMode = "auto"; // auto | all | folder

function saveUIState() {
  try {
    const payload = {
      view: currentView === "search" ? previousView || "folders" : currentView,
      previousView: previousView === "search" ? "folders" : previousView || "folders",
      folderMode,
      folderPath: currentFolderPath || "",
      searchQuery: searchQuery || "",
      searchScopeMode: searchScopeMode || "auto",
      // Keep the live search surface if the user left mid-query.
      resumeSearch: currentView === "search" && !!(searchQuery || "").trim(),
    };
    localStorage.setItem(UI_STATE_KEY, JSON.stringify(payload));
  } catch (_) {
    /* ignore quota / private mode */
  }
}

function loadUIState() {
  try {
    const raw = localStorage.getItem(UI_STATE_KEY);
    if (!raw) return;
    const s = JSON.parse(raw);
    if (!s || typeof s !== "object") return;
    if (s.folderMode === "browse" || s.folderMode === "columns") {
      folderMode = s.folderMode;
    }
    if (typeof s.folderPath === "string") {
      currentFolderPath = s.folderPath;
    }
    if (s.searchScopeMode === "auto" || s.searchScopeMode === "all" || s.searchScopeMode === "folder") {
      searchScopeMode = s.searchScopeMode;
    }
    if (typeof s.searchQuery === "string") {
      searchQuery = s.searchQuery;
    }
    const baseView =
      s.view === "stream" || s.view === "folders" || s.view === "archive" ? s.view : "folders";
    previousView =
      s.previousView === "stream" || s.previousView === "folders" || s.previousView === "archive"
        ? s.previousView
        : baseView;
    if (s.resumeSearch && searchQuery.trim()) {
      currentView = "search";
    } else {
      currentView = baseView;
    }
  } catch (_) {
    /* keep defaults */
  }
}

function viewCopyFor(view) {
  switch (view) {
    case "folders":
      return t("copyFolders");
    case "archive":
      return t("copyArchive");
    case "search":
      return t("copySearch");
    default:
      return t("copyStream");
  }
}

function matchLabel(key) {
  const k = `match_${key}`;
  const v = t(k);
  return v === k ? key : v;
}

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

function revealGlyph() {
  return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M3.5 8v9.5A1.5 1.5 0 0 0 5 19h14a1.5 1.5 0 0 0 1.5-1.5V10A1.5 1.5 0 0 0 19 8.5h-7.2L10.1 6.8A1.5 1.5 0 0 0 9 6.3H5A1.5 1.5 0 0 0 3.5 7.8V8z" fill="none" stroke="currentColor" stroke-width="1.7"/><circle cx="15.2" cy="14.2" r="2.4" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M16.9 15.9l1.8 1.8" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/></svg>`;
}

function downloadGlyph() {
  return `<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M12 4.5v10.2M8.2 11.2L12 15l3.8-3.8" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 18.5h14" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/></svg>`;
}

function appGlyph() {
  return `<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><rect x="3.5" y="3.5" width="17" height="17" rx="3.2" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M8 12h8M12 8v8" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/></svg>`;
}

function restoreGlyph() {
  return `<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M7.2 8.2H4.4V5.4" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.2 12a6.8 6.8 0 1 0 1.5-4.3" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/><path d="M12 8.2v4.2l2.6 1.5" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
}

function createDocRow(doc, { index = 0, showPath = true, compact = false, matches = null, streamed = false } = {}) {
  const row = document.createElement("article");
  row.className = compact ? "doc-row is-compact" : "doc-row";
  if (streamed) row.classList.add("is-streamed");
  row.dataset.docId = doc.id;
  row.tabIndex = 0;
  if (!streamed) {
    row.style.animationDelay = `${Math.min(index, 12) * 30}ms`;
  }
  const title = doc.title || doc.file_name;
  const ext = fileExt(doc.file_name || doc.relative_path);
  const kind = fileKind(ext);
  const typeKey = String(doc.doc_type || "").trim().toLowerCase();
  let badge = doc.needs_analyze
    ? `<span class="badge pending">${escapeHtml(t("pending"))}</span>`
    : `<span class="badge" title="${escapeHtml(typeKey || "unknown")}">${escapeHtml(formatDocType(doc.doc_type))}</span>`;
  if (doc.archived) {
    badge += ` <span class="badge archived">${escapeHtml(t("badgeArchived"))}</span>`;
  }
  const matchBits = (matches || [])
    .map((m) => matchLabel(m))
    .filter(Boolean);
  const matchLine =
    matchBits.length > 0
      ? `<p class="match-line">${t("matchHits", { bits: matchBits.map(escapeHtml).join(" · ") })}</p>`
      : "";
  const meta = showPath
    ? `${escapeHtml(doc.relative_path)} · v${doc.version_count} · ${fmtDate(doc.updated_at)}`
    : `v${doc.version_count} · ${fmtDate(doc.updated_at)}`;

  const revealLabel = fileManagerLabel(hostOS);
  row.innerHTML = `
    <div class="type-icon kind-${escapeHtml(kind)}" title="${escapeHtml(ext ? `.${ext}` : t("fileLabel"))}">
      ${fileIcon(ext)}
    </div>
    <div class="doc-main">
      <h3>${escapeHtml(title)}</h3>
      <p class="meta">${meta}</p>
      ${matchLine}
    </div>
    ${compact ? "" : badge}
    <div class="doc-actions">
      <button type="button" class="icon-btn reveal-btn" data-reveal="${escapeHtml(doc.id)}" aria-label="${escapeHtml(revealLabel)}" title="${escapeHtml(revealLabel)}">
        ${revealGlyph()}
      </button>
      <button type="button" class="icon-btn info-btn" data-info="${escapeHtml(doc.id)}" aria-label="${escapeHtml(t("showInfo"))}" title="${escapeHtml(t("showInfo"))}">
        <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
          <circle cx="12" cy="12" r="8.25" fill="none" stroke="currentColor" stroke-width="1.8"/>
          <path d="M12 11v5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/>
          <circle cx="12" cy="8.2" r="1" fill="currentColor"/>
        </svg>
      </button>
    </div>
  `;

  row.addEventListener("click", (ev) => {
    if (ev.target.closest(".doc-actions")) return;
    launchDocumentOrAlert(doc.id);
  });
  row.addEventListener("keydown", (ev) => {
    if (ev.key === "Enter" || ev.key === " ") {
      ev.preventDefault();
      launchDocumentOrAlert(doc.id);
    }
  });
  row.querySelector(".reveal-btn").addEventListener("click", async (ev) => {
    ev.stopPropagation();
    const btn = ev.currentTarget;
    btn.disabled = true;
    try {
      await revealDocument(doc.id);
    } catch (err) {
      alert(`${err.message}\n\n${desktopHintText()}`);
    } finally {
      btn.disabled = false;
    }
  });
  row.querySelector(".info-btn").addEventListener("click", (ev) => {
    ev.stopPropagation();
    showDetail(doc.id);
  });
  return row;
}

function formatBytes(n) {
  const x = Number(n) || 0;
  if (x < 1024) return `${x} B`;
  if (x < 1024 * 1024) return `${(x / 1024).toFixed(1)} KB`;
  return `${(x / (1024 * 1024)).toFixed(1)} MB`;
}

function renderVersionList(docId, versions) {
  const list = [...(versions || [])].reverse();
  if (list.length === 0) {
    return `<p class="empty">${escapeHtml(t("emptyVersions"))}</p>`;
  }
  const rows = list
    .map((v) => {
      const current = v.number === (versions || []).length;
      return `
      <li class="version-row${current ? " is-current" : ""}" data-version="${v.number}">
        <div class="version-main">
          <strong>v${v.number}</strong>
          <span class="meta">${escapeHtml(fmtDate(v.created_at))}${current ? ` · ${t("versionCurrent")}` : ""}</span>
          <span class="meta">${escapeHtml(formatBytes(v.size_bytes))}${v.hash ? ` · ${escapeHtml(v.hash)}` : ""}</span>
        </div>
        <div class="version-actions">
          <button type="button" class="icon-btn version-open" data-n="${v.number}" aria-label="${escapeHtml(t("download"))}" title="${escapeHtml(t("download"))}">${downloadGlyph()}</button>
          <button type="button" class="icon-btn version-launch" data-n="${v.number}" aria-label="${escapeHtml(t("openWithApp"))}" title="${escapeHtml(t("openWithApp"))}">${appGlyph()}</button>
          ${current ? "" : `<button type="button" class="icon-btn version-restore" data-n="${v.number}" aria-label="${escapeHtml(t("restore"))}" title="${escapeHtml(t("restore"))}">${restoreGlyph()}</button>`}
        </div>
      </li>`;
    })
    .join("");
  return `<ul class="version-list">${rows}</ul>`;
}

function bindVersionActions(docId, versions) {
  drawerBody.querySelectorAll(".version-open").forEach((btn) => {
    btn.addEventListener("click", () => {
      const n = btn.getAttribute("data-n");
      window.open(`/api/documents/${docId}/versions/${n}/file`, "_blank", "noopener,noreferrer");
    });
  });
  drawerBody.querySelectorAll(".version-launch").forEach((btn) => {
    btn.addEventListener("click", async () => {
      btn.disabled = true;
      try {
        const n = btn.getAttribute("data-n");
        const payload = await fetchJSON(`/api/documents/${docId}/versions/${n}/launch`, {
          method: "POST",
        });
        const warn = launchWarningText(payload);
        if (warn && String(warn).startsWith("historical_copy:")) {
          alert(t("versionCopyHint", { n }));
        } else if (warn) {
          alert(warn);
        }
      } catch (err) {
        alert(`${err.message}\n\n${desktopHintText()}`);
      } finally {
        btn.disabled = false;
      }
    });
  });
  drawerBody.querySelectorAll(".version-restore").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const n = btn.getAttribute("data-n");
      const ver = (versions || []).find((v) => String(v.number) === String(n));
      const label = ver ? `v${ver.number} (${fmtDate(ver.created_at)})` : `v${n}`;
      if (!window.confirm(t("confirmRestore", { label }))) return;
      btn.disabled = true;
      try {
        await fetchJSON(`/api/documents/${docId}/versions/${n}/restore`, { method: "POST" });
        await showDetail(docId);
        await loadDocuments({ force: true });
      } catch (err) {
        alert(err.message);
        btn.disabled = false;
      }
    });
  });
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
    a.name.localeCompare(b.name, (HeimdallI18n && HeimdallI18n.locale) || "en", { sensitivity: "base" })
  );
}

function sortedFiles(node) {
  return [...node.files].sort((a, b) => {
    const an = (a.file_name || a.title || "").toLowerCase();
    const bn = (b.file_name || b.title || "").toLowerCase();
    return an.localeCompare(bn, (HeimdallI18n && HeimdallI18n.locale) || "en");
  });
}

function navigateToFolder(path) {
  currentFolderPath = path || "";
  saveUIState();
  syncSearchScopeBtn();
  if (searchQuery.trim() && currentView === "search") {
    runSearch(searchQuery, { force: true });
    return;
  }
  renderActiveView({ force: true });
}

function effectiveSearchPrefix() {
  if (searchScopeMode === "all") return "";
  if (searchScopeMode === "folder") return currentFolderPath || "";
  // auto: scope to folder when browsing folders (incl. root = all under drive)
  if (currentView === "folders" || previousView === "folders") {
    return currentFolderPath || "";
  }
  // When showing search results that came from folders context
  if (currentView === "search" && previousView === "folders") {
    return currentFolderPath || "";
  }
  return "";
}

function syncSearchScopeBtn() {
  const btn = document.getElementById("searchScopeBtn");
  if (!btn) return;
  const prefix = effectiveSearchPrefix();
  const inFolder = !!prefix;
  btn.classList.toggle("is-scoped", inFolder);
  btn.setAttribute("aria-pressed", inFolder ? "true" : "false");
  if (inFolder) {
    const short = prefix.length > 28 ? `…${prefix.slice(-26)}` : prefix;
    btn.textContent = t("searchFolder", { name: short });
    btn.title = t("scopeFolderOnlyTitle", { path: prefix });
  } else if (searchScopeMode === "all") {
    btn.textContent = t("searchEverywhere");
    btn.title = t("scopeRestoreTitle");
  } else {
    btn.textContent = t("searchEverywhere");
    btn.title =
      currentFolderPath || currentView === "folders" || previousView === "folders"
        ? t("scopeRootTitle")
        : t("scopeNeedFolderTitle");
  }
}

function toggleSearchScope() {
  if (searchScopeMode === "all") {
    searchScopeMode = currentFolderPath ? "folder" : "auto";
  } else if (effectiveSearchPrefix()) {
    searchScopeMode = "all";
  } else {
    searchScopeMode = "all";
  }
  saveUIState();
  syncSearchScopeBtn();
  if (searchQuery.trim()) runSearch(searchQuery, { force: true });
}

function syncArchiveChrome(visible) {
  const chrome = document.getElementById("archiveChrome");
  if (chrome) chrome.hidden = !visible;
}

async function runArchiveRules({ apply = false } = {}) {
  const status = document.getElementById("archiveRulesStatus");
  const previewBtn = document.getElementById("archiveRulesPreviewBtn");
  const applyBtn = document.getElementById("archiveRulesApplyBtn");
  if (status) status.textContent = apply ? t("archiveRulesApplying") : t("archiveRulesPreviewing");
  if (previewBtn) previewBtn.disabled = true;
  if (applyBtn) applyBtn.disabled = true;
  try {
    if (apply) {
      const preview = await fetchJSON("/api/muninn/archive-rules/preview");
      const n = preview.matched || 0;
      if (n === 0) {
        if (status) status.textContent = t("archiveRulesNone");
        return;
      }
      if (!window.confirm(t("confirmArchiveRules", { n }))) {
        if (status) status.textContent = "";
        return;
      }
    }
    const url = apply
      ? "/api/muninn/archive-rules/apply"
      : "/api/muninn/archive-rules/preview";
    const res = await fetchJSON(url, apply ? { method: "POST" } : undefined);
    const matched = res.matched || 0;
    const archived = res.archived || 0;
    if (status) {
      status.textContent =
        matched === 0 && archived === 0
          ? t("archiveRulesNone")
          : t("archiveRulesResult", { matched, archived });
    }
    if (apply) await loadDocuments({ force: true });
  } catch (err) {
    if (status) status.textContent = err.message || String(err);
  } finally {
    if (previewBtn) previewBtn.disabled = false;
    if (applyBtn) applyBtn.disabled = false;
  }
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
  rootBtn.textContent = t("drive");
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
      <span class="meta">${count === 1 ? t("docsCountOne", { n: count }) : t("docsCountMany", { n: count })}</span>
    </span>
    <span class="folder-enter" aria-hidden="true">${enterGlyph()}</span>
  `;
  btn.addEventListener("click", () => navigateToFolder(child.path));
  return btn;
}

function setView(view) {
  if (view !== "stream" && view !== "folders" && view !== "archive" && view !== "search") return;
  if (view !== "search" && currentView !== "search") {
    previousView = view;
  } else if (view !== "search") {
    previousView = view;
  }
  currentView = view;
  document.querySelectorAll(".view-nav .nav-btn").forEach((btn) => {
    const active = btn.dataset.view === view;
    btn.classList.toggle("is-active", active);
    btn.setAttribute("aria-pressed", active ? "true" : "false");
  });
  const titles = {
    stream: t("viewActivity"),
    folders: t("viewFolders"),
    archive: t("viewArchive"),
    search: t("viewSearch"),
  };
  document.getElementById("viewTitle").textContent = titles[view] || t("viewFolders");
  document.getElementById("viewCopy").textContent = viewCopyFor(view);
  saveUIState();
  syncSearchScopeBtn();
  if (view === "search") {
    runSearch(searchQuery, { force: true });
    return;
  }
  loadDocuments({ force: true });
}

function enterSearchView() {
  if (currentView !== "search") {
    if (currentView === "stream" || currentView === "folders" || currentView === "archive") {
      previousView = currentView;
    }
    currentView = "search";
    document.querySelectorAll(".view-nav .nav-btn").forEach((btn) => {
      btn.classList.remove("is-active");
      btn.setAttribute("aria-pressed", "false");
    });
    document.getElementById("viewTitle").textContent = t("viewSearch");
    document.getElementById("viewCopy").textContent = viewCopyFor("search");
    document.getElementById("folderChrome").hidden = true;
    syncArchiveChrome(false);
    saveUIState();
  }
  syncSearchScopeBtn();
}

function leaveSearchView() {
  const back = previousView === "stream" ? "stream" : "folders";
  setView(back);
}

function setSearchHint(html) {
  const text = document.getElementById("searchHintText");
  if (text) text.innerHTML = html;
  else {
    const hint = document.getElementById("searchHint");
    if (hint) hint.innerHTML = html;
  }
}

function setSearchHintSpinner(on) {
  const spin = document.getElementById("searchHintSpinner");
  if (!spin) return;
  spin.hidden = !on;
  spin.setAttribute("aria-hidden", on ? "false" : "true");
}

function setSearchLoading(on, query = "") {
  searchLoading = on;
  const chrome = document.getElementById("searchChrome");
  const field = document.querySelector(".search-field");
  chrome?.classList.toggle("is-loading", on);
  field?.classList.toggle("is-loading", on);
  chrome?.setAttribute("aria-busy", on ? "true" : "false");
  setSearchHintSpinner(on);
  if (on) {
    const prefix = effectiveSearchPrefix();
    const scope = prefix ? t("inFolderQuoted", { path: prefix }) : "";
    const forQ = query ? t("searchFor", { q: query }) : "";
    setSearchHint(t("searchRunning", { for: forQ, scope }));
  }
}

function renderSearchLoading(list, q) {
  list.classList.remove("is-folders", "is-columns");
  const prefix = effectiveSearchPrefix();
  list.innerHTML = `
    <div class="search-status" role="status" aria-live="polite">
      <span class="spinner" aria-hidden="true"></span>
      <div>
        <p class="search-status-title">${escapeHtml(t("searchingDocuments"))}</p>
        <p class="meta">“${escapeHtml(q)}”${prefix ? t("scopeFolderMeta", { path: escapeHtml(prefix) }) : t("scopeDriveMeta")}</p>
      </div>
    </div>
  `;
}

function syncSearchScanFooter(list, { scanning, q, hitCount }) {
  let footer = list.querySelector(".search-scan-footer");
  if (!scanning) {
    footer?.remove();
    return;
  }
  if (!footer) {
    footer = document.createElement("div");
    footer.className = "search-scan-footer";
    footer.setAttribute("role", "status");
    footer.setAttribute("aria-live", "polite");
    list.appendChild(footer);
  }
  footer.innerHTML = `
    <span class="spinner" aria-hidden="true"></span>
    <span>${hitCount > 0 ? t("moreHitsScanning") : t("noHitsYetScanning")} <span class="meta">“${escapeHtml(q)}”</span></span>
  `;
}

function renderSearch(list, hits, { scanning = false, append = false } = {}) {
  const q = searchQuery.trim();
  const prefix = effectiveSearchPrefix();
  const scopeNote = prefix
    ? ` · <code>${escapeHtml(prefix)}</code>`
    : t("scopeDriveMeta");
  if (!q) {
    setSearchHint(t("tipFolderSearch", { scope: scopeNote }));
    list.innerHTML = `<p class="empty">${t("searchPromptEmpty")}</p>`;
    return;
  }
  if (!hits || hits.length === 0) {
    if (scanning) {
      setSearchHint(t("searchRunning", { for: "", scope: scopeNote }));
      // Keep existing rows if any; only show placeholder when list is empty of hits.
      if (!list.querySelector("[data-doc-id]")) {
        list.innerHTML = `
          <div class="search-status" role="status" aria-live="polite">
            <span class="spinner" aria-hidden="true"></span>
            <div>
              <p class="search-status-title">${escapeHtml(t("noHitsYetScanning"))}</p>
              <p class="meta">“${escapeHtml(q)}”</p>
            </div>
          </div>
        `;
      } else {
        syncSearchScanFooter(list, { scanning: true, q, hitCount: 0 });
      }
      return;
    }
    setSearchHint(t("noHitsHint", { scope: scopeNote }));
    const under = prefix ? t("underFolder", { path: prefix }) : "";
    list.innerHTML = `<p class="empty">${escapeHtml(t("emptySearchScoped", { q, under }))}</p>`;
    return;
  }
  const suffix = scanning ? t("searchRunningShort") : "";
  const countLabel = hits.length === 1 ? t("hitCount", { n: hits.length }) : t("hitsCount", { n: hits.length });
  setSearchHint(`${countLabel}${scopeNote}${suffix}`);

  if (!append) {
    list.innerHTML = "";
    hits.forEach((hit, index) => {
      list.appendChild(
        createDocRow(hit, {
          index,
          showPath: true,
          matches: hit.matches || [],
        })
      );
    });
    syncSearchScanFooter(list, { scanning, q, hitCount: hits.length });
    return;
  }

  // Append-only: keep existing rows, add new ids, update scan footer.
  list.querySelectorAll(".search-status, .empty").forEach((el) => el.remove());
  const seen = new Set(
    [...list.querySelectorAll("[data-doc-id]")].map((el) => el.dataset.docId)
  );
  let index = seen.size;
  const footer = list.querySelector(".search-scan-footer");
  for (const hit of hits) {
    if (!hit?.id || seen.has(hit.id)) continue;
    seen.add(hit.id);
    const row = createDocRow(hit, {
      index: index++,
      showPath: true,
      matches: hit.matches || [],
      streamed: true,
    });
    if (footer) list.insertBefore(row, footer);
    else list.appendChild(row);
  }
  syncSearchScanFooter(list, { scanning, q, hitCount: hits.length });
}

async function runSearch(q, { force = false } = {}) {
  let query = q;
  // Archive view search should include archived docs (English filter key).
  if (
    (currentView === "archive" || previousView === "archive") &&
    query.trim() &&
    !/(^|\s)archived:/i.test(query)
  ) {
    query = `${query.trim()} archived:yes`;
  }
  searchQuery = q;
  saveUIState();
  const list = document.getElementById("list");
  const key = query.trim();
  const prefix = effectiveSearchPrefix();
  const cacheKey = `${key}||${prefix}`;
  if (!force && cacheKey === lastSearchKey && currentView === "search" && !searchLoading) {
    return;
  }
  if (!key) {
    searchSeq += 1;
    lastSearchKey = "";
    searchHits = [];
    setSearchLoading(false);
    if (currentView === "search") {
      leaveSearchView();
    } else {
      syncSearchScopeBtn();
      setSearchHint(t("searchHint"));
    }
    return;
  }

  enterSearchView();
  const seq = ++searchSeq;
  setSearchLoading(true, key);
  searchHits = [];
  list.classList.remove("is-folders", "is-columns");
  renderSearchLoading(list, key);

  try {
    let url = `/api/search/stream?q=${encodeURIComponent(key)}`;
    if (prefix) url += `&path_prefix=${encodeURIComponent(prefix)}`;
    const res = await fetch(url);
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    if (!res.body) throw new Error("no response body");

    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    let finalHits = [];

    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      if (seq !== searchSeq) {
        try {
          await reader.cancel();
        } catch (_) {
          /* ignore */
        }
        return;
      }
      buf += decoder.decode(value, { stream: true });
      const lines = buf.split("\n");
      buf = lines.pop() || "";
      for (const line of lines) {
        const trimmed = line.trim();
        if (!trimmed) continue;
        const chunk = JSON.parse(trimmed);
        if (chunk.error) throw new Error(chunk.error);
        finalHits = chunk.hits || [];
        searchHits = finalHits;
        if (currentView === "search") {
          renderSearch(list, searchHits, {
            scanning: !!chunk.partial,
            append: true,
          });
          // Yield so the browser can paint between NDJSON chunks.
          await new Promise((r) => requestAnimationFrame(r));
        }
        if (seq !== searchSeq) {
          try {
            await reader.cancel();
          } catch (_) {
            /* ignore */
          }
          return;
        }
      }
    }
    if (buf.trim() && seq === searchSeq) {
      const chunk = JSON.parse(buf.trim());
      if (chunk.error) throw new Error(chunk.error);
      finalHits = chunk.hits || [];
      searchHits = finalHits;
    }
    if (seq !== searchSeq) return;
    lastSearchKey = cacheKey;
    searchHits = finalHits;
    setSearchLoading(false);
    if (currentView === "search") {
      renderSearch(list, searchHits, { scanning: false, append: true });
    }
  } catch (err) {
    if (seq !== searchSeq) return;
    setSearchLoading(false);
    if (currentView === "search") {
      setSearchHint(t("searchFailed"));
      list.innerHTML = `<p class="empty">${escapeHtml(t("emptyError", { msg: err.message }))}</p>`;
    }
  }
}

function scheduleSearch(q) {
  if (searchPending) clearTimeout(searchPending);
  const key = String(q || "").trim();
  if (key) {
    enterSearchView();
    setSearchLoading(true, key);
    setSearchHint(t("searchPreparing"));
  }
  searchPending = setTimeout(() => {
    searchPending = null;
    runSearch(q);
  }, 220);
}

function setFolderMode(mode) {
  if (mode !== "browse" && mode !== "columns") return;
  folderMode = mode;
  saveUIState();
  renderActiveView({ force: true });
}

function renderStream(list, docs) {
  docs.forEach((doc, index) => {
    list.appendChild(createDocRow(doc, { index, showPath: true }));
  });
}

function ensureCurrentFolder(tree) {
  if (!getNodeAtPath(tree, currentFolderPath)) {
    if (currentFolderPath) {
      currentFolderPath = "";
      saveUIState();
    }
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
        <span class="meta">${escapeHtml(t("parentFolder"))}</span>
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
      `<p class="empty">${escapeHtml(t("emptyFolder"))}</p>`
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
  const archiveOn = currentView === "archive";
  const searchOn = currentView === "search";

  syncFolderChrome(foldersOn && docs && docs.length > 0);
  syncArchiveChrome(archiveOn);
  syncSearchScopeBtn();

  if (searchOn) {
    list.classList.remove("is-folders", "is-columns");
    list.innerHTML = "";
    renderSearch(list, searchHits);
    return;
  }

  if (!docs || docs.length === 0) {
    list.innerHTML = `<p class="empty">${escapeHtml(archiveOn ? t("emptyArchive") : t("emptyWatch"))}</p>`;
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

let analyzeBusy = false;
let lastHuginnStats = null;
// Client-side fallback when the server has not yet reported done/total.
let analyzeDoneLocal = 0;
let analyzeTotalLocal = 0;
let analyzePrevPending = 0;

function updateAnalyzeProgress(huginn) {
  const root = document.getElementById("analyzeProgress");
  const label = document.getElementById("analyzeProgressLabel");
  const fill = document.getElementById("analyzeProgressFill");
  const track = document.getElementById("analyzeProgressTrack");
  if (!root || !label || !fill || !track) return;

  if (huginn) lastHuginnStats = huginn;
  const src = huginn || { active: 0, pending: 0 };
  const active = Number(src.active || 0);
  const pending = Number(src.pending || 0);
  const busy = active > 0 || pending > 0;
  analyzeBusy = busy;

  if (!busy) {
    analyzeDoneLocal = 0;
    analyzeTotalLocal = 0;
    analyzePrevPending = 0;
    root.hidden = true;
    root.classList.remove("is-indeterminate");
    fill.style.width = "0%";
    track.setAttribute("aria-valuenow", "0");
    return;
  }

  let done = Number(src.done);
  let total = Number(src.total);
  const serverProgress = Number.isFinite(done) && Number.isFinite(total) && total > 0;

  if (!serverProgress) {
    if (analyzeTotalLocal === 0) {
      analyzeTotalLocal = Math.max(pending, active, 1);
      analyzeDoneLocal = 0;
      analyzePrevPending = pending;
    } else if (pending > analyzePrevPending) {
      analyzeTotalLocal += pending - analyzePrevPending;
    } else if (pending < analyzePrevPending) {
      analyzeDoneLocal += analyzePrevPending - pending;
    }
    analyzePrevPending = pending;
    analyzeTotalLocal = Math.max(analyzeTotalLocal, analyzeDoneLocal + pending);
    done = analyzeDoneLocal;
    total = analyzeTotalLocal;
  }

  const pct = total > 0 ? Math.min(100, Math.round((done / total) * 100)) : 0;
  const indeterminate = done === 0 && active > 0 && pending > 0;

  root.hidden = false;
  root.classList.toggle("is-indeterminate", indeterminate);
  if (!indeterminate) {
    fill.style.width = `${pct}%`;
    track.setAttribute("aria-valuenow", String(pct));
  } else {
    fill.style.width = "";
    track.setAttribute("aria-valuenow", "0");
  }
  label.textContent = t("analyzeProgress", {
    done,
    total,
    active,
    pending,
  });
}

async function loadHealth() {
  const el = document.getElementById("status");
  try {
    const h = await fetchJSON("/api/health");
    if (h.os) hostOS = h.os;
    const huginnModel = h.huginn?.text_model || h.huginn?.vision_model || h.huginn?.model || null;
    const bits = [h.status, h.version ? `v${h.version}` : null, huginnModel].filter(Boolean);
    const text = bits.join(" · ");
    if (text !== lastHealthText) {
      lastHealthText = text;
      el.textContent = text;
    }
    updateAnalyzeProgress(h.huginn);
  } catch {
    if (lastHealthText !== "offline") {
      lastHealthText = "offline";
      el.textContent = t("offline");
    }
    updateAnalyzeProgress(null);
  }
}

function documentsListURL() {
  // Folders and Activity show only active docs; Archive view is exclusive.
  if (currentView === "archive") return "/api/documents?archived=1";
  return "/api/documents";
}

async function loadDocuments({ force = false } = {}) {
  const list = document.getElementById("list");
  try {
    const docs = await fetchJSON(documentsListURL());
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
      list.innerHTML = `<p class="empty">${escapeHtml(t("emptyError", { msg: err.message }))}</p>`;
    }
  }
}

async function showDetail(id) {
  drawerTitle.textContent = t("loading");
  drawerBody.innerHTML = `<p class="empty">${escapeHtml(t("loading"))}</p>`;
  openDrawer();
  try {
    const [doc, versions] = await Promise.all([
      fetchJSON(`/api/documents/${id}`),
      fetchJSON(`/api/documents/${id}/versions`),
    ]);
    const analysis = doc.analysis || {};
    const extracted = doc.extracted || analysis.extracted || {};
    drawerTitle.textContent = doc.title || doc.file_name || t("document");
    drawerBody.innerHTML = `
      <p class="meta">${escapeHtml(doc.relative_path)}</p>
      <p><strong>${escapeHtml(t("type"))}:</strong> ${escapeHtml(doc.doc_type ? formatDocType(doc.doc_type) : t("emDash"))}${doc.doc_type ? ` <span class="type-key">(${escapeHtml(String(doc.doc_type).toLowerCase())})</span>` : ""}</p>
      <p><strong>${escapeHtml(t("tags"))}:</strong> ${(doc.tags || []).map(escapeHtml).join(", ") || t("emDash")}</p>
      <p><strong>${escapeHtml(t("summary"))}:</strong> ${escapeHtml(doc.summary || analysis.summary || t("emDash"))}</p>
      <div class="drawer-actions">
        <button type="button" class="btn" id="launchFileBtn">${escapeHtml(t("openWithApp"))}</button>
        <button type="button" class="btn" id="revealFileBtn">${escapeHtml(fileManagerLabel(hostOS))}</button>
        <button type="button" class="btn" id="openFileBtn">${escapeHtml(t("download"))}</button>
        <button type="button" class="btn" id="analyzeBtn">${escapeHtml(t("reanalyze"))}</button>
        <button type="button" class="btn" id="archiveBtn">${escapeHtml(doc.archived ? t("unarchive") : t("archive"))}</button>
        <button type="button" class="btn btn-danger" id="deleteBtn">${escapeHtml(t("delete"))}</button>
      </div>
      <h3>${escapeHtml(t("versions", { n: (versions || []).length }))}</h3>
      ${renderVersionList(id, versions)}
      <h3>${escapeHtml(t("extractedFields"))}</h3>
      <pre>${escapeHtml(JSON.stringify(extracted, null, 2))}</pre>
      <h3>${escapeHtml(t("fullTextOcr"))}</h3>
      <pre>${escapeHtml(analysis.full_text || t("emDash"))}</pre>
      <h3>${escapeHtml(t("rawResponse"))}</h3>
      <pre>${escapeHtml(analysis.error || analysis.raw_response || t("emDash"))}</pre>
      <h3>${escapeHtml(t("documentJson"))}</h3>
      <pre>${escapeHtml(JSON.stringify(doc, null, 2))}</pre>
    `;
    bindVersionActions(id, versions);
    document.getElementById("launchFileBtn").addEventListener("click", async () => {
      const btn = document.getElementById("launchFileBtn");
      btn.disabled = true;
      try {
        await launchDocumentOrAlert(id);
      } catch (err) {
        alert(`${err.message}\n\n${desktopHintText()}`);
      } finally {
        btn.disabled = false;
        btn.textContent = t("openWithApp");
      }
    });
    document.getElementById("revealFileBtn").addEventListener("click", async () => {
      const btn = document.getElementById("revealFileBtn");
      const label = fileManagerLabel(hostOS);
      btn.disabled = true;
      try {
        await revealDocument(id);
      } catch (err) {
        alert(`${err.message}\n\n${desktopHintText()}`);
      } finally {
        btn.disabled = false;
        btn.textContent = label;
      }
    });
    document.getElementById("openFileBtn").addEventListener("click", () => openDocumentFile(id));
    document.getElementById("analyzeBtn").addEventListener("click", async () => {
      const btn = document.getElementById("analyzeBtn");
      btn.disabled = true;
      btn.textContent = t("analyzing");
      try {
        await fetchJSON(`/api/documents/${id}/analyze`, { method: "POST" });
        await showDetail(id);
        await loadDocuments();
      } catch (err) {
        alert(err.message);
        btn.disabled = false;
        btn.textContent = t("reanalyze");
      }
    });
    document.getElementById("archiveBtn").addEventListener("click", async () => {
      const name = doc.title || doc.file_name || id;
      const archived = !!doc.archived;
      const ok = window.confirm(archived ? t("confirmUnarchive", { name }) : t("confirmArchive", { name }));
      if (!ok) return;
      const btn = document.getElementById("archiveBtn");
      btn.disabled = true;
      btn.textContent = archived ? t("unarchiving") : t("archiving");
      try {
        const path = archived ? `/api/documents/${id}/unarchive` : `/api/documents/${id}/archive`;
        await fetchJSON(path, { method: "POST" });
        closeDrawer();
        await loadDocuments({ force: true });
      } catch (err) {
        alert(err.message);
        btn.disabled = false;
        btn.textContent = archived ? t("unarchive") : t("archive");
      }
    });
    document.getElementById("deleteBtn").addEventListener("click", async () => {
      const name = doc.title || doc.file_name || id;
      const ok = window.confirm(t("confirmDelete", { name }));
      if (!ok) return;
      const btn = document.getElementById("deleteBtn");
      btn.disabled = true;
      btn.textContent = t("deleting");
      try {
        await fetchJSON(`/api/documents/${id}`, { method: "DELETE" });
        closeDrawer();
        await loadDocuments();
      } catch (err) {
        alert(err.message);
        btn.disabled = false;
        btn.textContent = t("delete");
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
  btn.addEventListener("click", () => {
    const input = document.getElementById("searchInput");
    if (input) input.value = "";
    searchQuery = "";
    searchHits = [];
    lastSearchKey = "";
    searchScopeMode = "auto";
    renderTypeFilters();
    setView(btn.dataset.view);
  });
});
document.querySelectorAll("[data-folder-mode]").forEach((btn) => {
  btn.addEventListener("click", () => setFolderMode(btn.dataset.folderMode));
});
document.getElementById("searchInput").addEventListener("input", (ev) => {
  scheduleSearch(ev.target.value);
  renderTypeFilters();
});
document.getElementById("searchInput").addEventListener("keydown", (ev) => {
  if (ev.key === "Escape") {
    ev.target.value = "";
    runSearch("", { force: true });
    renderTypeFilters();
  }
});
document.getElementById("typeFilters")?.addEventListener("click", (ev) => {
  const btn = ev.target.closest("[data-type]");
  if (!btn) return;
  toggleTypeFilter(btn.dataset.type);
});
document.getElementById("archiveRulesPreviewBtn")?.addEventListener("click", () => {
  runArchiveRules({ apply: false });
});
document.getElementById("archiveRulesApplyBtn")?.addEventListener("click", () => {
  runArchiveRules({ apply: true });
});
document.getElementById("searchScopeBtn").addEventListener("click", toggleSearchScope);
document.getElementById("closeDrawer").addEventListener("click", closeDrawer);
document.getElementById("drawerBackdrop").addEventListener("click", closeDrawer);
document.getElementById("settingsBtn")?.addEventListener("click", () => openSettings());
document.getElementById("helpBtn")?.addEventListener("click", () => openHelp());
document.querySelectorAll("[data-help-lang]").forEach((btn) => {
  btn.addEventListener("click", () => openHelp(btn.dataset.helpLang));
});
document.addEventListener("keydown", (ev) => {
  if (ev.key === "Escape" && drawerRoot.classList.contains("is-open")) {
    closeDrawer();
  }
});

window.onHeimdallLocaleChange = function () {
  syncSearchScopeBtn();
  renderTypeFilters();
  if (lastHuginnStats) updateAnalyzeProgress(lastHuginnStats);
  setView(currentView);
  if (currentView === "search") {
    runSearch(searchQuery, { force: true });
  } else {
    renderActiveView({ force: true });
  }
};

loadUIState();

if (window.HeimdallI18n) {
  HeimdallI18n.init();
}

const searchInput = document.getElementById("searchInput");
if (searchInput && searchQuery) {
  searchInput.value = searchQuery;
}

// Apply restored view chrome before the first document paint.
document.querySelectorAll(".view-nav .nav-btn").forEach((btn) => {
  const active = currentView !== "search" && btn.dataset.view === currentView;
  btn.classList.toggle("is-active", active);
  btn.setAttribute("aria-pressed", active ? "true" : "false");
});
document.querySelectorAll("[data-folder-mode]").forEach((btn) => {
  const active = btn.dataset.folderMode === folderMode;
  btn.classList.toggle("is-active", active);
  btn.setAttribute("aria-pressed", active ? "true" : "false");
});
{
  const titles = {
    stream: t("viewActivity"),
    folders: t("viewFolders"),
    archive: t("viewArchive"),
    search: t("viewSearch"),
  };
  const titleView = currentView === "search" ? "search" : currentView;
  document.getElementById("viewTitle").textContent = titles[titleView] || t("viewFolders");
  document.getElementById("viewCopy").textContent = viewCopyFor(titleView);
}
syncSearchScopeBtn();
renderTypeFilters();
saveUIState();

loadHealth();
loadDocuments();
setInterval(() => {
  loadHealth();
  // Refresh document list faster while HUGINN is working so badges catch up.
  if (analyzeBusy) loadDocuments();
}, 1000);
setInterval(() => {
  loadDocuments();
}, 8000);
