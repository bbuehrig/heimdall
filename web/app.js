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

function openDrawer({ help = false, settings = false } = {}) {
  drawerRoot.classList.toggle("is-help", !!help);
  drawerRoot.classList.toggle("is-settings", !!settings);
  const langSwitch = document.getElementById("helpLangSwitch");
  if (langSwitch) langSwitch.hidden = !help;
  drawerRoot.classList.add("is-open");
  drawerRoot.setAttribute("aria-hidden", "false");
  document.body.style.overflow = "hidden";
}

function closeDrawer() {
  drawerRoot.classList.remove("is-open", "is-help", "is-settings");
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
    const heading = line.match(/^(#{1,3})\s+(.+?)(?:\s+\{#([a-z0-9-]+)\})?\s*$/);
    if (heading) {
      const level = heading[1].length;
      const idAttr = heading[3] ? ` id="${escapeHtml(heading[3])}"` : "";
      html.push(`<h${level}${idAttr}>${inlineMarkdown(heading[2].trim())}</h${level}>`);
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

function helpSectionId() {
  if (drawerRoot.classList.contains("is-settings")) return "help-settings";
  if (currentView === "search") return "help-search";
  switch (currentView) {
    case "folders":
      return folderMode === "recent" ? "help-activity" : "help-folders";
    case "archive":
      return "help-archive";
    case "skald":
      return "help-skald";
    case "post":
      return "help-post";
    default:
      return "help-overview";
  }
}

function helpTopicLabel(sectionId) {
  const key = {
    "help-folders": "helpTopic_folders",
    "help-activity": "helpTopic_activity",
    "help-archive": "helpTopic_archive",
    "help-skald": "helpTopic_skald",
    "help-post": "helpTopic_post",
    "help-search": "helpTopic_search",
    "help-settings": "helpTopic_settings",
    "help-overview": "helpTopic_overview",
  }[sectionId];
  return t(key || "helpTopic_overview");
}

function scrollHelpToContext(sectionId) {
  if (!sectionId) return;
  const target = drawerBody.querySelector(`#${CSS.escape(sectionId)}`);
  if (!target) return;
  drawerBody.querySelectorAll(".help-target").forEach((el) => el.classList.remove("help-target"));
  target.classList.add("help-target");
  requestAnimationFrame(() => {
    target.scrollIntoView({ block: "start", behavior: "smooth" });
  });
}

async function openHelp(lang) {
  const chosen = lang || docsLangFromUI();
  const sectionId = helpSectionId();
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
    const topic = helpTopicLabel(sectionId);
    const banner = `<p class="help-context">${escapeHtml(t("helpContextBanner", { topic }))}</p>`;
    drawerBody.innerHTML = `${banner}<article class="help-doc">${renderMarkdown(guide.markdown || "")}</article>`;
    scrollHelpToContext(sectionId);
  } catch (err) {
    drawerBody.innerHTML = `<p class="empty">${escapeHtml(err.message || t("emptyError", { msg: "docs" }))}</p>`;
  }
}

async function openSettings() {
  drawerTitle.textContent = t("settingsTitle");
  drawerBody.innerHTML = `<p class="empty">${escapeHtml(t("loading"))}</p>`;
  openDrawer({ settings: true });
  try {
    const [s, seller, series, skaldSettings, smtpSettings, imapSettings] = await Promise.all([
      fetchJSON("/api/settings/archive"),
      fetchJSON("/api/skald/seller").catch(() => null),
      fetchJSON("/api/skald/series").catch(() => null),
      fetchJSON("/api/skald/settings").catch(() => null),
      fetchJSON("/api/settings/smtp").catch(() => null),
      fetchJSON("/api/post/settings").catch(() => null),
    ]);
    const existingRules = Array.isArray(s.archive_rules) ? s.archive_rules : [];
    const sv = seller || {};
    const area = (k) => k.includes("text") || k === "footer_note";
    const fieldHTML = (k) => {
      const label = escapeHtml(t("skaldField_" + k) || k);
      if (area(k)) {
        return `<label class="settings-field"><span>${label}</span><textarea id="set_seller_${k}" rows="2">${escapeHtml(sv[k] || "")}</textarea></label>`;
      }
      return `<label class="settings-field"><span>${label}</span><input id="set_seller_${k}" value="${escapeHtml(sv[k] || "")}" /></label>`;
    };
    const sellerPartyFields = [
      "name", "street", "postal_code", "city", "country_code", "email", "phone",
      "contact_name", "website", "vat_id", "tax_number",
    ];
    const sellerBankFields = [
      "iban", "bic", "bank_name", "account_holder", "managing_director", "register_number",
    ];
    const layoutAssetFields = ["logo_rel_path", "signature_rel_path", "closing_name"];
    const layoutTextFields = ["intro_text", "payment_text", "footer_note"];
    const taxRates = Array.isArray(sv.tax_rates) && sv.tax_rates.length ? sv.tax_rates : ["0", "7", "19"];
    const outputDir = (skaldSettings && skaldSettings.output_dir) || "Ausgangsrechnungen";
    const smtp = smtpSettings || {};
    const smtpPort = smtp.port || 587;
    const smtpPasswordPlaceholder = smtp.password_set ? t("smtpPasswordKeep") : "";
    drawerBody.innerHTML = `
      <section class="settings-panel">
        <label class="settings-field settings-locale">
          <span>${escapeHtml(t("language"))}</span>
          <select id="localeSelect" aria-label="${escapeHtml(t("language"))}"></select>
        </label>
        <div class="settings-tabs folder-mode-nav" role="tablist">
          <button type="button" class="nav-btn is-active" data-settings-tab="archive" aria-pressed="true">${escapeHtml(t("settingsArchiveHeading"))}</button>
          <button type="button" class="nav-btn" data-settings-tab="mail" aria-pressed="false">${escapeHtml(t("settingsMailHeading"))}</button>
          <button type="button" class="nav-btn" data-settings-tab="skald" aria-pressed="false">${escapeHtml(t("settingsSkaldHeading"))}</button>
        </div>
        <div id="settingsTabMail" hidden>
          <p class="meta">${escapeHtml(t("settingsMailIntro"))}</p>
          <h4>${escapeHtml(t("smtpHeading"))}</h4>
          <p class="meta">${escapeHtml(t("smtpSettingsHint"))}</p>
          <div class="settings-skald-grid">
            <label class="settings-field"><span>${escapeHtml(t("smtpHost"))}</span>
              <input id="set_smtp_host" value="${escapeHtml(smtp.host || "")}" autocomplete="off" /></label>
            <label class="settings-field"><span>${escapeHtml(t("smtpPort"))}</span>
              <input id="set_smtp_port" type="number" min="1" max="65535" value="${escapeHtml(String(smtpPort))}" /></label>
            <label class="settings-field"><span>${escapeHtml(t("smtpUser"))}</span>
              <input id="set_smtp_user" value="${escapeHtml(smtp.user || "")}" autocomplete="username" /></label>
            <label class="settings-field"><span>${escapeHtml(t("smtpPassword"))}</span>
              <input id="set_smtp_password" type="password" value="" placeholder="${escapeHtml(smtpPasswordPlaceholder)}" autocomplete="new-password" /></label>
            <label class="settings-field"><span>${escapeHtml(t("smtpFromName"))}</span>
              <input id="set_smtp_from_name" value="${escapeHtml(smtp.from_name || "")}" autocomplete="organization" /></label>
            <label class="settings-field"><span>${escapeHtml(t("smtpFrom"))}</span>
              <input id="set_smtp_from" type="email" value="${escapeHtml(smtp.from || "")}" autocomplete="email" /></label>
          </div>
          ${window.HeimdallPost ? HeimdallPost.settingsHTML(imapSettings) : ""}
          <div class="drawer-actions settings-actions">
            <button type="button" class="btn" id="settingsSaveMailBtn">${escapeHtml(t("settingsSave"))}</button>
            <span class="archive-rules-status" id="settingsMailSaveStatus"></span>
          </div>
        </div>
        <div id="settingsTabArchive">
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
          <p class="meta">${escapeHtml(t("settingsRulesConfigOnly"))}</p>
          <div class="drawer-actions settings-actions">
            <button type="button" class="btn" id="settingsSaveBtn">${escapeHtml(t("settingsSave"))}</button>
            <span class="archive-rules-status" id="settingsSaveStatus"></span>
          </div>
        </div>
        <div id="settingsTabSkald" hidden>
          <p class="meta">${escapeHtml(t("settingsSkaldIntro"))}</p>
          <div class="settings-subtabs folder-mode-nav" role="tablist">
            <button type="button" class="nav-btn is-active" data-skald-sub="seller" aria-pressed="true">${escapeHtml(t("settingsSkaldTabSeller"))}</button>
            <button type="button" class="nav-btn" data-skald-sub="layout" aria-pressed="false">${escapeHtml(t("settingsSkaldTabLayout"))}</button>
            <button type="button" class="nav-btn" data-skald-sub="numbers" aria-pressed="false">${escapeHtml(t("settingsSkaldTabNumbers"))}</button>
            <button type="button" class="nav-btn" data-skald-sub="import" aria-pressed="false">${escapeHtml(t("settingsSkaldTabImport"))}</button>
          </div>
          <div id="skaldSubSeller">
            <div class="settings-skald-grid">${sellerPartyFields.map(fieldHTML).join("")}</div>
            <h4>${escapeHtml(t("settingsSkaldBankHeading"))}</h4>
            <div class="settings-skald-grid">${sellerBankFields.map(fieldHTML).join("")}</div>
          </div>
          <div id="skaldSubLayout" hidden>
            <label class="settings-check">
              <input type="checkbox" id="set_seller_show_logo" ${sv.show_logo || sv.logo_rel_path ? "checked" : ""} />
              <span>${escapeHtml(t("skaldShowLogo"))}</span>
            </label>
            <label class="settings-check">
              <input type="checkbox" id="set_seller_show_sender_line" ${sv.show_sender_line !== false ? "checked" : ""} />
              <span>${escapeHtml(t("skaldShowSenderLine"))}</span>
            </label>
            <p class="meta">${escapeHtml(t("skaldAssetHint"))}</p>
            <div class="settings-skald-grid">${layoutAssetFields.map(fieldHTML).join("")}</div>
            ${layoutTextFields.map(fieldHTML).join("")}
          </div>
          <div id="skaldSubNumbers" hidden>
            <h4>${escapeHtml(t("skaldSeries"))}</h4>
            <div class="settings-skald-grid">
              <label class="settings-field"><span>${escapeHtml(t("skaldPrefix"))}</span>
                <input id="set_series_prefix" value="${escapeHtml((series && series.prefix) || "RE")}" /></label>
              <label class="settings-field"><span>${escapeHtml(t("skaldNextNumber"))}</span>
                <input id="set_series_next" type="number" value="${escapeHtml(String((series && series.next_number) || 1))}" /></label>
            </div>
            <label class="settings-field"><span>${escapeHtml(t("skaldPattern"))}</span>
              <input id="set_series_pattern" value="${escapeHtml((series && series.pattern) || "{prefix}-{yyyy}-{####}")}" /></label>
            <label class="settings-check">
              <input type="checkbox" id="set_series_year_reset" ${(series && series.year_reset) ? "checked" : ""} />
              <span>${escapeHtml(t("skaldYearReset"))}</span>
            </label>
            <h4>${escapeHtml(t("skaldSeriesProduct"))}</h4>
            <div class="settings-skald-grid">
              <label class="settings-field"><span>${escapeHtml(t("skaldPrefix"))}</span>
                <input id="set_series_product_prefix" value="${escapeHtml((series && series.product && series.product.prefix) || "ART")}" /></label>
              <label class="settings-field"><span>${escapeHtml(t("skaldNextNumber"))}</span>
                <input id="set_series_product_next" type="number" value="${escapeHtml(String((series && series.product && series.product.next_number) || 1))}" /></label>
            </div>
            <label class="settings-field"><span>${escapeHtml(t("skaldPattern"))}</span>
              <input id="set_series_product_pattern" value="${escapeHtml((series && series.product && series.product.pattern) || "{prefix}-{####}")}" /></label>
            <label class="settings-check">
              <input type="checkbox" id="set_series_product_year_reset" ${(series && series.product && series.product.year_reset) ? "checked" : ""} />
              <span>${escapeHtml(t("skaldYearReset"))}</span>
            </label>
            <h4>${escapeHtml(t("skaldSeriesService"))}</h4>
            <div class="settings-skald-grid">
              <label class="settings-field"><span>${escapeHtml(t("skaldPrefix"))}</span>
                <input id="set_series_service_prefix" value="${escapeHtml((series && series.service && series.service.prefix) || "DL")}" /></label>
              <label class="settings-field"><span>${escapeHtml(t("skaldNextNumber"))}</span>
                <input id="set_series_service_next" type="number" value="${escapeHtml(String((series && series.service && series.service.next_number) || 1))}" /></label>
            </div>
            <label class="settings-field"><span>${escapeHtml(t("skaldPattern"))}</span>
              <input id="set_series_service_pattern" value="${escapeHtml((series && series.service && series.service.pattern) || "{prefix}-{####}")}" /></label>
            <label class="settings-check">
              <input type="checkbox" id="set_series_service_year_reset" ${(series && series.service && series.service.year_reset) ? "checked" : ""} />
              <span>${escapeHtml(t("skaldYearReset"))}</span>
            </label>
            <h4>${escapeHtml(t("skaldTaxRatesHeading"))}</h4>
            <p class="meta">${escapeHtml(t("skaldTaxRatesHint"))}</p>
            <label class="settings-field"><span>${escapeHtml(t("skaldTaxRates"))}</span>
              <input id="set_seller_tax_rates" value="${escapeHtml(taxRates.join(", "))}" /></label>
            <label class="settings-field"><span>${escapeHtml(t("skaldDefaultTaxRate"))}</span>
              <select id="set_seller_default_tax_rate">${
                taxRates
                  .map((r) => {
                    const cur = String(sv.default_tax_rate || "19");
                    return `<option value="${escapeHtml(String(r))}" ${String(r) === cur ? "selected" : ""}>${escapeHtml(String(r))} %</option>`;
                  })
                  .join("")
              }</select></label>
          </div>
          <div id="skaldSubImport" hidden>
            <h4>${escapeHtml(t("skaldOutputDir"))}</h4>
            <p class="meta">${escapeHtml(t("skaldOutputDirHint"))}</p>
            <label class="settings-field"><span>${escapeHtml(t("skaldOutputDir"))}</span>
              <input id="set_skald_output_dir" value="${escapeHtml(outputDir)}" /></label>
            <h4>${escapeHtml(t("skaldCsvImportHeading"))}</h4>
            <p class="meta">${escapeHtml(t("skaldCsvImportHint"))}</p>
            <label class="settings-field"><span>${escapeHtml(t("skaldImportCustomers"))}</span>
              <div class="settings-file-row">
                <input type="file" id="set_csv_customers" accept=".csv,text/csv" />
                <button type="button" class="btn" id="settingsImportCsvCustomers">${escapeHtml(t("skaldImportRun"))}</button>
              </div></label>
            <label class="settings-field"><span>${escapeHtml(t("skaldImportArticles"))}</span>
              <div class="settings-file-row">
                <input type="file" id="set_csv_articles" accept=".csv,text/csv" />
                <button type="button" class="btn" id="settingsImportCsvArticles">${escapeHtml(t("skaldImportRun"))}</button>
              </div></label>
            <span class="archive-rules-status" id="settingsCsvStatus"></span>
          </div>
          <div class="drawer-actions settings-actions" id="settingsSkaldSaveRow">
            <button type="button" class="btn" id="settingsSaveSkaldBtn">${escapeHtml(t("settingsSave"))}</button>
            <span class="archive-rules-status" id="settingsSkaldSaveStatus"></span>
          </div>
        </div>
      </section>`;
    bindSettingsForm(series, existingRules);
    if (window.HeimdallI18n) HeimdallI18n.mountLocaleSelect(document.getElementById("localeSelect"));
  } catch (err) {
    drawerBody.innerHTML = `<p class="empty">${escapeHtml(err.message)}</p>`;
  }
}

function collectArchiveSettingsFromForm(existingRules) {
  return {
    auto_archive: !!document.getElementById("settingsAutoArchive")?.checked,
    auto_archive_every: document.getElementById("settingsAutoEvery")?.value?.trim() || "24h",
    archive_dir: document.getElementById("settingsArchiveDir")?.value?.trim() || "Archiv",
    // Rules stay in config / existing file — not edited in the UI anymore.
    archive_rules: Array.isArray(existingRules) ? existingRules : [],
  };
}

function bindCsvImportSettings() {
  const status = () => document.getElementById("settingsCsvStatus");
  const upload = async (inputId, path, label) => {
    const input = document.getElementById(inputId);
    const file = input?.files?.[0];
    if (!file) {
      if (status()) status().textContent = t("skaldCsvPickFile");
      return;
    }
    if (status()) status().textContent = t("skaldImporting");
    try {
      const body = new FormData();
      body.append("file", file);
      const res = await fetch(path, { method: "POST", body });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || res.statusText);
      const msg = t("skaldImportResult", {
        created: data.created || 0,
        updated: data.updated || 0,
        skipped: data.skipped || 0,
      });
      const errN = (data.errors || []).length;
      if (status()) status().textContent = errN ? `${label}: ${msg} · ${errN} ${t("skaldImportErrors")}` : `${label}: ${msg}`;
    } catch (err) {
      if (status()) status().textContent = err.message || String(err);
    }
  };
  document.getElementById("settingsImportCsvCustomers")?.addEventListener("click", () =>
    upload("set_csv_customers", "/api/skald/import/csv/customers", t("skaldImportCustomers"))
  );
  document.getElementById("settingsImportCsvArticles")?.addEventListener("click", () =>
    upload("set_csv_articles", "/api/skald/import/csv/articles", t("skaldImportArticles"))
  );
}

function bindSettingsForm(series, existingRules) {
  const showSkaldSub = (sub) => {
    const map = {
      seller: "skaldSubSeller",
      layout: "skaldSubLayout",
      numbers: "skaldSubNumbers",
      import: "skaldSubImport",
    };
    Object.entries(map).forEach(([key, id]) => {
      const el = document.getElementById(id);
      if (el) el.hidden = key !== sub;
    });
    document.querySelectorAll("[data-skald-sub]").forEach((b) => {
      const on = b.dataset.skaldSub === sub;
      b.classList.toggle("is-active", on);
      b.setAttribute("aria-pressed", on ? "true" : "false");
    });
  };
  document.querySelectorAll("[data-settings-tab]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const tab = btn.dataset.settingsTab;
      document.querySelectorAll("[data-settings-tab]").forEach((b) => {
        const on = b.dataset.settingsTab === tab;
        b.classList.toggle("is-active", on);
        b.setAttribute("aria-pressed", on ? "true" : "false");
      });
      const arch = document.getElementById("settingsTabArchive");
      const mail = document.getElementById("settingsTabMail");
      const sk = document.getElementById("settingsTabSkald");
      if (arch) arch.hidden = tab !== "archive";
      if (mail) mail.hidden = tab !== "mail";
      if (sk) sk.hidden = tab !== "skald";
    });
  });
  document.querySelectorAll("[data-skald-sub]").forEach((btn) => {
    btn.addEventListener("click", () => showSkaldSub(btn.dataset.skaldSub));
  });
  bindCsvImportSettings();
  document.getElementById("settingsSaveBtn")?.addEventListener("click", async () => {
    const btn = document.getElementById("settingsSaveBtn");
    const status = document.getElementById("settingsSaveStatus");
    const payload = collectArchiveSettingsFromForm(existingRules);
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
  const syncDefaultTaxSelect = () => {
    const ratesEl = document.getElementById("set_seller_tax_rates");
    const defEl = document.getElementById("set_seller_default_tax_rate");
    if (!ratesEl || !defEl) return;
    const cur = defEl.value || "19";
    let rates = ratesEl.value
      .split(/[,;|/]+/)
      .map((x) => x.trim())
      .filter(Boolean);
    if (!rates.length) rates = ["0", "7", "19"];
    if (cur && !rates.includes(cur)) rates.push(cur);
    rates.sort((a, b) => Number(a) - Number(b));
    defEl.innerHTML = rates
      .map((r) => `<option value="${escapeHtml(r)}" ${r === cur ? "selected" : ""}>${escapeHtml(r)} %</option>`)
      .join("");
  };
  document.getElementById("set_seller_tax_rates")?.addEventListener("change", syncDefaultTaxSelect);
  document.getElementById("set_seller_tax_rates")?.addEventListener("blur", syncDefaultTaxSelect);

  document.getElementById("settingsSaveSkaldBtn")?.addEventListener("click", async () => {
    const btn = document.getElementById("settingsSaveSkaldBtn");
    const status = document.getElementById("settingsSkaldSaveStatus");
    const sellerKeys = [
      "name", "street", "postal_code", "city", "country_code", "email", "phone",
      "contact_name", "website", "vat_id", "tax_number", "iban", "bic",
      "bank_name", "account_holder", "managing_director", "register_number",
      "logo_rel_path", "signature_rel_path",
      "closing_name", "intro_text", "payment_text", "footer_note",
    ];
    const sellerBody = { payment_means_code: "30", default_currency: "EUR", default_tax_rate: "19" };
    for (const k of sellerKeys) {
      const el = document.getElementById("set_seller_" + k);
      if (el) sellerBody[k] = el.value;
    }
    sellerBody.show_sender_line = !!document.getElementById("set_seller_show_sender_line")?.checked;
    sellerBody.show_logo = !!document.getElementById("set_seller_show_logo")?.checked;
    const taxRatesRaw = document.getElementById("set_seller_tax_rates")?.value || "0, 7, 19";
    sellerBody.tax_rates = taxRatesRaw.split(/[,;|/]+/).map((x) => x.trim()).filter(Boolean);
    sellerBody.default_tax_rate = document.getElementById("set_seller_default_tax_rate")?.value || "19";
    const outputDir = (document.getElementById("set_skald_output_dir")?.value || "Ausgangsrechnungen").trim();
    if (btn) {
      btn.disabled = true;
      btn.textContent = t("settingsSaving");
    }
    try {
      await fetchJSON("/api/skald/seller", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(sellerBody),
      });
      await fetchJSON("/api/skald/series", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          prefix: document.getElementById("set_series_prefix")?.value || "RE",
          pattern: document.getElementById("set_series_pattern")?.value || "{prefix}-{yyyy}-{####}",
          next_number: Number(document.getElementById("set_series_next")?.value || 1),
          year_reset: !!document.getElementById("set_series_year_reset")?.checked,
          last_year: (series && series.last_year) || 0,
          product: {
            prefix: document.getElementById("set_series_product_prefix")?.value || "ART",
            pattern: document.getElementById("set_series_product_pattern")?.value || "{prefix}-{####}",
            next_number: Number(document.getElementById("set_series_product_next")?.value || 1),
            year_reset: !!document.getElementById("set_series_product_year_reset")?.checked,
            last_year: (series && series.product && series.product.last_year) || 0,
          },
          service: {
            prefix: document.getElementById("set_series_service_prefix")?.value || "DL",
            pattern: document.getElementById("set_series_service_pattern")?.value || "{prefix}-{####}",
            next_number: Number(document.getElementById("set_series_service_next")?.value || 1),
            year_reset: !!document.getElementById("set_series_service_year_reset")?.checked,
            last_year: (series && series.service && series.service.last_year) || 0,
          },
        }),
      });
      await fetchJSON("/api/skald/settings", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ output_dir: outputDir || "Ausgangsrechnungen" }),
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
  document.getElementById("settingsSaveMailBtn")?.addEventListener("click", async () => {
    const btn = document.getElementById("settingsSaveMailBtn");
    const status = document.getElementById("settingsMailSaveStatus");
    const smtpPort = Number(document.getElementById("set_smtp_port")?.value || 587);
    if (btn) {
      btn.disabled = true;
      btn.textContent = t("settingsSaving");
    }
    try {
      await fetchJSON("/api/settings/smtp", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          host: (document.getElementById("set_smtp_host")?.value || "").trim(),
          port: smtpPort > 0 ? smtpPort : 587,
          user: (document.getElementById("set_smtp_user")?.value || "").trim(),
          password: document.getElementById("set_smtp_password")?.value || "",
          from: (document.getElementById("set_smtp_from")?.value || "").trim(),
          from_name: (document.getElementById("set_smtp_from_name")?.value || "").trim(),
        }),
      });
      if (window.HeimdallPost) {
        await fetchJSON("/api/post/settings", {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(HeimdallPost.collectSettings()),
        });
      }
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
  document.getElementById("imapAddMailbox")?.addEventListener("click", () => {
    const list = document.getElementById("imapMailboxList");
    if (!list || !window.HeimdallPost) return;
    const idx = list.querySelectorAll("[data-post-mailbox]").length;
    list.insertAdjacentHTML("beforeend", HeimdallPost.mailboxHTML({ tls: true, enabled: true, inbox: "INBOX", port: 993 }, idx));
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
let folderMode = "browse"; // recent = newest files; browse = one folder; columns = Miller columns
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
    if (s.folderMode === "browse" || s.folderMode === "columns" || s.folderMode === "recent") {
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
    // Legacy "Activity" (stream) → Folders + Latest mode
    let baseView =
      s.view === "folders" || s.view === "archive" || s.view === "skald" || s.view === "post"
        ? s.view
        : "folders";
    if (s.view === "stream") {
      baseView = "folders";
      folderMode = "recent";
    }
    let prev =
      s.previousView === "folders" ||
      s.previousView === "archive" ||
      s.previousView === "skald" ||
      s.previousView === "post"
        ? s.previousView
        : baseView;
    if (s.previousView === "stream") {
      prev = "folders";
      if (s.view !== "stream" && folderMode !== "recent" && folderMode !== "columns" && folderMode !== "browse") {
        folderMode = "recent";
      }
    }
    previousView = prev;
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
      return folderMode === "recent" ? t("copyRecent") : t("copyFolders");
    case "archive":
      return t("copyArchive");
    case "skald":
      return "";
    case "post":
      return t("copyPost");
    case "search":
      return t("copySearch");
    default:
      return t("copyFolders");
  }
}

function setViewCopy(view) {
  const el = document.getElementById("viewCopy");
  if (!el) return;
  const text = viewCopyFor(view);
  el.textContent = text;
  el.hidden = !text;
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

function createSearchHitRow(hit, opts = {}) {
  if (hit && hit.source === "skald") {
    return createSkaldSearchRow(hit, opts);
  }
  return createDocRow(hit, opts);
}

function skaldEntityLabel(entity) {
  const key = `skaldSearchEntity_${entity}`;
  const label = t(key);
  return label === key ? entity : label;
}

function createSkaldSearchRow(hit, { index = 0, streamed = false } = {}) {
  const row = document.createElement("article");
  row.className = "doc-row skald-search-row";
  if (streamed) row.classList.add("is-streamed");
  row.dataset.docId = hit.id;
  row.dataset.skaldEntity = hit.entity || "";
  row.dataset.skaldId = hit.entity_id || "";
  row.tabIndex = 0;
  if (!streamed) {
    row.style.animationDelay = `${Math.min(index, 12) * 30}ms`;
  }
  const title = hit.title || hit.file_name || hit.entity_id || "";
  const entityLabel = skaldEntityLabel(hit.entity);
  const badge = `<span class="badge">${escapeHtml(entityLabel)}</span>`;
  const matchBits = (hit.matches || [])
    .map((m) => matchLabel(m))
    .filter(Boolean);
  const matchLine =
    matchBits.length > 0
      ? `<p class="match-line">${t("matchHits", { bits: matchBits.map(escapeHtml).join(" · ") })}</p>`
      : "";
  const metaParts = [t("viewSkald"), entityLabel];
  if (hit.relative_path && hit.relative_path.includes("·")) {
    const rest = hit.relative_path.split("·").slice(1).join("·").trim();
    if (rest) metaParts.push(rest);
  }
  metaParts.push(fmtDate(hit.updated_at));
  row.innerHTML = `
    <div class="type-icon kind-skald" title="${escapeHtml(entityLabel)}">
      <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
        <path d="M7 3.5h7l3 3V20a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V4.5a1 1 0 0 1 1-1z" fill="none" stroke="currentColor" stroke-width="1.6"/>
        <path d="M14 3.5V7h3.5M8.5 12h7M8.5 15.5h7" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>
      </svg>
    </div>
    <div class="doc-main">
      <h3>${escapeHtml(title)}</h3>
      <p class="meta">${escapeHtml(metaParts.join(" · "))}</p>
      ${matchLine}
    </div>
    ${badge}
  `;
  const open = () => {
    setView("skald", { skaldEntity: hit.entity, skaldId: hit.entity_id });
  };
  row.addEventListener("click", open);
  row.addEventListener("keydown", (ev) => {
    if (ev.key === "Enter" || ev.key === " ") {
      ev.preventDefault();
      open();
    }
  });
  return row;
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

function syncSkaldChrome(visible) {
  if (window.HeimdallSkald) HeimdallSkald.syncChrome(visible);
  else {
    const chrome = document.getElementById("skaldChrome");
    if (chrome) chrome.hidden = !visible;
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
  if (folderMode === "recent") {
    crumbs.hidden = true;
    crumbs.innerHTML = "";
    return;
  }
  crumbs.hidden = false;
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

function setView(view, opts = {}) {
  if (view === "stream") {
    // Legacy nav target → folders / latest files
    folderMode = "recent";
    view = "folders";
  }
  if (view !== "folders" && view !== "archive" && view !== "skald" && view !== "post" && view !== "search") return;
  if (view !== "search" && currentView !== "search") {
    previousView = view;
  } else if (view !== "search") {
    previousView = view;
  }
  currentView = view;
  document.querySelectorAll(".view-nav [data-view]").forEach((btn) => {
    const active = btn.dataset.view === view;
    btn.classList.toggle("is-active", active);
    btn.setAttribute("aria-pressed", active ? "true" : "false");
  });
  const titles = {
    folders: t("viewFolders"),
    archive: t("viewArchive"),
    skald: t("viewSkald"),
    post: t("viewPost"),
    search: t("viewSearch"),
  };
  document.getElementById("viewTitle").textContent = titles[view] || t("viewFolders");
  setViewCopy(view);
  saveUIState();
  syncSearchScopeBtn();
  syncSkaldChrome(view === "skald");
  syncFolderChrome(view === "folders");
  if (view === "search") {
    runSearch(searchQuery, { force: true });
    return;
  }
  if (view === "skald") {
    if (window.HeimdallSkald) {
      if (opts.skaldEntity && opts.skaldId) {
        HeimdallSkald.openEntity(opts.skaldEntity, opts.skaldId);
      } else {
        HeimdallSkald.load();
      }
    }
    return;
  }
  if (view === "post") {
    if (window.HeimdallPost) HeimdallPost.load();
    return;
  }
  loadDocuments({ force: true });
}

function enterSearchView() {
  if (currentView !== "search") {
    if (currentView === "folders" || currentView === "archive" || currentView === "skald" || currentView === "post") {
      previousView = currentView;
    }
    currentView = "search";
    document.querySelectorAll(".view-nav [data-view]").forEach((btn) => {
      btn.classList.remove("is-active");
      btn.setAttribute("aria-pressed", "false");
    });
    document.getElementById("viewTitle").textContent = t("viewSearch");
    setViewCopy("search");
    document.getElementById("folderChrome").hidden = true;
    syncSkaldChrome(false);
    saveUIState();
  }
  syncSearchScopeBtn();
}

function leaveSearchView() {
  const back =
    previousView === "archive" || previousView === "skald" || previousView === "post" || previousView === "folders"
      ? previousView
      : "folders";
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
        createSearchHitRow(hit, {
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
    const row = createSearchHitRow(hit, {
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
  if (mode !== "browse" && mode !== "columns" && mode !== "recent") return;
  folderMode = mode;
  saveUIState();
  setViewCopy("folders");
  syncFolderChrome(currentView === "folders");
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
  if (folderMode === "recent") {
    renderStream(list, docs);
    return;
  }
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
  syncSkaldChrome(currentView === "skald");
  syncSearchScopeBtn();

  if (currentView === "skald") {
    if (window.HeimdallSkald) HeimdallSkald.load();
    return;
  }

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
  const folderBrowseOn = foldersOn && folderMode !== "recent";
  list.classList.toggle("is-folders", folderBrowseOn);
  list.classList.toggle("is-columns", foldersOn && folderMode === "columns");
  if (foldersOn) renderFolders(list, docs);
  else renderStream(list, docs); // archive (and any non-folder list view)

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
  if (currentView === "skald") {
    if (window.HeimdallSkald && !HeimdallSkald.isEditing()) HeimdallSkald.load();
    return;
  }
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

document.querySelectorAll(".view-nav [data-view]").forEach((btn) => {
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
document.querySelectorAll("#skaldChrome [data-skald-panel]").forEach((btn) => {
  btn.addEventListener("click", () => {
    if (window.HeimdallSkald) HeimdallSkald.setPanel(btn.dataset.skaldPanel);
  });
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
  if (drawerRoot.classList.contains("is-settings")) openSettings();
  else if (drawerRoot.classList.contains("is-help")) openHelp();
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
document.querySelectorAll(".view-nav [data-view]").forEach((btn) => {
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
    folders: t("viewFolders"),
    archive: t("viewArchive"),
    skald: t("viewSkald"),
    post: t("viewPost"),
    search: t("viewSearch"),
  };
  const titleView = currentView === "search" ? "search" : currentView;
  document.getElementById("viewTitle").textContent = titles[titleView] || t("viewFolders");
  setViewCopy(titleView);
  syncSkaldChrome(currentView === "skald");
  syncFolderChrome(currentView === "folders");
}
syncSearchScopeBtn();
renderTypeFilters();
saveUIState();

loadHealth();
if (currentView === "skald" && window.HeimdallSkald) HeimdallSkald.load();
else if (currentView === "post" && window.HeimdallPost) HeimdallPost.load();
else loadDocuments();
setInterval(() => {
  loadHealth();
  // Refresh document list faster while HUGINN is working so badges catch up.
  // Never poll-reload SKALD or Post — it wipes open forms/editors.
  if (analyzeBusy && currentView !== "skald" && currentView !== "post") loadDocuments();
}, 1000);
setInterval(() => {
  if (currentView !== "skald" && currentView !== "post") loadDocuments();
}, 8000);
