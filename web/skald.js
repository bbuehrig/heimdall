/* SKALD outbound invoicing UI — list + full-screen editor */
(function () {
  let panel = "invoices";
  let invoiceListFilter = "all"; // all | draft | open | overdue | paid | cancelled
  let skaldStatus = { enabled: true, smtp_configured: false };
  let customersCache = [];
  let articlesCache = [];
  let editorOpen = false;
  let editingId = null;
  let previewObjectUrl = null;

  function clearPreviewUrl() {
    if (previewObjectUrl) {
      URL.revokeObjectURL(previewObjectUrl);
      previewObjectUrl = null;
    }
  }

  function tearDownEditor() {
    if (!editorOpen && !document.getElementById("skaldEditor")?.innerHTML) return;
    editorOpen = false;
    editingId = null;
    clearPreviewUrl();
    document.body.classList.remove("skald-editing");
    const ed = document.getElementById("skaldEditor");
    if (ed) {
      const frame = document.getElementById("skaldPreviewFrame");
      if (frame) frame.src = "about:blank";
      ed.hidden = true;
      ed.innerHTML = "";
    }
    const list = document.getElementById("list");
    if (list) list.hidden = false;
  }

  async function api(path, opts = {}) {
    const res = await fetch(`/api/skald${path}`, {
      headers: { "Content-Type": "application/json", ...(opts.headers || {}) },
      ...opts,
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      throw new Error(body.error || res.statusText);
    }
    const ct = res.headers.get("content-type") || "";
    if (ct.includes("application/json")) return res.json();
    return res;
  }

  function t(key, vars) {
    return typeof window.t === "function" ? window.t(key, vars) : key;
  }
  function esc(s) {
    return String(s ?? "")
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;");
  }

  function NormalizeUnitClient(u) {
    const s = String(u || "").toLowerCase();
    if (["hur", "h", "std", "stunde", "stunden", "hour", "hours"].includes(s)) return "HUR";
    if (["c62", "st", "stk", "stück", "stueck", "pce", "piece"].includes(s)) return "C62";
    if (["day", "d", "tag", "tage"].includes(s)) return "DAY";
    if (["mon", "monat", "month"].includes(s)) return "MON";
    if (["ktm", "km"].includes(s)) return "KTM";
    if (["kgm", "kg", "kilogramm", "kilo"].includes(s)) return "KGM";
    if (["grm", "g", "gramm"].includes(s)) return "GRM";
    if (["tne", "t", "tonne", "tonnen"].includes(s)) return "TNE";
    if (["ltr", "l", "liter", "litre"].includes(s)) return "LTR";
    if (["mlt", "ml", "milliliter"].includes(s)) return "MLT";
    if (["mtr", "m", "meter"].includes(s)) return "MTR";
    if (["mtk", "m2", "m²", "qm"].includes(s)) return "MTK";
    return String(u || "HUR").toUpperCase();
  }

  // UNECE codes stored internally; labels are what users see.
  const UNIT_OPTIONS = [
    ["HUR", "Std."],
    ["C62", "Stk."],
    ["DAY", "Tag"],
    ["MON", "Monat"],
    ["KTM", "km"],
    ["KGM", "kg"],
    ["GRM", "g"],
    ["TNE", "t"],
    ["LTR", "l"],
    ["MLT", "ml"],
    ["MTR", "m"],
    ["MTK", "m²"],
  ];

  function unitLabel(code) {
    const c = NormalizeUnitClient(code);
    const hit = UNIT_OPTIONS.find(([x]) => x === c);
    return hit ? hit[1] : c || "—";
  }

  function unitOptionsHTML(selected, kind) {
    let opts = UNIT_OPTIONS;
    if (kind === "service") {
      opts = UNIT_OPTIONS.filter(([c]) => ["HUR", "DAY", "MON", "C62"].includes(c));
    } else if (kind === "product") {
      opts = UNIT_OPTIONS.filter(([c]) => c !== "HUR");
    }
    const sel = NormalizeUnitClient(selected || (kind === "service" ? "HUR" : "C62"));
    return opts
      .map(([code, label]) => `<option value="${code}" ${sel === code ? "selected" : ""}>${esc(label)}</option>`)
      .join("");
  }

  let taxRatesCache = ["0", "7", "19"];
  let defaultTaxRateCache = "19";

  async function ensureTaxRates() {
    try {
      const seller = await api("/seller");
      const rates = Array.isArray(seller.tax_rates) ? seller.tax_rates : [];
      taxRatesCache = rates.length ? rates.map(String) : ["0", "7", "19"];
      defaultTaxRateCache = String(seller.default_tax_rate || "19");
      if (!taxRatesCache.includes(defaultTaxRateCache)) {
        taxRatesCache = [...taxRatesCache, defaultTaxRateCache].sort((a, b) => Number(a) - Number(b));
      }
    } catch (_) {
      taxRatesCache = ["0", "7", "19"];
      defaultTaxRateCache = "19";
    }
    return taxRatesCache;
  }

  function taxOptionsHTML(selected) {
    const sel = String(selected ?? defaultTaxRateCache ?? "19");
    let rates = taxRatesCache.slice();
    if (sel && !rates.includes(sel)) rates = [...rates, sel].sort((a, b) => Number(a) - Number(b));
    return rates
      .map((r) => `<option value="${esc(r)}" ${String(r) === sel ? "selected" : ""}>${esc(r)} %</option>`)
      .join("");
  }

  function skaldViewActive() {
    return !!document.querySelector('.view-nav [data-view="skald"].is-active');
  }

  function syncChrome(visible) {
    if (!visible) {
      tearDownEditor();
    }
    const show = !!visible && skaldViewActive() && !editorOpen;
    const el = document.getElementById("skaldChrome");
    if (el) el.hidden = !show;
    if (show) {
      document.querySelectorAll("#skaldChrome [data-skald-panel]").forEach((btn) => {
        const on = btn.dataset.skaldPanel === panel;
        btn.classList.toggle("is-active", on);
        btn.setAttribute("aria-pressed", on ? "true" : "false");
      });
    }
  }

  function setPanel(p) {
    if (editorOpen) closeEditor();
    panel = p;
    syncChrome(skaldViewActive());
    load();
  }

  async function load() {
    if (editorOpen) return; // never wipe the editor via polling/reload
    stopTaskLiveTicker();
    const list = document.getElementById("list");
    if (!list) return;
    if (panel === "time") captureExpandedTimeGroups(list);
    list.hidden = false;
    list.innerHTML = `<p class="empty">${esc(t("loading"))}</p>`;
    try {
      skaldStatus = await api("/status");
      if (panel === "invoices") await renderInvoices(list);
      else if (panel === "time") await renderTime(list);
      else if (panel === "projects") await renderProjects(list);
      else if (panel === "customers") await renderCustomers(list);
      else await renderArticles(list);
    } catch (err) {
      list.innerHTML = `<p class="empty">${esc(err.message)}</p>`;
    }
  }

  function budgetBarHTML(p) {
    const pct = Math.max(0, Math.min(100, Number(p.used_pct) || 0));
    const over = (Number(p.used_pct) || 0) > 100;
    const hasBudget = p.budget_qty && String(p.budget_qty).trim() !== "" && Number(p.budget_qty) > 0;
    const invMeta =
      p.invoice_count > 0
        ? ` · ${esc(p.invoice_count)} ${esc(t("skaldBudgetInvoices"))}${
            p.billed_gross ? ` · ${esc(p.billed_gross)} EUR` : ""
          }`
        : "";
    if (!hasBudget) {
      return `<div class="meta">${esc(t("skaldNoBudget"))}${invMeta}</div>`;
    }
    return `
      <div class="skald-budget" title="${esc(t("skaldBudgetUsed"))}: ${esc(p.used_qty)} / ${esc(p.budget_qty)} ${esc(p.budget_label || "")}">
        <div class="skald-budget-track"><div class="skald-budget-fill ${over ? "is-over" : ""}" style="width:${Math.min(100, pct)}%"></div></div>
        <div class="skald-budget-meta">${esc(p.used_qty)} / ${esc(p.budget_qty)} ${esc(p.budget_label || "")}
          · ${esc(t("skaldBudgetLeft"))}: <strong>${esc(p.remaining_qty)}</strong>${invMeta}</div>
      </div>`;
  }

  function parseMoney(s) {
    if (s == null || s === "") return 0;
    const n = Number(String(s).replace(/\s/g, "").replace(",", "."));
    return Number.isFinite(n) ? n : 0;
  }

  function fmtMoneyDE(amount, currency) {
    const n = typeof amount === "number" ? amount : parseMoney(amount);
    const [whole, frac] = n.toFixed(2).split(".");
    const withSep = whole.replace(/\B(?=(\d{3})+(?!\d))/g, ".") + "," + frac;
    return currency ? `${withSep} ${currency}` : withSep;
  }

  function invoiceOpenAmount(inv) {
    if (inv.status === "paid" || inv.status === "cancelled") return 0;
    const gross = parseMoney(inv.totals?.gross);
    const paid = parseMoney(inv.paid_amount);
    return Math.max(0, Math.round((gross - paid) * 100) / 100);
  }

  const DEFAULT_PAYMENT_TERMS_DAYS = 7;

  function addDaysISO(iso, days) {
    const m = String(iso || "").match(/^(\d{4})-(\d{2})-(\d{2})/);
    if (!m) return "";
    const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
    if (Number.isNaN(d.getTime())) return "";
    d.setDate(d.getDate() + Number(days || 0));
    const pad = (n) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  }

  function daysBetweenISO(from, to) {
    const a = String(from || "").match(/^(\d{4})-(\d{2})-(\d{2})/);
    const b = String(to || "").match(/^(\d{4})-(\d{2})-(\d{2})/);
    if (!a || !b) return 0;
    const da = Date.UTC(Number(a[1]), Number(a[2]) - 1, Number(a[3]));
    const db = Date.UTC(Number(b[1]), Number(b[2]) - 1, Number(b[3]));
    const days = Math.round((db - da) / 86400000);
    return days > 0 ? days : 0;
  }

  function resolvePaymentTermsDays(customerId, projectId, projectsList) {
    const proj = (projectsList || []).find((x) => x.id === projectId);
    if (Number(proj?.payment_terms_days) > 0) return Number(proj.payment_terms_days);
    const cust = customersCache.find((x) => x.id === customerId);
    if (Number(cust?.payment_terms_days) > 0) return Number(cust.payment_terms_days);
    return DEFAULT_PAYMENT_TERMS_DAYS;
  }

  function invoiceTermsDays(inv, projectsList, readonly) {
    if (Number(inv.payment_terms_days) > 0) return Number(inv.payment_terms_days);
    const due = inv.due_date || (readonly ? inv.issue_date : "");
    if (due && inv.issue_date) return daysBetweenISO(inv.issue_date, due);
    if (readonly) return 0;
    return resolvePaymentTermsDays(inv.customer_id, inv.project_id, projectsList);
  }

  function paymentTermsFieldHTML(inputId, days, opts = {}) {
    const optional = !!opts.optional;
    const n = Number(days);
    const val = n > 0 ? String(n) : "";
    const chips = [7, 14, 30]
      .map(
        (d) =>
          `<button type="button" class="skald-terms-chip${n === d ? " is-active" : ""}" data-terms-for="${esc(inputId)}" data-days="${d}" ${opts.disabled ? "disabled" : ""}>${d}</button>`
      )
      .join("");
    return `<label class="skald-field skald-terms-field"><span>${esc(t("skaldPaymentDays"))}</span>
      <div class="skald-terms">
        ${chips}
        <input id="${esc(inputId)}" type="number" min="0" step="1" value="${esc(val)}" placeholder="${esc(opts.placeholder || "")}" ${opts.disabled ? "disabled" : ""} />
      </div>
      ${opts.hint ? `<span class="meta">${esc(opts.hint)}</span>` : optional ? `<span class="meta">${esc(t("skaldPaymentDaysOptional"))}</span>` : ""}
    </label>`;
  }

  function bindPaymentTermsChips(root) {
    (root || document).querySelectorAll(".skald-terms-chip").forEach((btn) => {
      btn.addEventListener("click", () => {
        const input = document.getElementById(btn.dataset.termsFor);
        if (!input || input.disabled) return;
        input.value = btn.dataset.days || "";
        input.dispatchEvent(new Event("input", { bubbles: true }));
        input.dispatchEvent(new Event("change", { bubbles: true }));
      });
    });
  }

  function invoiceDueDate(inv) {
    if (inv.due_date) return inv.due_date;
    // Frozen PDFs treat a missing due date as the issue date.
    return inv.issue_date || "";
  }

  function invoiceIsOverdue(inv) {
    const dueDate = invoiceDueDate(inv);
    if (!dueDate) return false;
    if (inv.status === "paid" || inv.status === "cancelled" || inv.status === "draft") return false;
    if (invoiceOpenAmount(inv) <= 0) return false;
    const due = new Date(`${dueDate}T23:59:59`);
    if (Number.isNaN(due.getTime())) return false;
    return due < new Date();
  }

  const dunningStages = ["reminder", "first", "second"];

  function invoiceIsStorno(inv) {
    return !!(inv?.credit_of || (inv?.number || "").toUpperCase().endsWith("-S"));
  }

  function invoiceDunningNotices(inv) {
    return Array.isArray(inv?.dunning) ? inv.dunning : [];
  }

  function invoiceLastDunningStage(inv) {
    const notices = invoiceDunningNotices(inv);
    return notices.length ? notices[notices.length - 1].stage : "";
  }

  function invoiceNextDunningStage(inv) {
    if (!invoiceIsOverdue(inv) || invoiceIsStorno(inv)) return "";
    const have = new Set(invoiceDunningNotices(inv).map((n) => n.stage));
    return dunningStages.find((stage) => !have.has(stage)) || "";
  }

  function dunningStageLabel(stage) {
    return t("skaldDunningStage_" + stage) || stage;
  }

  function invoiceDunningCreateHTML(inv) {
    const next = invoiceNextDunningStage(inv);
    return next
      ? `<button type="button" class="btn" id="skaldDunning" data-stage="${esc(next)}">${esc(dunningStageLabel(next))}</button>`
      : "";
  }

  function editorActionGroupHTML(label, buttonsHTML) {
    const buttons = String(buttonsHTML || "").trim();
    if (!buttons) return "";
    return `<div class="skald-editor-group">
      <span class="skald-editor-group-label">${esc(label)}</span>
      <div class="skald-editor-group-btns">${buttons}</div>
    </div>`;
  }

  function invoiceEditorActionsHTML(inv, readonly) {
    if (!readonly) {
      return editorActionGroupHTML(
        t("skaldActionGroupEdit"),
        `<button type="button" class="btn" id="skaldSaveDraft">${esc(t("skaldSaveDraft"))}</button>
         <button type="button" class="btn" id="skaldPreview">${esc(t("skaldPreviewPdf"))}</button>
         <button type="button" class="btn btn-primary" id="skaldApprove">${esc(t("skaldApprove"))}</button>
         <button type="button" class="btn btn-danger" id="skaldDeleteDraft">${esc(t("skaldDelete"))}</button>`
      );
    }
    const documentBtns = `${
      inv.artifacts?.pdf
        ? `<button type="button" class="btn" id="skaldRevealPdf">${esc(revealPdfLabel())}</button>`
        : ""
    }
      <a class="btn" href="/api/skald/invoices/${esc(inv.id)}/download/pdf" target="_blank">${esc(t("skaldDownloadPdf"))}</a>
      ${
        inv.artifacts?.xml
          ? `<a class="btn" href="/api/skald/invoices/${esc(inv.id)}/download/xml" target="_blank">${esc(t("skaldDownloadXml"))}</a>`
          : ""
      }`;
    const sendBtns =
      inv.artifacts?.pdf && inv.status !== "cancelled" && invoiceAllowsEmail(inv)
        ? `<button type="button" class="btn" id="skaldSendEmail">${esc(t("skaldSendEmail"))}</button>`
        : "";
    const canSettle = inv.status !== "cancelled" && !invoiceIsStorno(inv);
    const paymentBtns =
      canSettle && inv.status !== "paid"
        ? `<button type="button" class="btn" id="skaldMarkPaid">${esc(t("skaldMarkPaid"))}</button>`
        : "";
    const dunningBtns = canSettle ? invoiceDunningCreateHTML(inv) : "";
    const canReplace = inv.status === "cancelled" && !invoiceIsStorno(inv);
    const correctBtns = canSettle
      ? `<button type="button" class="btn" id="skaldCredit">${esc(t("skaldCreditNote"))}</button>`
      : canReplace
        ? `<button type="button" class="btn" id="skaldReplace">${esc(t("skaldReplacement"))}</button>`
        : "";
    const flow = [
      editorActionGroupHTML(t("skaldActionGroupSend"), sendBtns),
      editorActionGroupHTML(t("skaldActionGroupPayment"), paymentBtns),
      editorActionGroupHTML(t("skaldActionGroupDunning"), dunningBtns),
      editorActionGroupHTML(t("skaldActionGroupCorrect"), correctBtns),
    ].join("");
    return `${editorActionGroupHTML(t("skaldActionGroupDocument"), documentBtns)}${
      flow ? `<div class="skald-editor-actions-flow">${flow}</div>` : ""
    }`;
  }

  function invoiceDunningListHTML(inv) {
    const notices = invoiceDunningNotices(inv);
    if (!notices.length) return "";
    const rows = notices
      .map((n) => {
        const due = n.due_date ? ` · ${esc(t("skaldDueDate"))} ${esc(fmtISODate(n.due_date))}` : "";
        return `<li>
          <a href="/api/skald/invoices/${esc(inv.id)}/dunning/${esc(n.stage)}/download" target="_blank">${esc(dunningStageLabel(n.stage))}</a>
          <span class="meta">${esc(fmtISODate(n.issue_date))}${due}</span>
        </li>`;
      })
      .join("");
    return `<div class="skald-dunning-list">
      <h3>${esc(t("skaldDunningHeading"))}</h3>
      <ul>${rows}</ul>
    </div>`;
  }

  function invoiceDocStatus(inv) {
    const key = ["draft", "approved", "sent", "paid", "cancelled"].includes(inv.status)
      ? inv.status
      : "approved";
    return {
      key,
      label: t("skaldStatus_" + key) || key,
      short: t("skaldStatusShort_" + key) || t("skaldStatus_" + key) || key,
      cls: "skald-inv-st-" + key,
    };
  }

  function invoicePaymentMeta(inv) {
    const currency = inv.currency || "EUR";
    const open = invoiceOpenAmount(inv);
    if (inv.status === "cancelled") {
      return { text: "—", cls: "is-muted" };
    }
    if (inv.status === "draft") {
      return { text: "—", cls: "is-muted" };
    }
    if (inv.status === "paid" || open <= 0) {
      return { text: t("skaldPaymentPaid"), cls: "is-paid" };
    }
    const paid = parseMoney(inv.paid_amount);
    if (paid > 0) {
      return {
        text: t("skaldPaymentPartial", { open: fmtMoneyDE(open, currency), paid: fmtMoneyDE(paid, currency) }),
        cls: "is-open",
      };
    }
    return { text: t("skaldPaymentOpen", { amount: fmtMoneyDE(open, currency) }), cls: "is-open" };
  }

  function invoiceIsOpen(inv) {
    if (inv.status === "draft" || inv.status === "cancelled" || inv.status === "paid") return false;
    return invoiceOpenAmount(inv) > 0;
  }

  function fmtISODate(iso) {
    const m = String(iso || "").match(/^(\d{4})-(\d{2})-(\d{2})/);
    return m ? `${m[3]}.${m[2]}.${m[1]}` : "—";
  }

  function invoiceDaysFromDue(inv) {
    const dueDate = invoiceDueDate(inv);
    if (!dueDate) return null;
    const due = new Date(`${dueDate}T00:00:00`);
    if (Number.isNaN(due.getTime())) return null;
    const today = new Date();
    today.setHours(0, 0, 0, 0);
    return Math.round((today.getTime() - due.getTime()) / 86400000);
  }

  function invoiceDueMeta(inv) {
    const dueDate = invoiceDueDate(inv);
    if (!dueDate || inv.status === "draft") {
      return { date: dueDate ? fmtISODate(dueDate) : "—", extra: "", cls: "is-muted" };
    }
    const date = fmtISODate(dueDate);
    if (inv.status === "paid" || inv.status === "cancelled" || invoiceOpenAmount(inv) <= 0) {
      return { date, extra: "", cls: "is-muted" };
    }
    const days = invoiceDaysFromDue(inv);
    if (days == null) return { date, extra: "", cls: "" };
    if (days > 0) {
      return {
        date,
        extra: days === 1 ? t("skaldOverdueDaysOne") : t("skaldOverdueDays", { n: days }),
        cls: "is-overdue",
      };
    }
    if (days === 0) return { date, extra: t("skaldDueToday"), cls: "is-due-today" };
    const left = Math.abs(days);
    return {
      date,
      extra: left === 1 ? t("skaldDueInDaysOne") : t("skaldDueInDays", { n: left }),
      cls: "is-open",
    };
  }

  function sortInvoicesForWorklist(invoices, filter) {
    const list = invoices.slice();
    if (filter !== "open" && filter !== "overdue") return list;
    list.sort((a, b) => {
      const da = invoiceDueDate(a) || "9999-99-99";
      const db = invoiceDueDate(b) || "9999-99-99";
      if (da !== db) return da.localeCompare(db);
      return String(a.number || "").localeCompare(String(b.number || ""), undefined, { numeric: true });
    });
    return list;
  }

  function invoiceMatchesListFilter(inv, filter) {
    switch (filter) {
      case "draft":
        return inv.status === "draft";
      case "open":
        return invoiceIsOpen(inv);
      case "overdue":
        return invoiceIsOverdue(inv);
      case "paid":
        return inv.status === "paid" || (inv.status !== "draft" && inv.status !== "cancelled" && invoiceOpenAmount(inv) <= 0);
      case "cancelled":
        return inv.status === "cancelled";
      default:
        return true;
    }
  }

  function invoiceStatusIconsHTML(inv) {
    const doc = invoiceDocStatus(inv);
    const overdue = invoiceIsOverdue(inv);
    const bits = [
      `<span class="skald-inv-st ${doc.cls}" title="${esc(doc.label)}" aria-label="${esc(doc.label)}">
        <span class="skald-inv-st-icon" aria-hidden="true">${iconInvoiceStatus(doc.key)}</span>
        <span class="skald-inv-st-label">${esc(doc.short)}</span>
      </span>`,
    ];
    if (overdue) {
      const label = t("skaldOverdue");
      bits.push(
        `<span class="skald-inv-st skald-inv-st-overdue" title="${esc(label)}" aria-label="${esc(label)}">
          <span class="skald-inv-st-icon" aria-hidden="true">${iconOverdue()}</span>
          <span class="skald-inv-st-label">${esc(t("skaldOverdueShort") || label)}</span>
        </span>`
      );
    }
    return `<div class="skald-inv-status">${bits.join("")}</div>`;
  }

  async function renderInvoices(list) {
    const [invoices, customers, projects] = await Promise.all([
      api("/invoices"),
      api("/customers"),
      api("/projects").catch(() => []),
    ]);
    customersCache = customers || [];
    const projectsList = projects || [];
    const custName = (id) => customersCache.find((x) => x.id === id)?.name || id;
    const projName = (id) => projectsList.find((x) => x.id === id)?.name || "";
    const overdueInvoices = invoices.filter(invoiceIsOverdue);
    const overdueOpen = overdueInvoices.reduce((sum, inv) => sum + invoiceOpenAmount(inv), 0);
    const overdueCurrency = overdueInvoices[0]?.currency || "EUR";
    const filterBtn = (value, label) =>
      `<button type="button" class="skald-filter-btn${invoiceListFilter === value ? " is-active" : ""}" data-inv-filter="${value}" aria-pressed="${invoiceListFilter === value ? "true" : "false"}">${esc(label)}</button>`;
    const overdueLabel =
      overdueInvoices.length > 0 ? `${t("skaldOverdue")} (${overdueInvoices.length})` : t("skaldOverdue");
    const head = `
      <div class="skald-toolbar skald-inv-toolbar">
        <button type="button" class="btn btn-primary" id="skaldNewInvoice">${esc(t("skaldNewInvoice"))}</button>
        <div class="skald-filter-btns" role="group" aria-label="${esc(t("skaldInvFilterLabel"))}">
          ${filterBtn("all", t("skaldFilterAll"))}
          ${filterBtn("draft", t("skaldStatus_draft"))}
          ${filterBtn("open", t("skaldFilterOpen"))}
          ${filterBtn("overdue", overdueLabel)}
          ${filterBtn("paid", t("skaldStatus_paid"))}
          ${filterBtn("cancelled", t("skaldStatus_cancelled"))}
        </div>
      </div>`;
    const overdueBanner =
      overdueInvoices.length && invoiceListFilter !== "overdue"
        ? `<div class="skald-inv-overdue-bar" role="status">
            <span>${esc(
              overdueInvoices.length === 1
                ? t("skaldOverdueBannerOne", {
                    amount: fmtMoneyDE(overdueOpen, overdueCurrency),
                  })
                : t("skaldOverdueBanner", {
                    n: overdueInvoices.length,
                    amount: fmtMoneyDE(overdueOpen, overdueCurrency),
                  })
            )}</span>
            <button type="button" class="btn" data-inv-filter="overdue">${esc(t("skaldOverdueShow"))}</button>
          </div>`
        : "";
    if (!invoices.length) {
      list.innerHTML = head + `<p class="empty">${esc(t("skaldEmptyInvoices"))}</p>`;
    } else {
      const visible = sortInvoicesForWorklist(
        invoices.filter((inv) => invoiceMatchesListFilter(inv, invoiceListFilter)),
        invoiceListFilter
      );
      if (!visible.length) {
        list.innerHTML = head + overdueBanner + `<p class="empty">${esc(t("skaldEmptyInvoicesFilter"))}</p>`;
      } else {
        const rows = visible
          .map((inv) => {
            const number = inv.number || t("skaldDraft");
            const project = inv.project_id ? projName(inv.project_id) : "";
            const gross = fmtMoneyDE(inv.totals?.gross || 0, inv.currency || "EUR");
            const pay = invoicePaymentMeta(inv);
            const due = invoiceDueMeta(inv);
            const isDraft = inv.status === "draft";
            return `<article class="skald-inv-row${invoiceIsOverdue(inv) ? " is-overdue" : ""}" data-skald-invoice="${esc(inv.id)}" tabindex="0" role="button">
            <div class="skald-inv-num">${esc(number)}</div>
            <div class="skald-inv-party">
              <span class="skald-inv-customer">${esc(custName(inv.customer_id))}</span>
              ${project ? `<span class="skald-inv-project">${esc(project)}</span>` : ""}
            </div>
            <div class="skald-inv-gross">${esc(gross)}</div>
            <div class="skald-inv-pay ${pay.cls}">
              <span>${esc(pay.text)}</span>
            </div>
            <div class="skald-inv-due ${due.cls}">
              <span>${esc(due.date)}</span>
              ${due.extra ? `<span class="skald-inv-due-extra">${esc(due.extra)}</span>` : ""}
              ${
                invoiceLastDunningStage(inv)
                  ? `<span class="skald-inv-due-extra">${esc(dunningStageLabel(invoiceLastDunningStage(inv)))}</span>`
                  : ""
              }
            </div>
            ${invoiceStatusIconsHTML(inv)}
            <div class="skald-row-actions skald-inv-actions">
              ${rowOpenBtn(inv.id, isDraft)}
            </div>
          </article>`;
          })
          .join("");
        list.innerHTML =
          head +
          overdueBanner +
          `<div class="skald-inv-table">
          <div class="skald-inv-head" aria-hidden="true">
            <span>${esc(t("skaldColNumber"))}</span>
            <span>${esc(t("skaldColCustomer"))}</span>
            <span>${esc(t("skaldColAmount"))}</span>
            <span>${esc(t("skaldColPayment"))}</span>
            <span>${esc(t("skaldColDue"))}</span>
            <span>${esc(t("skaldColStatus"))}</span>
            <span></span>
          </div>
          ${rows}
        </div>`;
      }
    }
    document.getElementById("skaldNewInvoice")?.addEventListener("click", () =>
      startNewInvoice(customersCache, projectsList)
    );
    list.querySelectorAll("[data-inv-filter]").forEach((btn) => {
      btn.addEventListener("click", () => {
        invoiceListFilter = btn.dataset.invFilter || "all";
        load();
      });
    });
    const openInv = (id) => {
      if (id) openInvoice(id);
    };
    list.querySelectorAll(".skald-inv-row").forEach((row) => {
      row.addEventListener("click", (e) => {
        if (e.target.closest("button")) return;
        openInv(row.dataset.skaldInvoice);
      });
      row.addEventListener("keydown", (e) => {
        if (e.key === "Enter" || e.key === " ") {
          if (e.target.closest("button")) return;
          e.preventDefault();
          openInv(row.dataset.skaldInvoice);
        }
      });
    });
    list.querySelectorAll(".skald-open").forEach((btn) => {
      btn.addEventListener("click", (e) => {
        e.stopPropagation();
        openInv(btn.dataset.id);
      });
    });
  }

  function closeEditor() {
    tearDownEditor();
    syncChrome(skaldViewActive());
    if (skaldViewActive()) load();
  }

  function startNewInvoice(customers, projectsList) {
    const drawerRoot = document.getElementById("drawerRoot");
    document.getElementById("drawerTitle").textContent = t("skaldNewInvoice");
    document.getElementById("drawerBody").innerHTML = `
      <div class="skald-editor">
        <label class="skald-field"><span>${esc(t("skaldProjectOptional"))}</span>
          <select id="skaldNewProject">
            <option value="">${esc(t("skaldNoProject"))}</option>
            ${(projectsList || [])
              .map(
                (p) =>
                  `<option value="${esc(p.id)}">${esc(p.name)} — ${esc(p.customer_name || customers.find((c) => c.id === p.customer_id)?.name || "")}</option>`
              )
              .join("")}
          </select>
        </label>
        <label class="skald-field"><span>${esc(t("skaldCustomer"))}</span>
          <select id="skaldNewCustomer">
            <option value="">${esc(t("skaldPickCustomer"))}</option>
            ${(customers || [])
              .map((c) => `<option value="${esc(c.id)}">${esc(c.name)}${c.number ? " (" + esc(c.number) + ")" : ""}</option>`)
              .join("")}
          </select>
        </label>
        <p class="meta" id="skaldNewInvHint">${esc(t("skaldPickCustomerOrProject"))}</p>
        <div class="drawer-actions">
          <button type="button" class="btn btn-primary" id="skaldNewInvCreate">${esc(t("skaldCreateInvoice"))}</button>
        </div>
        <span id="skaldNewInvStatus" class="meta"></span>
      </div>`;
    drawerRoot.classList.add("is-open");
    drawerRoot.setAttribute("aria-hidden", "false");
    const projSel = document.getElementById("skaldNewProject");
    const custSel = document.getElementById("skaldNewCustomer");
    projSel?.addEventListener("change", () => {
      const p = (projectsList || []).find((x) => x.id === projSel.value);
      if (p && custSel) {
        custSel.value = p.customer_id;
        custSel.disabled = true;
      } else if (custSel) {
        custSel.disabled = false;
      }
    });
    document.getElementById("skaldNewInvCreate")?.addEventListener("click", async () => {
      const pid = projSel?.value || "";
      const cid = custSel?.value || "";
      if (!pid && !cid) {
        document.getElementById("skaldNewInvStatus").textContent = t("skaldPickCustomerOrProject");
        return;
      }
      try {
        document.getElementById("skaldNewInvStatus").textContent = t("skaldCreating");
        const inv = await api("/invoices", {
          method: "POST",
          body: JSON.stringify({ customer_id: cid, project_id: pid }),
        });
        document.getElementById("closeDrawer")?.click();
        openInvoice(inv.id);
      } catch (err) {
        document.getElementById("skaldNewInvStatus").textContent = err.message;
      }
    });
  }

  async function openInvoice(id) {
    editingId = id;
    editorOpen = true;
    const list = document.getElementById("list");
    const ed = document.getElementById("skaldEditor");
    if (list) list.hidden = true;
    syncChrome(false);
    document.body.classList.add("skald-editing");
    ed.hidden = false;
    ed.innerHTML = `<p class="empty">${esc(t("loading"))}</p>`;

    const inv = await api(`/invoices/${id}`);
    skaldStatus = await api("/status").catch(() => skaldStatus);
    customersCache = await api("/customers");
    articlesCache = await api("/articles");
    await ensureTaxRates();
    const projectsList = await api("/projects").catch(() => []);
    let projectBudget = null;
    if (inv.project_id) {
      projectBudget = projectsList.find((p) => p.id === inv.project_id) || null;
      try {
        projectBudget = await api(`/projects/${inv.project_id}`);
      } catch (_) {}
    }
    const readonly = inv.immutable || inv.status !== "draft";

    const lineRows = (inv.lines || [])
      .map(
        (l, i) => `
      <tr class="skald-line" data-i="${i}" data-article-id="${esc(l.article_id || "")}" data-time-entry-ids="${esc((l.time_entry_ids || []).join(","))}">
        <td><input class="skald-l-desc" ${readonly ? "disabled" : ""} value="${esc(l.description || "")}" /></td>
        <td><input class="skald-l-qty" ${readonly ? "disabled" : ""} value="${esc(l.quantity || "1")}" /></td>
        <td><select class="skald-l-unit" ${readonly ? "disabled" : ""}>${unitOptionsHTML(l.unit || "HUR")}</select></td>
        <td><input class="skald-l-price" ${readonly ? "disabled" : ""} value="${esc(l.unit_price || "0")}" /></td>
        <td><select class="skald-l-tax" ${readonly ? "disabled" : ""}>${taxOptionsHTML(l.tax_rate || defaultTaxRateCache)}</select></td>
        <td>${readonly ? "" : `<button type="button" class="icon-btn skald-icon-btn skald-l-del" aria-label="${esc(t("skaldDelete"))}" title="${esc(t("skaldDelete"))}">${iconTrash()}</button>`}</td>
      </tr>`
      )
      .join("");

    ed.innerHTML = `
      <div class="skald-editor-bar">
        <div class="skald-editor-bar-head">
          <button type="button" class="icon-btn" id="skaldEditorBack" aria-label="${esc(t("skaldBack"))}" title="${esc(t("skaldBack"))}">${iconBack()}</button>
          <h2 class="skald-editor-title">${esc(inv.number || t("skaldDraft"))}</h2>
          <span class="badge">${esc(t("skaldStatus_" + inv.status) || inv.status)}</span>
          <span class="skald-editor-spacer"></span>
          <span class="meta" id="skaldEditorStatus"></span>
        </div>
        <div class="skald-editor-actions">${invoiceEditorActionsHTML(inv, readonly)}</div>
      </div>
      <div class="skald-editor-body">
        <div class="skald-editor-main">
          <details class="skald-inv-details"${readonly ? "" : " open"}>
            <summary>${esc(t("skaldInvoiceDetails"))}</summary>
            <div class="skald-inv-details-body">
              <div class="skald-grid skald-grid-2">
                <label class="skald-field"><span>${esc(t("skaldProjectOptional"))}</span>
                  <select id="skaldInvProject" ${readonly ? "disabled" : ""}>
                    <option value="">${esc(t("skaldNoProject"))}</option>
                    ${projectsList
                      .map(
                        (p) =>
                          `<option value="${esc(p.id)}" ${p.id === inv.project_id ? "selected" : ""}>${esc(p.name)} — ${esc(p.customer_name || "")}</option>`
                      )
                      .join("")}
                  </select>
                </label>
                <label class="skald-field"><span>${esc(t("skaldCustomer"))}</span>
                  <select id="skaldInvCustomer" ${readonly || inv.project_id ? "disabled" : ""}>
                    ${customersCache.map((c) => `<option value="${esc(c.id)}" ${c.id === inv.customer_id ? "selected" : ""}>${esc(c.name)}${c.number ? " (" + esc(c.number) + ")" : ""}</option>`).join("")}
                  </select>
                </label>
              </div>
              ${projectBudget ? `<div class="skald-project-budget-panel">${budgetBarHTML(projectBudget)}</div>` : ""}
              ${
                inv.credit_of || inv.replaces || (inv.kind && inv.kind !== "Rechnung")
                  ? `<p class="meta">${esc(
                      inv.replaces
                        ? t("skaldReplacementOf")
                        : inv.kind || t("skaldCreditNote")
                    )}${inv.note ? " — " + esc(inv.note.split("\n")[0]) : ""}</p>`
                  : ""
              }
              <label class="skald-field"><span>${esc(t("skaldSubject"))}</span>
                <input id="skaldSubject" ${readonly ? "disabled" : ""} value="${esc(inv.subject || "")}" /></label>
              ${paymentTermsFieldHTML("skaldTerms", invoiceTermsDays(inv, projectsList, readonly), {
                disabled: readonly,
                hint: t("skaldPaymentDaysInvoiceHint"),
              })}
              <div class="skald-grid skald-grid-4">
                <label class="skald-field"><span>${esc(t("skaldIssueDate"))}</span><input id="skaldIssue" type="date" ${readonly ? "disabled" : ""} value="${esc(inv.issue_date || "")}" /></label>
                <label class="skald-field"><span>${esc(t("skaldDueDate"))}</span><input id="skaldDue" type="date" ${readonly ? "disabled" : ""} value="${esc(
                  inv.due_date ||
                    (readonly ? inv.issue_date : addDaysISO(inv.issue_date, invoiceTermsDays(inv, projectsList, readonly))) ||
                    ""
                )}" /></label>
                <label class="skald-field"><span>${esc(t("skaldPeriodStart"))}</span><input id="skaldPeriodStart" type="date" ${readonly ? "disabled" : ""} value="${esc(inv.period_start || "")}" /></label>
                <label class="skald-field"><span>${esc(t("skaldPeriodEnd"))}</span><input id="skaldPeriodEnd" type="date" ${readonly ? "disabled" : ""} value="${esc(inv.period_end || "")}" /></label>
              </div>
              <label class="skald-field"><span>${esc(t("skaldGreeting"))}</span>
                <input id="skaldGreeting" ${readonly ? "disabled" : ""} value="${esc(inv.greeting || "")}" placeholder="${esc(t("skaldGreetingPlaceholder"))}" /></label>
              <label class="skald-field"><span>${esc(t("skaldNote"))}</span>
                <textarea id="skaldNote" rows="2" ${readonly ? "disabled" : ""}>${esc(inv.note || "")}</textarea></label>
              <label class="skald-check skald-send-flag">
                <input type="checkbox" id="skaldSendEmailFlag" ${invoiceSendFlagChecked(inv) ? "checked" : ""} ${readonly ? "disabled" : ""} />
                <span>${esc(t("skaldSendEmailFlag"))}</span>
              </label>
              <p class="meta">${esc(t("skaldSendEmailFlagHint"))}</p>
              ${
                inv.kind || inv.skonto || inv.paid_amount || inv.paid_date || inv.reminder_date || inv.service_ref || inv.customer_country
                  ? `<div class="skald-grid skald-grid-4 skald-import-meta">
                ${inv.kind ? `<label class="skald-field"><span>${esc(t("skaldInvKind"))}</span><input disabled value="${esc(inv.kind)}" /></label>` : ""}
                ${inv.skonto ? `<label class="skald-field"><span>${esc(t("skaldInvSkonto"))}</span><input disabled value="${esc(inv.skonto)}" /></label>` : ""}
                ${inv.paid_amount ? `<label class="skald-field"><span>${esc(t("skaldInvPaidAmount"))}</span><input disabled value="${esc(inv.paid_amount)}" /></label>` : ""}
                ${inv.paid_date ? `<label class="skald-field"><span>${esc(t("skaldInvPaidDate"))}</span><input disabled value="${esc(inv.paid_date)}" /></label>` : ""}
                ${inv.reminder_date ? `<label class="skald-field"><span>${esc(t("skaldInvReminderDate"))}</span><input disabled value="${esc(inv.reminder_date)}" /></label>` : ""}
                ${inv.customer_country ? `<label class="skald-field"><span>${esc(t("skaldInvCustomerCountry"))}</span><input disabled value="${esc(inv.customer_country)}" /></label>` : ""}
                ${inv.service_ref ? `<label class="skald-field" style="grid-column:1/-1"><span>${esc(t("skaldInvServiceRef"))}</span><input disabled value="${esc(inv.service_ref)}" /></label>` : ""}
              </div>`
                  : ""
              }
              <h3>${esc(t("skaldLines"))}</h3>
              <table class="skald-lines-table">
                <thead><tr>
                  <th>${esc(t("skaldDescription"))}</th>
                  <th>${esc(t("skaldQty"))}</th>
                  <th>${esc(t("skaldUnit"))}</th>
                  <th>${esc(t("skaldPrice"))}</th>
                  <th>${esc(t("skaldTax"))}</th>
                  <th></th>
                </tr></thead>
                <tbody id="skaldLines">${lineRows || ""}</tbody>
              </table>
              ${
                readonly
                  ? ""
                  : `<div class="skald-toolbar">
                <select id="skaldAddArticle"><option value="">${esc(t("skaldAddArticle"))}</option>
                  ${articlesCache.map((a) => `<option value="${esc(a.id)}">${esc(a.description)}</option>`).join("")}
                </select>
                <button type="button" class="btn" id="skaldAddLine">${esc(t("skaldAddLine"))}</button>
              </div>`
              }
              <p class="meta">${esc(t("skaldTotals"))}: ${esc(inv.totals?.net || "0")} + ${esc(inv.totals?.tax || "0")} = <strong>${esc(inv.totals?.gross || "0")} ${esc(inv.currency || "")}</strong></p>
            </div>
          </details>
          ${invoiceDunningListHTML(inv)}
          <section class="skald-preview-block is-primary">
            <iframe id="skaldPreviewFrame" class="skald-preview-frame" title="PDF preview"></iframe>
            <p class="meta skald-preview-hint">${esc(readonly ? t("skaldFrozenHint") : t("skaldPreviewHint"))}</p>
          </section>
        </div>
      </div>`;

    const statusEl = () => document.getElementById("skaldEditorStatus");

    const collectLines = () =>
      [...document.querySelectorAll("#skaldLines .skald-line")].map((row) => {
        const idsRaw = row.dataset.timeEntryIds || "";
        const time_entry_ids = idsRaw
          ? idsRaw.split(",").map((s) => s.trim()).filter(Boolean)
          : [];
        return {
          article_id: row.dataset.articleId || "",
          description: row.querySelector(".skald-l-desc")?.value || "",
          quantity: row.querySelector(".skald-l-qty")?.value || "1",
          unit: row.querySelector(".skald-l-unit")?.value || "HUR",
          unit_price: row.querySelector(".skald-l-price")?.value || "0",
          tax_rate: row.querySelector(".skald-l-tax")?.value || "19",
          tax_category: "S",
          time_entry_ids,
        };
      });

    const payload = () => ({
      ...inv,
      project_id: document.getElementById("skaldInvProject")?.value || "",
      customer_id: document.getElementById("skaldInvCustomer")?.value || inv.customer_id,
      subject: document.getElementById("skaldSubject")?.value || "",
      issue_date: document.getElementById("skaldIssue")?.value || "",
      due_date: document.getElementById("skaldDue")?.value || "",
      payment_terms_days: Number(document.getElementById("skaldTerms")?.value || 0),
      period_start: document.getElementById("skaldPeriodStart")?.value || "",
      period_end: document.getElementById("skaldPeriodEnd")?.value || "",
      delivery_date: document.getElementById("skaldPeriodEnd")?.value || inv.delivery_date || "",
      greeting: document.getElementById("skaldGreeting")?.value || "",
      note: document.getElementById("skaldNote")?.value || "",
      send_email: !!document.getElementById("skaldSendEmailFlag")?.checked,
      lines: collectLines(),
      time_details: inv.time_details || [],
    });

    const syncDueFromTerms = () => {
      const issue = document.getElementById("skaldIssue")?.value || "";
      const days = Number(document.getElementById("skaldTerms")?.value || 0);
      const due = document.getElementById("skaldDue");
      if (due && issue && days >= 0 && document.getElementById("skaldTerms")?.value !== "") {
        due.value = addDaysISO(issue, days);
      }
    };
    const syncTermsFromDue = () => {
      const issue = document.getElementById("skaldIssue")?.value || "";
      const due = document.getElementById("skaldDue")?.value || "";
      const terms = document.getElementById("skaldTerms");
      if (terms && issue && due) terms.value = String(daysBetweenISO(issue, due));
    };
    const applyInheritedTerms = () => {
      const terms = document.getElementById("skaldTerms");
      if (!terms || readonly) return;
      const pid = document.getElementById("skaldInvProject")?.value || "";
      const cid = document.getElementById("skaldInvCustomer")?.value || inv.customer_id;
      terms.value = String(resolvePaymentTermsDays(cid, pid, projectsList));
      syncDueFromTerms();
    };
    bindPaymentTermsChips(ed);
    document.getElementById("skaldTerms")?.addEventListener("input", syncDueFromTerms);
    document.getElementById("skaldIssue")?.addEventListener("change", syncDueFromTerms);
    document.getElementById("skaldDue")?.addEventListener("change", syncTermsFromDue);
    if (!readonly) syncDueFromTerms();

    document.getElementById("skaldInvProject")?.addEventListener("change", (e) => {
      const p = projectsList.find((x) => x.id === e.target.value);
      const cust = document.getElementById("skaldInvCustomer");
      if (p && cust) {
        cust.value = p.customer_id;
        cust.disabled = true;
      } else if (cust && !readonly) {
        cust.disabled = false;
      }
      applyInheritedTerms();
    });
    document.getElementById("skaldInvCustomer")?.addEventListener("change", () => applyInheritedTerms());

    function bindLineDeletes() {
      document.querySelectorAll(".skald-l-del").forEach((btn) => {
        btn.onclick = () => btn.closest(".skald-line")?.remove();
      });
    }
    bindLineDeletes();

    document.getElementById("skaldEditorBack")?.addEventListener("click", closeEditor);

    document.getElementById("skaldAddLine")?.addEventListener("click", () => {
      const tb = document.getElementById("skaldLines");
      tb.insertAdjacentHTML(
        "beforeend",
        `<tr class="skald-line">
          <td><input class="skald-l-desc" value="" /></td>
          <td><input class="skald-l-qty" value="1" /></td>
          <td><select class="skald-l-unit">${unitOptionsHTML("HUR")}</select></td>
          <td><input class="skald-l-price" value="0.00" /></td>
          <td><select class="skald-l-tax">${taxOptionsHTML(defaultTaxRateCache)}</select></td>
          <td><button type="button" class="icon-btn skald-icon-btn skald-l-del" aria-label="${esc(t("skaldDelete"))}" title="${esc(t("skaldDelete"))}">${iconTrash()}</button></td>
        </tr>`
      );
      bindLineDeletes();
    });

    document.getElementById("skaldAddArticle")?.addEventListener("change", (e) => {
      const a = articlesCache.find((x) => x.id === e.target.value);
      if (!a) return;
      document.getElementById("skaldLines").insertAdjacentHTML(
        "beforeend",
        `<tr class="skald-line">
          <td><input class="skald-l-desc" value="${esc(a.description)}" /></td>
          <td><input class="skald-l-qty" value="1" /></td>
          <td><select class="skald-l-unit">${unitOptionsHTML(a.unit || (isServiceArticle(a) ? "HUR" : "C62"))}</select></td>
          <td><input class="skald-l-price" value="${esc(a.unit_price)}" /></td>
          <td><select class="skald-l-tax">${taxOptionsHTML(a.tax_rate || defaultTaxRateCache)}</select></td>
          <td><button type="button" class="icon-btn skald-icon-btn skald-l-del" aria-label="${esc(t("skaldDelete"))}" title="${esc(t("skaldDelete"))}">${iconTrash()}</button></td>
        </tr>`
      );
      e.target.value = "";
      bindLineDeletes();
    });

    async function runPreview() {
      statusEl().textContent = t("skaldPreviewing");
      try {
        clearPreviewUrl();
        const frame = document.getElementById("skaldPreviewFrame");
        // Readonly: no editor override. PreviewPDF serves the frozen file or
        // renders a visual PDF for CSV imports that have no Papierkram artifact.
        const res = await fetch(`/api/skald/invoices/${id}/preview`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: readonly ? "{}" : JSON.stringify(payload()),
        });
        if (!res.ok) {
          const err = await res.json().catch(() => ({}));
          throw new Error(err.error || res.statusText);
        }
        const blob = await res.blob();
        previewObjectUrl = URL.createObjectURL(blob);
        if (frame) frame.src = previewObjectUrl;
        statusEl().textContent = "";
      } catch (err) {
        statusEl().textContent = err.message;
      }
    }

    document.getElementById("skaldPreview")?.addEventListener("click", runPreview);

    document.getElementById("skaldSaveDraft")?.addEventListener("click", async () => {
      if (readonly) return;
      try {
        statusEl().textContent = t("skaldSaving");
        const saved = await api(`/invoices/${id}`, { method: "PUT", body: JSON.stringify(payload()) });
        statusEl().textContent = t("skaldSaved");
        editingId = saved.id;
        await runPreview();
      } catch (err) {
        statusEl().textContent = err.message;
      }
    });

    document.getElementById("skaldApprove")?.addEventListener("click", async () => {
      if (readonly) return;
      if (!confirm(t("skaldConfirmApprove"))) return;
      try {
        statusEl().textContent = t("skaldApproving");
        await api(`/invoices/${id}`, { method: "PUT", body: JSON.stringify(payload()) });
        const approved = await api(`/invoices/${id}/approve`, { method: "POST", body: "{}" });
        statusEl().textContent = t("skaldApproved");
        await openInvoice(approved.id);
        if (invoiceAllowsEmail(approved)) openSendDialog(approved);
      } catch (err) {
        statusEl().textContent = err.message;
      }
    });

    document.getElementById("skaldDeleteDraft")?.addEventListener("click", async () => {
      if (readonly) return;
      if (!confirm(t("skaldConfirmDeleteDraft"))) return;
      try {
        await api(`/invoices/${id}`, { method: "DELETE" });
        closeEditor();
      } catch (err) {
        statusEl().textContent = err.message;
      }
    });

    document.getElementById("skaldRevealPdf")?.addEventListener("click", async () => {
      try {
        statusEl().textContent = "";
        const out = await api(`/invoices/${id}/reveal-pdf`, { method: "POST", body: "{}" });
        if (out?.path) statusEl().textContent = out.path;
      } catch (err) {
        statusEl().textContent = err.message;
      }
    });
    document.getElementById("skaldMarkPaid")?.addEventListener("click", () => {
      openPaymentDialog(inv);
    });
    document.getElementById("skaldSendEmail")?.addEventListener("click", () => {
      openSendDialog(inv);
    });
    document.getElementById("skaldDunning")?.addEventListener("click", async () => {
      const stage = document.getElementById("skaldDunning")?.dataset.stage || "";
      const label = dunningStageLabel(stage);
      if (!confirm(t("skaldConfirmDunning", { stage: label, number: inv.number || "" }))) return;
      try {
        statusEl().textContent = t("skaldCreating");
        await api(`/invoices/${id}/dunning`, { method: "POST", body: JSON.stringify({ stage }) });
        openInvoice(id);
      } catch (err) {
        statusEl().textContent = err.message;
      }
    });
    document.getElementById("skaldReplace")?.addEventListener("click", async () => {
      if (!confirm(t("skaldConfirmReplacement").replace("{number}", inv.number || ""))) return;
      try {
        statusEl().textContent = t("skaldCreating");
        const replacement = await api(`/invoices/${id}/replacement`, { method: "POST", body: "{}" });
        openInvoice(replacement.id);
      } catch (err) {
        statusEl().textContent = err.message;
      }
    });
    document.getElementById("skaldCredit")?.addEventListener("click", async () => {
      if (!confirm(t("skaldConfirmStorno").replace("{number}", inv.number || ""))) return;
      try {
        statusEl().textContent = t("skaldCreating");
        const credit = await api(`/invoices/${id}/credit-note`, { method: "POST", body: "{}" });
        openInvoice(credit.id);
      } catch (err) {
        statusEl().textContent = err.message;
      }
    });

    if ((inv.lines || []).length) runPreview();
  }

  function revealPdfLabel() {
    const p = (navigator.platform || navigator.userAgentData?.platform || "").toLowerCase();
    if (p.includes("mac")) return t("revealFinder");
    if (p.includes("win")) return t("revealExplorer");
    return t("revealFileManager");
  }

  function invoiceSendFlagChecked(inv) {
    return inv?.send_email === true;
  }

  function invoiceAllowsEmail(inv) {
    if (!inv || inv.status === "draft" || inv.status === "cancelled" || !inv.artifacts?.pdf) return false;
    if (inv.send_email === true) return true;
    if (inv.send_email === false) return false;
    return true;
  }

  function closeSendDialog() {
    document.getElementById("skaldSendDialog")?.remove();
  }

  async function openSendDialog(inv) {
    closeSendDialog();
    let mail;
    try {
      mail = await api(`/invoices/${inv.id}/mail`);
    } catch (err) {
      statusElSafe(err.message);
      return;
    }
    const smtpOk = !!mail.smtp_configured;
    const attachments = (mail.attachments || [])
      .map((a) => {
        const kind = a.kind === "xml" ? "xml" : "pdf";
        return `<li><a href="/api/skald/invoices/${esc(inv.id)}/download/${kind}" target="_blank">${esc(a.name)}</a></li>`;
      })
      .join("");
    const backdrop = document.createElement("div");
    backdrop.id = "skaldSendDialog";
    backdrop.className = "skald-dialog-backdrop";
    backdrop.innerHTML = `
      <div class="skald-dialog skald-dialog-send" role="dialog" aria-modal="true" aria-labelledby="skaldSendTitle">
        <h3 id="skaldSendTitle">${esc(t("skaldSendDialogTitle"))}</h3>
        <p class="meta">${esc(smtpOk ? t("skaldSendHint") : t("skaldSmtpHint"))}</p>
        <label class="skald-field">
          <span>${esc(t("skaldSendTo"))}</span>
          <input id="skaldSendTo" type="email" value="${esc(mail.to || "")}" autocomplete="email" />
        </label>
        <label class="skald-field">
          <span>${esc(t("skaldSendSubject"))}</span>
          <input id="skaldSendSubject" type="text" value="${esc(mail.subject || "")}" />
        </label>
        <label class="skald-field">
          <span>${esc(t("skaldSendBody"))}</span>
          <textarea id="skaldSendBody" rows="8">${esc(mail.body || "")}</textarea>
        </label>
        <div class="skald-field">
          <span>${esc(t("skaldSendAttachments"))}</span>
          <ul class="skald-send-attachments">${attachments || `<li>${esc(t("skaldSendNoAttachments"))}</li>`}</ul>
        </div>
        <p class="meta skald-dialog-error" id="skaldSendError" hidden></p>
        <div class="skald-dialog-actions">
          <button type="button" class="btn" id="skaldSendCancel">${esc(t("skaldPaymentCancel"))}</button>
          <button type="button" class="btn btn-primary" id="skaldSendConfirm" ${smtpOk ? "" : "disabled"}>${esc(t("skaldSendConfirm"))}</button>
        </div>
      </div>`;
    document.body.appendChild(backdrop);
    const toEl = document.getElementById("skaldSendTo");
    const subjectEl = document.getElementById("skaldSendSubject");
    const bodyEl = document.getElementById("skaldSendBody");
    const errEl = document.getElementById("skaldSendError");
    toEl?.focus();
    toEl?.select();
    backdrop.addEventListener("click", (ev) => {
      if (ev.target === backdrop) closeSendDialog();
    });
    document.getElementById("skaldSendCancel")?.addEventListener("click", closeSendDialog);
    const submitSend = async () => {
      const to = String(toEl?.value || "").trim();
      if (!to) {
        if (errEl) {
          errEl.hidden = false;
          errEl.textContent = t("skaldSendNeedEmail");
        }
        return;
      }
      const btn = document.getElementById("skaldSendConfirm");
      if (btn) btn.disabled = true;
      try {
        await api(`/invoices/${inv.id}/send`, {
          method: "POST",
          body: JSON.stringify({
            to,
            subject: String(subjectEl?.value || "").trim(),
            body: String(bodyEl?.value || ""),
          }),
        });
        closeSendDialog();
        openInvoice(inv.id);
      } catch (err) {
        if (errEl) {
          errEl.hidden = false;
          errEl.textContent = err.message || String(err);
        }
        if (btn) btn.disabled = !smtpOk ? true : false;
      }
    };
    document.getElementById("skaldSendConfirm")?.addEventListener("click", submitSend);
    backdrop.addEventListener("keydown", (ev) => {
      if (ev.key === "Escape") {
        ev.preventDefault();
        closeSendDialog();
      }
    });
  }

  function statusElSafe(msg) {
    const el = document.getElementById("skaldEditorStatus");
    if (el) el.textContent = msg || "";
  }

  function closePaymentDialog() {
    document.getElementById("skaldPaymentDialog")?.remove();
  }

  function openPaymentDialog(inv) {
    closePaymentDialog();
    const currency = inv.currency || "EUR";
    const gross = inv.totals?.gross || "0.00";
    const grossLabel = fmtMoneyDE(gross, currency);
    const backdrop = document.createElement("div");
    backdrop.id = "skaldPaymentDialog";
    backdrop.className = "skald-dialog-backdrop";
    backdrop.innerHTML = `
      <div class="skald-dialog" role="dialog" aria-modal="true" aria-labelledby="skaldPaymentTitle">
        <h3 id="skaldPaymentTitle">${esc(t("skaldPaymentDialogTitle"))}</h3>
        <p class="meta">${esc(t("skaldPaymentAmountHint", { amount: grossLabel }))}</p>
        <label class="skald-field">
          <span>${esc(t("skaldPaymentAmount"))}</span>
          <input id="skaldPaymentAmount" type="text" inputmode="decimal" value="${esc(gross)}" autocomplete="off" />
        </label>
        <p class="meta skald-dialog-error" id="skaldPaymentError" hidden></p>
        <div class="skald-dialog-actions">
          <button type="button" class="btn" id="skaldPaymentCancel">${esc(t("skaldPaymentCancel"))}</button>
          <button type="button" class="btn btn-primary" id="skaldPaymentConfirm">${esc(t("skaldPaymentConfirm"))}</button>
        </div>
      </div>`;
    document.body.appendChild(backdrop);
    const amountEl = document.getElementById("skaldPaymentAmount");
    const errEl = document.getElementById("skaldPaymentError");
    amountEl?.focus();
    amountEl?.select();

    const dismiss = (ev) => {
      if (ev.target === backdrop) closePaymentDialog();
    };
    backdrop.addEventListener("click", dismiss);
    document.getElementById("skaldPaymentCancel")?.addEventListener("click", closePaymentDialog);
    document.getElementById("skaldPaymentConfirm")?.addEventListener("click", async () => {
      const raw = amountEl?.value || "";
      const paid = parseMoney(raw);
      const max = parseMoney(gross);
      if (!Number.isFinite(paid) || paid < 0 || paid > max + 0.001) {
        if (errEl) {
          errEl.hidden = false;
          errEl.textContent = t("skaldPaymentInvalid");
        }
        return;
      }
      const btn = document.getElementById("skaldPaymentConfirm");
      if (btn) btn.disabled = true;
      try {
        await api(`/invoices/${inv.id}/payment`, {
          method: "POST",
          body: JSON.stringify({ paid_amount: paid.toFixed(2) }),
        });
        closePaymentDialog();
        openInvoice(inv.id);
      } catch (err) {
        if (errEl) {
          errEl.hidden = false;
          errEl.textContent = err.message || String(err);
        }
        if (btn) btn.disabled = false;
      }
    });
    amountEl?.addEventListener("keydown", (ev) => {
      if (ev.key === "Enter") {
        ev.preventDefault();
        document.getElementById("skaldPaymentConfirm")?.click();
      }
      if (ev.key === "Escape") {
        ev.preventDefault();
        closePaymentDialog();
      }
    });
  }

  function projectPeriodMeta(p) {
    const a = p.start_date || "";
    const b = p.end_date || "";
    if (!a && !b) return "";
    const fmt = (iso) => {
      if (!iso) return "…";
      const m = String(iso).match(/^(\d{4})-(\d{2})-(\d{2})/);
      return m ? `${m[3]}.${m[2]}.${m[1]}` : iso;
    };
    return `${fmt(a)} – ${fmt(b)}`;
  }

  function projectRowHTML(p) {
    const services = (p.article_labels || []).filter(Boolean).join(" · ");
    const period = projectPeriodMeta(p);
    const metaBits = [p.customer_name, services, period].filter(Boolean);
    return `<article class="skald-proj-row is-editable" data-id="${esc(p.id)}" tabindex="0" role="button">
      <div class="skald-proj-main">
        <span class="skald-proj-name">${esc(p.name)}</span>
        ${metaBits.map((b) => `<span class="skald-proj-meta">${esc(b)}</span>`).join("")}
        ${budgetBarHTML(p)}
      </div>
      <div class="skald-row-actions skald-proj-actions">
        ${rowInvoiceBtn(p.id)}
        ${rowEditBtn(p.id, "skald-edit-proj")}
      </div>
    </article>`;
  }

  async function renderProjects(list) {
    const [projects, customers, articles] = await Promise.all([
      api("/projects"),
      api("/customers"),
      api("/articles"),
    ]);
    customersCache = customers || [];
    articlesCache = articles || [];
    const sorted = (projects || [])
      .slice()
      .sort((a, b) => {
        const c = String(a.customer_name || "").localeCompare(String(b.customer_name || ""), undefined, {
          sensitivity: "base",
        });
        if (c) return c;
        return String(a.name || "").localeCompare(String(b.name || ""), undefined, { sensitivity: "base" });
      });
    list.innerHTML = `
      <div class="skald-toolbar">
        <button type="button" class="btn btn-primary" id="skaldNewProjectBtn">${esc(t("skaldNewProject"))}</button>
      </div>
      ${
        sorted.length
          ? `<div class="skald-proj-table">${sorted.map(projectRowHTML).join("")}</div>`
          : `<p class="empty">${esc(t("skaldEmptyProjects"))}</p>`
      }`;
    document.getElementById("skaldNewProjectBtn")?.addEventListener("click", () => editProject(null));
    const openProj = (id) => {
      if (id) editProject(id);
    };
    list.querySelectorAll(".skald-proj-row.is-editable").forEach((row) => {
      row.addEventListener("click", (ev) => {
        if (ev.target.closest("button")) return;
        openProj(row.dataset.id);
      });
      row.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          if (ev.target.closest("button")) return;
          ev.preventDefault();
          openProj(row.dataset.id);
        }
      });
    });
    list.querySelectorAll(".skald-edit-proj").forEach((btn) =>
      btn.addEventListener("click", (ev) => {
        ev.stopPropagation();
        openProj(btn.dataset.id);
      })
    );
    list.querySelectorAll(".skald-invoice-proj").forEach((btn) =>
      btn.addEventListener("click", async (ev) => {
        ev.stopPropagation();
        const inv = await api("/invoices", {
          method: "POST",
          body: JSON.stringify({ project_id: btn.dataset.id }),
        });
        openInvoice(inv.id);
      })
    );
  }

  async function editProject(id) {
    const [customers, articles, existing] = await Promise.all([
      api("/customers"),
      api("/articles"),
      id ? api(`/projects/${id}`) : Promise.resolve(null),
    ]);
    customersCache = customers || [];
    articlesCache = articles || [];
    const p = existing || {
      name: "",
      customer_id: "",
      article_ids: [],
      budget_qty: "",
      budget_unit: "HUR",
      start_date: "",
      end_date: "",
      notes: "",
    };
    const selected = new Set(p.article_ids || []);
    const drawerRoot = document.getElementById("drawerRoot");
    document.getElementById("drawerTitle").textContent = id ? p.name : t("skaldNewProject");
    document.getElementById("drawerBody").innerHTML = `
      <div class="skald-editor">
        <label class="skald-field"><span>${esc(t("skaldProjectName"))}</span>
          <input id="sp_name" value="${esc(p.name || "")}" /></label>
        <label class="skald-field"><span>${esc(t("skaldCustomer"))}</span>
          <select id="sp_customer">
            <option value="">${esc(t("skaldPickCustomer"))}</option>
            ${customersCache
              .map(
                (c) =>
                  `<option value="${esc(c.id)}" ${c.id === p.customer_id ? "selected" : ""}>${esc(c.name)}</option>`
              )
              .join("")}
          </select></label>
        <fieldset class="skald-fieldset">
          <legend>${esc(t("skaldProjectArticles"))}</legend>
          <div class="skald-check-list" id="sp_articles">
            ${
              articlesCache.length
                ? articlesCache
                    .map(
                      (a) => `<label class="skald-check">
              <input type="checkbox" value="${esc(a.id)}" ${selected.has(a.id) ? "checked" : ""} />
              <span>${esc(a.description)} <span class="meta">(${esc(unitLabel(a.unit))})</span></span>
            </label>`
                    )
                    .join("")
                : `<p class="meta">${esc(t("skaldEmptyArticles"))}</p>`
            }
          </div>
        </fieldset>
        <div class="skald-grid">
          <label class="skald-field"><span>${esc(t("skaldBudgetQty"))}</span>
            <input id="sp_budget_qty" value="${esc(p.budget_qty || "")}" placeholder="40" /></label>
          <label class="skald-field"><span>${esc(t("skaldBudgetUnit"))}</span>
            <select id="sp_budget_unit">
              ${["HUR", "C62", "DAY", "MON", "KTM"]
                .map((u) => {
                  return `<option value="${u}" ${NormalizeUnitClient(p.budget_unit || "HUR") === u ? "selected" : ""}>${esc(unitLabel(u))}</option>`;
                })
                .join("")}
            </select></label>
        </div>
        <div class="skald-grid">
          <label class="skald-field"><span>${esc(t("skaldPeriodStart"))}</span>
            <input id="sp_start" type="date" value="${esc(p.start_date || "")}" /></label>
          <label class="skald-field"><span>${esc(t("skaldPeriodEnd"))}</span>
            <input id="sp_end" type="date" value="${esc(p.end_date || "")}" /></label>
        </div>
        ${paymentTermsFieldHTML("sp_payment_terms_days", p.payment_terms_days, {
          optional: true,
          placeholder: t("skaldPaymentDaysInherit"),
          hint: t("skaldPaymentDaysProjectHint"),
        })}
        <label class="skald-field"><span>${esc(t("skaldNote"))}</span>
          <textarea id="sp_notes" rows="2">${esc(p.notes || "")}</textarea></label>
        ${id && existing ? budgetBarHTML(existing) : ""}
        <div class="drawer-actions">
          <button type="button" class="btn btn-primary" id="sp_save">${esc(t("skaldSave"))}</button>
          ${id ? `<button type="button" class="btn btn-danger" id="sp_del">${esc(t("skaldDelete"))}</button>` : ""}
        </div>
        <span id="sp_status" class="meta"></span>
      </div>`;
    drawerRoot.classList.add("is-open");
    drawerRoot.setAttribute("aria-hidden", "false");
    bindPaymentTermsChips(document.getElementById("drawerBody"));
    document.getElementById("sp_save").onclick = async () => {
      const article_ids = [...document.querySelectorAll("#sp_articles input:checked")].map((el) => el.value);
      try {
        await api(id ? `/projects/${id}` : "/projects", {
          method: id ? "PUT" : "POST",
          body: JSON.stringify({
            id: id || "",
            name: sp_name.value,
            customer_id: sp_customer.value,
            article_ids,
            budget_qty: sp_budget_qty.value,
            budget_unit: sp_budget_unit.value,
            start_date: sp_start.value,
            end_date: sp_end.value,
            payment_terms_days: Number(document.getElementById("sp_payment_terms_days")?.value || 0),
            notes: sp_notes.value,
          }),
        });
        document.getElementById("sp_status").textContent = t("skaldSaved");
        load();
      } catch (err) {
        document.getElementById("sp_status").textContent = err.message;
      }
    };
    document.getElementById("sp_del")?.addEventListener("click", async () => {
      if (!confirm(t("skaldConfirmDelete"))) return;
      await api(`/projects/${id}`, { method: "DELETE" });
      document.getElementById("closeDrawer")?.click();
      load();
    });
  }

  function fmtEntryTime(iso) {
    if (!iso) return "—";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return esc(iso);
    return d.toLocaleString(undefined, {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function fmtEntryDateYear(iso) {
    if (!iso) return "—";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return "—";
    const pad = (n) => String(n).padStart(2, "0");
    return `${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${d.getFullYear()}`;
  }

  function fmtEntryClock(iso) {
    if (!iso) return "—";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return "—";
    const pad = (n) => String(n).padStart(2, "0");
    return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }

  function fmtMinutesHM(mins) {
    const m = Math.max(0, Number(mins) || 0);
    const h = Math.floor(m / 60);
    const r = m % 60;
    return `${h}:${String(r).padStart(2, "0")} h`;
  }

  function customerRowHTML(c) {
    const place = [c.postal_code, c.city].filter(Boolean).join(" ");
    const addr = [c.street, place].filter(Boolean).join(", ");
    const contact = [c.email, c.phone || c.mobile].filter(Boolean).join(" · ");
    const extras = [];
    if (c.vat_id) extras.push(c.vat_id);
    if (c.payment_terms_days) extras.push(`${c.payment_terms_days} ${t("skaldPaymentDaysShort")}`);
    const metaBits = [addr, contact, extras.join(" · ")].filter(Boolean);
    return `<article class="skald-cust-row is-editable" data-id="${esc(c.id)}" tabindex="0" role="button">
      <span class="skald-cust-num">${esc(c.number || "—")}</span>
      <div class="skald-cust-main">
        <span class="skald-cust-name">${esc(c.name)}</span>
        ${metaBits.map((b) => `<span class="skald-cust-meta">${esc(b)}</span>`).join("")}
      </div>
      <div class="skald-row-actions">${rowEditBtn(c.id, "skald-edit-cust")}</div>
    </article>`;
  }

  async function renderCustomers(list) {
    const customers = (await api("/customers"))
      .slice()
      .sort((a, b) => String(a.name || "").localeCompare(String(b.name || ""), undefined, { sensitivity: "base" }));
    list.innerHTML = `
      <div class="skald-toolbar">
        <button type="button" class="btn btn-primary" id="skaldNewCustomerBtn">${esc(t("skaldNewCustomer"))}</button>
      </div>
      ${
        customers.length
          ? `<div class="skald-cust-table">
              <div class="skald-cust-head" aria-hidden="true">
                <span>${esc(t("skaldField_number"))}</span>
                <span>${esc(t("skaldCustomer"))}</span>
                <span></span>
              </div>
              ${customers.map(customerRowHTML).join("")}
            </div>`
          : `<p class="empty">${esc(t("skaldEmptyCustomers"))}</p>`
      }`;
    document.getElementById("skaldNewCustomerBtn")?.addEventListener("click", () => editCustomer(null));
    const openCust = (id) => {
      if (id) editCustomer(id);
    };
    list.querySelectorAll(".skald-cust-row.is-editable").forEach((row) => {
      row.addEventListener("click", (ev) => {
        if (ev.target.closest("button")) return;
        openCust(row.dataset.id);
      });
      row.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          if (ev.target.closest("button")) return;
          ev.preventDefault();
          openCust(row.dataset.id);
        }
      });
    });
    list.querySelectorAll(".skald-edit-cust").forEach((btn) =>
      btn.addEventListener("click", (ev) => {
        ev.stopPropagation();
        openCust(btn.dataset.id);
      })
    );
  }

  async function editCustomer(id) {
    const c = id
      ? await api(`/customers/${id}`)
      : {
          name: "",
          number: "",
          street: "",
          postal_code: "",
          city: "",
          country_code: "DE",
          email: "",
          phone: "",
          website: "",
          vat_id: "",
          payment_terms_days: 0,
        };
    const drawerRoot = document.getElementById("drawerRoot");
    document.getElementById("drawerTitle").textContent = id ? c.name : t("skaldNewCustomer");
    const custFields = [
      "name", "number", "street", "postal_code", "city", "country_code",
      "email", "phone", "mobile", "fax", "website", "vat_id",
      "iban", "bic", "bank_name",
      "contact_first_name", "contact_last_name", "contact_email", "contact_phone",
    ];
    document.getElementById("drawerBody").innerHTML = `
      <div class="skald-editor">
        ${custFields
          .map(
            (k) => `<label class="skald-field"><span>${esc(t("skaldField_" + k) || k)}</span>
          <input id="sc_${k}" value="${esc(c[k] || "")}" /></label>`
          )
          .join("")}
        ${paymentTermsFieldHTML("sc_payment_terms_days", c.payment_terms_days, {
          optional: true,
          placeholder: t("skaldPaymentDaysDefault"),
          hint: t("skaldPaymentDaysCustomerHint"),
        })}
        <label class="skald-field"><span>${esc(t("skaldField_invoice_email"))}</span>
          <input id="sc_invoice_email" value="${esc(c.invoice_email || "")}" /></label>
        <label class="skald-field"><span>${esc(t("skaldField_invoice_mail_subject"))}</span>
          <input id="sc_invoice_mail_subject" value="${esc(c.invoice_mail_subject || "")}" placeholder="${esc(t("skaldInvoiceMailSubjectPlaceholder"))}" /></label>
        <label class="skald-field"><span>${esc(t("skaldField_invoice_mail_body"))}</span>
          <textarea id="sc_invoice_mail_body" rows="5" placeholder="${esc(t("skaldInvoiceMailBodyPlaceholder"))}">${esc(c.invoice_mail_body || "")}</textarea></label>
        <p class="meta">${esc(t("skaldInvoiceMailVarsHint"))}</p>
        <label class="skald-field"><span>${esc(t("skaldNotes"))}</span>
          <textarea id="sc_notes" rows="2">${esc(c.notes || "")}</textarea></label>
        <div class="drawer-actions">
          <button type="button" class="btn btn-primary" id="sc_save">${esc(t("skaldSave"))}</button>
          ${id ? `<button type="button" class="btn btn-danger" id="sc_del">${esc(t("skaldDelete"))}</button>` : ""}
        </div>
        <span id="sc_status" class="meta"></span>
      </div>`;
    drawerRoot.classList.add("is-open");
    drawerRoot.setAttribute("aria-hidden", "false");
    bindPaymentTermsChips(document.getElementById("drawerBody"));
    document.getElementById("sc_save").onclick = async () => {
      const body = {
        id: id || "",
        payment_terms_days: Number(document.getElementById("sc_payment_terms_days")?.value || 0),
        invoice_email: document.getElementById("sc_invoice_email")?.value || "",
        invoice_mail_subject: document.getElementById("sc_invoice_mail_subject")?.value || "",
        invoice_mail_body: document.getElementById("sc_invoice_mail_body")?.value || "",
        notes: document.getElementById("sc_notes")?.value || "",
      };
      for (const k of custFields) {
        body[k] = document.getElementById("sc_" + k)?.value || "";
      }
      try {
        await api(id ? `/customers/${id}` : "/customers", {
          method: id ? "PUT" : "POST",
          body: JSON.stringify(body),
        });
        document.getElementById("sc_status").textContent = t("skaldSaved");
        load();
      } catch (err) {
        document.getElementById("sc_status").textContent = err.message;
      }
    };
    document.getElementById("sc_del")?.addEventListener("click", async () => {
      if (!confirm(t("skaldConfirmDelete"))) return;
      await api(`/customers/${id}`, { method: "DELETE" });
      document.getElementById("closeDrawer")?.click();
      load();
    });
  }

  function articleRowHTML(a) {
    const price = fmtMoneyDE(a.unit_price || 0, "");
    const tax =
      a.tax_rate != null && a.tax_rate !== "" ? `${String(a.tax_rate).replace(/\.0+$/, "")} % ${t("skaldTaxShort")}` : "";
    return `<article class="doc-row skald-row skald-art-row is-editable" data-id="${esc(a.id)}" tabindex="0" role="button">
      <span class="skald-art-sku">${esc(a.sku || "—")}</span>
      <div class="skald-art-main">
        <span class="skald-art-title">${esc(a.description)}</span>
        ${tax ? `<span class="skald-art-meta">${esc(tax)}</span>` : ""}
      </div>
      <span class="skald-art-price">${esc(price)} <span class="skald-art-per">/ ${esc(unitLabel(a.unit))}</span></span>
      <div class="skald-row-actions">${rowEditBtn(a.id, "skald-edit-art")}</div>
    </article>`;
  }

  function articleGroupHTML(kind, title, items, emptyMsg) {
    const n = items.length;
    const body = n
      ? items.map(articleRowHTML).join("")
      : `<p class="empty">${esc(emptyMsg)}</p>`;
    return `<div class="skald-te-group skald-art-group" data-kind="${esc(kind)}">
      <div class="skald-te-group-head" role="button" tabindex="0" aria-expanded="true">
        <span class="skald-te-chevron" aria-hidden="true"></span>
        <h4 class="skald-te-group-title">${esc(title)} <span class="meta">(${n})</span></h4>
      </div>
      <div class="skald-te-group-body">${body}</div>
    </div>`;
  }

  function bindCollapseGroups(root) {
    root.querySelectorAll(".skald-te-group-head").forEach((head) => {
      const toggle = () => {
        const group = head.closest(".skald-te-group");
        if (!group) return;
        group.classList.toggle("is-collapsed");
        head.setAttribute("aria-expanded", group.classList.contains("is-collapsed") ? "false" : "true");
      };
      head.addEventListener("click", (ev) => {
        if (ev.target.closest("button")) return;
        toggle();
      });
      head.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          ev.preventDefault();
          toggle();
        }
      });
    });
  }

  async function renderArticles(list) {
    const articles = await api("/articles");
    const services = articles
      .filter(isServiceArticle)
      .slice()
      .sort((a, b) => String(a.description || "").localeCompare(String(b.description || ""), undefined, { sensitivity: "base" }));
    const products = articles
      .filter((a) => !isServiceArticle(a))
      .slice()
      .sort((a, b) => String(a.description || "").localeCompare(String(b.description || ""), undefined, { sensitivity: "base" }));
    list.innerHTML = `
      <div class="skald-toolbar"><button type="button" class="btn btn-primary" id="skaldNewArticleBtn">${esc(t("skaldNewArticle"))}</button></div>
      ${articleGroupHTML("service", t("skaldKindService"), services, t("skaldEmptyServices"))}
      ${articleGroupHTML("product", t("skaldKindProduct"), products, t("skaldEmptyProducts"))}`;
    document.getElementById("skaldNewArticleBtn")?.addEventListener("click", () => editArticle(null));
    bindCollapseGroups(list);
    const openArt = (id) => {
      if (id) editArticle(id);
    };
    list.querySelectorAll(".skald-art-row.is-editable").forEach((row) => {
      row.addEventListener("click", (ev) => {
        if (ev.target.closest("button")) return;
        openArt(row.dataset.id);
      });
      row.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          if (ev.target.closest("button")) return;
          ev.preventDefault();
          openArt(row.dataset.id);
        }
      });
    });
    list.querySelectorAll(".skald-edit-art").forEach((btn) =>
      btn.addEventListener("click", (ev) => {
        ev.stopPropagation();
        openArt(btn.dataset.id);
      })
    );
  }

  async function editArticle(id) {
    await ensureTaxRates();
    const a = id
      ? (await api(`/articles`)).find((x) => x.id === id)
      : {
          description: "",
          kind: "service",
          unit: "HUR",
          unit_price: "0.00",
          tax_rate: defaultTaxRateCache,
          tax_category: "S",
          sku: "",
        };
    const kind = a.kind === "product" ? "product" : "service";
    const drawerRoot = document.getElementById("drawerRoot");
    document.getElementById("drawerTitle").textContent = id ? a.description : t("skaldNewArticle");
    document.getElementById("drawerBody").innerHTML = `
      <div class="skald-editor">
        <label class="skald-field"><span>${esc(t("skaldArticleKind"))}</span>
          <select id="sa_kind">
            <option value="service" ${kind === "service" ? "selected" : ""}>${esc(t("skaldKindService"))}</option>
            <option value="product" ${kind === "product" ? "selected" : ""}>${esc(t("skaldKindProduct"))}</option>
          </select></label>
        <label class="skald-field"><span>${esc(t("skaldDescription"))}</span><input id="sa_description" value="${esc(a.description || "")}" /></label>
        <label class="skald-field"><span>${esc(t("skaldArticleNumber"))}</span>
          <input id="sa_sku" value="${esc(a.sku || "")}" placeholder="${esc(t("skaldArticleNumberAuto"))}" ${id ? "" : "readonly"} /></label>
        <label class="skald-field"><span>${esc(t("skaldUnit"))}</span>
          <select id="sa_unit">${unitOptionsHTML(a.unit, kind)}</select></label>
        <label class="skald-field"><span>${esc(t("skaldPrice"))}</span><input id="sa_unit_price" value="${esc(a.unit_price || "0")}" /></label>
        <label class="skald-field"><span>${esc(t("skaldTax"))}</span>
          <select id="sa_tax_rate">${taxOptionsHTML(a.tax_rate || defaultTaxRateCache)}</select></label>
        <div class="drawer-actions">
          <button type="button" class="btn btn-primary" id="sa_save">${esc(t("skaldSave"))}</button>
          ${id ? `<button type="button" class="btn btn-danger" id="sa_del">${esc(t("skaldDelete"))}</button>` : ""}
        </div>
        <span id="sa_status" class="meta"></span>
      </div>`;
    drawerRoot.classList.add("is-open");
    drawerRoot.setAttribute("aria-hidden", "false");
    document.getElementById("sa_kind").onchange = () => {
      const k = sa_kind.value;
      const cur = sa_unit.value;
      sa_unit.innerHTML = unitOptionsHTML(cur, k);
    };
    document.getElementById("sa_save").onclick = async () => {
      try {
        await api(id ? `/articles/${id}` : "/articles", {
          method: id ? "PUT" : "POST",
          body: JSON.stringify({
            id: id || "",
            kind: sa_kind.value,
            description: sa_description.value,
            sku: sa_sku.value,
            unit: sa_unit.value,
            unit_price: sa_unit_price.value,
            tax_rate: sa_tax_rate.value,
            tax_category: "S",
          }),
        });
        document.getElementById("sa_status").textContent = t("skaldSaved");
        load();
      } catch (err) {
        document.getElementById("sa_status").textContent = err.message;
      }
    };
    document.getElementById("sa_del")?.addEventListener("click", async () => {
      if (!confirm(t("skaldConfirmDelete"))) return;
      await api(`/articles/${id}`, { method: "DELETE" });
      document.getElementById("closeDrawer")?.click();
      load();
    });
  }

  function taskDurationParts(task) {
    let closedMs = 0;
    let runningStartedAt = "";
    for (const seg of task.segments || []) {
      const a = new Date(seg.started_at).getTime();
      if (Number.isNaN(a)) continue;
      if (seg.stopped_at) {
        const b = new Date(seg.stopped_at).getTime();
        if (!Number.isNaN(b) && b > a) closedMs += b - a;
      } else if (!runningStartedAt) {
        runningStartedAt = seg.started_at;
      }
    }
    return { closedMs, runningStartedAt };
  }

  function exactTaskMinutes(task, { includeRunning = false } = {}) {
    const { closedMs, runningStartedAt } = taskDurationParts(task);
    let ms = closedMs;
    if (includeRunning && runningStartedAt) {
      const a = new Date(runningStartedAt).getTime();
      if (!Number.isNaN(a)) ms += Math.max(0, Date.now() - a);
    }
    return Math.floor(ms / 60000);
  }

  function formatLiveDuration(closedMs, runningStartedAt, now = Date.now()) {
    let ms = Math.max(0, Number(closedMs) || 0);
    if (runningStartedAt) {
      const a = new Date(runningStartedAt).getTime();
      if (!Number.isNaN(a)) ms += Math.max(0, now - a);
    }
    const totalSec = Math.floor(ms / 1000);
    const h = Math.floor(totalSec / 3600);
    const m = Math.floor((totalSec % 3600) / 60);
    const s = totalSec % 60;
    const pad = (n) => String(n).padStart(2, "0");
    if (h > 0) return `${h}:${pad(m)}:${pad(s)}`;
    return `${m}:${pad(s)}`;
  }

  function taskIsRunning(task) {
    return (task.segments || []).some((seg) => !seg.stopped_at);
  }

  let taskLiveTimer = null;

  function tickTaskLiveDurations() {
    document.querySelectorAll("[data-live-started]").forEach((el) => {
      el.textContent = formatLiveDuration(el.dataset.closedMs, el.dataset.liveStarted);
    });
  }

  function stopTaskLiveTicker() {
    if (taskLiveTimer) {
      clearInterval(taskLiveTimer);
      taskLiveTimer = null;
    }
  }

  function startTaskLiveTicker() {
    stopTaskLiveTicker();
    tickTaskLiveDurations();
    if (document.querySelector("[data-live-started]")) {
      taskLiveTimer = setInterval(tickTaskLiveDurations, 1000);
    }
  }

  function iconBack() {
    return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M15 6l-6 6 6 6" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
  }

  function iconPlay() {
    return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M8 5.8v12.4l10.2-6.2L8 5.8z" fill="currentColor"/></svg>`;
  }

  function iconStop() {
    return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><rect x="7" y="6" width="3.4" height="12" rx="0.8" fill="currentColor"/><rect x="13.6" y="6" width="3.4" height="12" rx="0.8" fill="currentColor"/></svg>`;
  }

  function iconCheck() {
    return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M5.5 12.2l4.2 4.2 8.8-9" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
  }

  function iconEdit() {
    return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M4.5 19.5h4.2L19 9.2 14.8 5 4.5 15.3v4.2z" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"/><path d="M13.2 6.6l4.2 4.2" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/></svg>`;
  }

  function iconOpen() {
    return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M8 5.5H6.5A2 2 0 0 0 4.5 7.5v11A2 2 0 0 0 6.5 20.5h11a2 2 0 0 0 2-2V16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/><path d="M12 12.5V4.5M12 4.5l3.2 3.2M12 4.5L8.8 7.7" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
  }

  function iconTrash() {
    return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M8.5 6.5V5.2A1.2 1.2 0 0 1 9.7 4h4.6a1.2 1.2 0 0 1 1.2 1.2v1.3M5.5 6.5h13M9.2 10v6.5M12 10v6.5M14.8 10v6.5M7.2 6.5l.7 12.2A1.4 1.4 0 0 0 9.3 20h5.4a1.4 1.4 0 0 0 1.4-1.3l.7-12.2" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
  }

  function iconInvoice() {
    return `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M7 3.5h7l3 3V20a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V4.5a1 1 0 0 1 1-1z" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M14 3.5V7h3.5M8.5 12h7M8.5 15.5h7M8.5 19h4.5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/></svg>`;
  }

  /** Shared row-action icon button (lists). */
  function rowIconBtn({ cls, idAttr = "data-id", id, label, icon, extra = "" }) {
    return `<button type="button" class="icon-btn skald-icon-btn ${cls}" ${idAttr}="${esc(id)}" aria-label="${esc(label)}" title="${esc(label)}" ${extra}>${icon}</button>`;
  }

  function rowEditBtn(id, cls = "skald-edit") {
    return rowIconBtn({ cls, id, label: t("skaldEdit"), icon: iconEdit() });
  }

  function rowOpenBtn(id, isDraft = false) {
    const label = isDraft ? t("skaldEdit") : t("skaldOpen");
    return rowIconBtn({
      cls: "skald-open",
      id,
      label,
      icon: isDraft ? iconEdit() : iconOpen(),
    });
  }

  function rowDeleteBtn(id, cls = "skald-del") {
    return rowIconBtn({ cls, id, label: t("skaldDelete"), icon: iconTrash() });
  }

  function rowInvoiceBtn(id) {
    return rowIconBtn({
      cls: "skald-invoice-proj",
      id,
      label: t("skaldInvoiceFromProject"),
      icon: iconInvoice(),
    });
  }

  function iconOverdue() {
    return `<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true"><path d="M12 3.8L21 19.5H3L12 3.8z" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"/><path d="M12 9.5v4.2M12 16.6h.01" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/></svg>`;
  }

  function iconInvoiceStatus(key) {
    switch (key) {
      case "draft":
        return `<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true"><circle cx="12" cy="12" r="7.25" fill="none" stroke="currentColor" stroke-width="1.7" stroke-dasharray="2.5 2.2"/><path d="M12 8.2v4.3M12 15.6h.01" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/></svg>`;
      case "sent":
        return `<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true"><path d="M4.5 12l15-6.5L14 19.5l-2.2-5.4L4.5 12z" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"/></svg>`;
      case "paid":
        return `<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true"><circle cx="12" cy="12" r="7.25" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M8.2 12.2l2.5 2.5 5.1-5.2" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
      case "cancelled":
        return `<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true"><circle cx="12" cy="12" r="7.25" fill="none" stroke="currentColor" stroke-width="1.7"/><path d="M9 9l6 6M15 9l-6 6" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/></svg>`;
      case "approved":
      default:
        return `<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true"><path d="M7 3.8h7.2L19 8.6v11.6H7V3.8z" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"/><path d="M14.2 3.8v4.8H19M9.2 13.2l2 2 4-4.2" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
    }
  }

  function taskDurationHTML(task) {
    const { closedMs, runningStartedAt } = taskDurationParts(task);
    const run = !!runningStartedAt;
    const label = formatLiveDuration(closedMs, runningStartedAt);
    const liveAttrs = run
      ? ` data-live-started="${esc(runningStartedAt)}" data-closed-ms="${closedMs}"`
      : "";
    return `<span class="skald-task-duration${run ? " is-live" : ""}" title="${esc(run ? t("skaldRunning") : t("skaldExactTracked"))}"${liveAttrs}>${esc(label)}</span>`;
  }

  function taskTimerButtonsHTML(task) {
    const run = taskIsRunning(task);
    const id = esc(task.id);
    return `<div class="skald-task-actions" data-task-id="${id}">
      <button type="button" class="icon-btn skald-icon-btn skald-start${run ? "" : " is-primary"}" data-id="${id}" ${run ? "disabled" : ""} aria-label="${esc(t("skaldStartTimer"))}" title="${esc(t("skaldStartTimer"))}">${iconPlay()}</button>
      <button type="button" class="icon-btn skald-icon-btn skald-stop${run ? " is-primary is-stop" : ""}" data-id="${id}" ${run ? "" : "disabled"} aria-label="${esc(t("skaldStopTimer"))}" title="${esc(t("skaldStopTimer"))}">${iconStop()}</button>
      <button type="button" class="icon-btn skald-icon-btn skald-complete" data-id="${id}" aria-label="${esc(t("skaldCompleteTask"))}" title="${esc(t("skaldCompleteTask"))}">${iconCheck()}</button>
    </div>`;
  }

  function taskMainHTML(task, customerName, serviceLabel) {
    return `<div class="skald-task-main">
      <span class="skald-task-customer">${esc(customerName || "")}</span>
      <span class="skald-task-title">${esc(task.title || "")}</span>
      <span class="skald-task-service">${esc(serviceLabel || "")}</span>
    </div>`;
  }

  function taskControlsHTML(task) {
    return `<div class="skald-task-side">
      ${taskDurationHTML(task)}
      ${taskTimerButtonsHTML(task)}
    </div>`;
  }

  function taskRowHTML(task, customerName, serviceLabel) {
    const run = taskIsRunning(task);
    return `<article class="skald-task-row is-editable${run ? " is-running" : ""}" data-id="${esc(task.id)}" tabindex="0" role="button">
      ${taskMainHTML(task, customerName, serviceLabel)}
      ${taskControlsHTML(task)}
    </article>`;
  }

  function bindTaskTimerActions(root, { onAfter, onComplete } = {}) {
    if (!root) return;
    const refresh = typeof onAfter === "function" ? onAfter : () => load();
    root.querySelectorAll(".skald-start").forEach((btn) =>
      btn.addEventListener("click", async (ev) => {
        ev.stopPropagation();
        try {
          const task = await api(`/tasks/${btn.dataset.id}/start`, { method: "POST", body: "{}" });
          rememberTaskCombo(task);
          if (typeof onAfter === "function") onAfter(task);
          else refresh();
        } catch (err) {
          alert(err.message);
        }
      })
    );
    root.querySelectorAll(".skald-stop").forEach((btn) =>
      btn.addEventListener("click", async (ev) => {
        ev.stopPropagation();
        try {
          const task = await api(`/tasks/${btn.dataset.id}/stop`, { method: "POST", body: "{}" });
          if (typeof onAfter === "function") onAfter(task);
          else refresh();
        } catch (err) {
          alert(err.message);
        }
      })
    );
    root.querySelectorAll(".skald-complete").forEach((btn) =>
      btn.addEventListener("click", async (ev) => {
        ev.stopPropagation();
        try {
          await api(`/tasks/${btn.dataset.id}/complete`, { method: "POST", body: "{}" });
          if (typeof onComplete === "function") onComplete();
          else {
            document.getElementById("closeDrawer")?.click();
            load();
          }
        } catch (err) {
          alert(err.message);
        }
      })
    );
  }

  function toLocalInput(iso) {
    if (!iso) return "";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return "";
    const pad = (n) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }

  let timeBillingFilter = "open"; // open | billed | all
  /** Customer ids whose time-entry groups stay expanded across reloads. */
  const expandedTimeGroups = new Set();

  function captureExpandedTimeGroups(root) {
    (root || document).querySelectorAll(".skald-te-group").forEach((group) => {
      const cid = group.dataset.customerId;
      if (!cid) return;
      if (group.classList.contains("is-collapsed")) expandedTimeGroups.delete(cid);
      else expandedTimeGroups.add(cid);
    });
  }

  async function renderTime(list) {
    const [tasks, entries, projects, articles, customers] = await Promise.all([
      api("/tasks"),
      api("/time-entries"),
      api("/projects").catch(() => []),
      api("/articles"),
      api("/customers"),
    ]);
    customersCache = customers || [];
    articlesCache = articles || [];
    const projName = (id) => (projects || []).find((p) => p.id === id)?.name || id;
    const custName = (id) => customersCache.find((c) => c.id === id)?.name || id;
    const taskTitle = (id) => tasks.find((x) => x.id === id)?.title || id;
    const artLabel = (id) => articlesCache.find((a) => a.id === id)?.description || "";

    const taskFirstStartedMs = (task) => {
      let earliest = Infinity;
      for (const seg of task.segments || []) {
        const a = new Date(seg.started_at).getTime();
        if (!Number.isNaN(a) && a < earliest) earliest = a;
      }
      return earliest === Infinity ? null : earliest;
    };
    const taskCreatedMs = (task) => {
      const n = new Date(task.created_at || 0).getTime();
      return Number.isNaN(n) ? 0 : n;
    };
    // Stable order: first started stays first until Fertig; pause/resume does not reorder.
    const openTasks = (tasks || [])
      .filter((task) => task.status === "open")
      .slice()
      .sort((a, b) => {
        const sa = taskFirstStartedMs(a);
        const sb = taskFirstStartedMs(b);
        if (sa != null && sb != null && sa !== sb) return sa - sb;
        if (sa != null && sb == null) return -1;
        if (sa == null && sb != null) return 1;
        return taskCreatedMs(a) - taskCreatedMs(b);
      });
    const taskRows = openTasks
      .map((task) =>
        taskRowHTML(task, custName(task.customer_id), artLabel(task.service_article_id))
      )
      .join("");

    const filtered = entries.filter((e) => {
      const billed = !!e.invoice_id;
      if (timeBillingFilter === "open") return !billed;
      if (timeBillingFilter === "billed") return billed;
      return true;
    });

    // Group: customer → service → entries
    const byCustomer = new Map();
    for (const e of filtered) {
      const cid = e.customer_id || "_";
      if (!byCustomer.has(cid)) byCustomer.set(cid, new Map());
      const bySvc = byCustomer.get(cid);
      const sid = e.service_article_id || "_";
      if (!bySvc.has(sid)) bySvc.set(sid, []);
      bySvc.get(sid).push(e);
    }
    const customerIds = [...byCustomer.keys()].sort((a, b) =>
      custName(a).localeCompare(custName(b), undefined, { sensitivity: "base" })
    );

    let entryBlocks = "";
    for (const cid of customerIds) {
      const bySvc = byCustomer.get(cid);
      const openIds = [];
      for (const listE of bySvc.values()) {
        for (const e of listE) {
          if (!e.invoice_id && e.stopped_at) openIds.push(e.id);
        }
      }
      const entryCount = [...bySvc.values()].reduce((n, arr) => n + arr.length, 0);
      const expanded = expandedTimeGroups.has(cid);
      entryBlocks += `<div class="skald-te-group${expanded ? "" : " is-collapsed"}" data-customer-id="${esc(cid)}">
        <div class="skald-te-group-head" role="button" tabindex="0" aria-expanded="${expanded ? "true" : "false"}">
          <span class="skald-te-chevron" aria-hidden="true"></span>
          <h4 class="skald-te-group-title">${esc(custName(cid))} <span class="meta">(${entryCount})</span></h4>
          ${
            openIds.length
              ? `<button type="button" class="btn skald-select-cust-open" data-customer-id="${esc(cid)}">${esc(t("skaldSelectAllOpenCustomer"))}</button>`
              : ""
          }
        </div>
        <div class="skald-te-group-body">`;
      const svcIds = [...bySvc.keys()].sort((a, b) =>
        artLabel(a).localeCompare(artLabel(b), undefined, { sensitivity: "base" })
      );
      for (const sid of svcIds) {
        const svcEntries = bySvc.get(sid).slice().sort((a, b) => String(a.started_at).localeCompare(String(b.started_at)));
        const svcLabel = artLabel(sid) || t("skaldServiceRate");
        entryBlocks += `<h5 class="skald-te-svc">${esc(svcLabel)}</h5>`;
        entryBlocks += svcEntries
          .map((e) => {
            const locked = !!e.invoice_id;
            const dateStr = fmtEntryDateYear(e.started_at);
            const clockStr = e.stopped_at
              ? `${fmtEntryClock(e.started_at)} – ${fmtEntryClock(e.stopped_at)}`
              : `${fmtEntryClock(e.started_at)} – …`;
            const durStr = e.stopped_at ? fmtMinutesHM(e.minutes) : "";
            const badge = locked ? t("skaldInvoiced") : t("skaldUnbilled");
            const badgeClass = locked ? "skald-badge-billed" : "skald-badge-open";
            const heading = e.title || taskTitle(e.task_id);
            return `<article class="doc-row skald-row skald-te-entry ${locked ? "is-muted" : "is-editable"}" data-id="${esc(e.id)}" data-customer-id="${esc(cid)}" data-project-id="${esc(e.project_id || "")}" ${!locked ? 'tabindex="0" role="button"' : ""}>
          <label class="skald-check">
            ${!locked && e.stopped_at ? `<input type="checkbox" class="skald-te-pick" value="${esc(e.id)}" data-customer-id="${esc(cid)}" data-project-id="${esc(e.project_id || "")}" />` : ""}
          </label>
          <div class="skald-te-main">
            <div class="skald-te-cols">
              <span class="skald-te-date">${esc(dateStr)}</span>
              <span class="skald-te-task">${esc(heading)}</span>
              <span class="skald-te-times">
                <span class="skald-te-clock">${esc(clockStr)}</span>
                ${durStr ? `<span class="skald-te-dur">${esc(durStr)}</span>` : ""}
              </span>
            </div>
          </div>
          <div class="doc-side skald-te-side">
            <span class="badge ${badgeClass}">${esc(badge)}</span>
            ${!locked ? `<div class="skald-row-actions">${rowEditBtn(e.id, "skald-edit-te")}</div>` : ""}
          </div>
        </article>`;
          })
          .join("");
      }
      entryBlocks += `</div></div>`;
    }

    const filterBtn = (value, label) =>
      `<button type="button" class="skald-filter-btn${timeBillingFilter === value ? " is-active" : ""}" data-filter="${value}" aria-pressed="${timeBillingFilter === value ? "true" : "false"}">${esc(label)}</button>`;

    list.innerHTML = `
      <div class="skald-toolbar">
        <button type="button" class="btn btn-primary" id="skaldNewTaskBtn">${esc(t("skaldNewTask"))}</button>
        <button type="button" class="btn" id="skaldBillPicked">${esc(t("skaldInvoiceFromTimes"))}</button>
      </div>
      <h3 class="skald-section">${esc(t("skaldTasksHeading"))}</h3>
      ${
        taskRows
          ? `<div class="skald-task-table">${taskRows}</div>`
          : `<p class="empty">${esc(t("skaldEmptyTasks"))}</p>`
      }
      <div class="skald-te-heading">
        <h3 class="skald-section">${esc(t("skaldSelectUnbilled"))}</h3>
        <div class="skald-filter-btns" role="group" aria-label="${esc(t("skaldSelectUnbilled"))}">
          ${filterBtn("open", t("skaldFilterOpen"))}
          ${filterBtn("billed", t("skaldFilterBilled"))}
          ${filterBtn("all", t("skaldFilterAll"))}
        </div>
      </div>
      ${entryBlocks || `<p class="empty">${esc(t("skaldEmptyTime"))}</p>`}`;

    document.getElementById("skaldNewTaskBtn")?.addEventListener("click", () =>
      editTask(null, projects || [], articlesCache)
    );
    list.querySelectorAll(".skald-task-row.is-editable").forEach((row) => {
      const openTask = () => {
        const task = openTasks.find((x) => x.id === row.dataset.id);
        if (task) showTaskTimer(task, projects || [], articlesCache);
      };
      row.addEventListener("click", (ev) => {
        if (ev.target.closest("button")) return;
        openTask();
      });
      row.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          if (ev.target.closest("button")) return;
          ev.preventDefault();
          openTask();
        }
      });
    });
    bindTaskTimerActions(list, {
      onAfter: () => load(),
      onComplete: () => load(),
    });
    list.querySelectorAll(".skald-filter-btn").forEach((btn) =>
      btn.addEventListener("click", () => {
        timeBillingFilter = btn.dataset.filter || "open";
        load();
      })
    );
    list.querySelectorAll(".skald-te-group-head").forEach((head) => {
      const toggle = () => {
        const group = head.closest(".skald-te-group");
        if (!group) return;
        group.classList.toggle("is-collapsed");
        const collapsed = group.classList.contains("is-collapsed");
        head.setAttribute("aria-expanded", collapsed ? "false" : "true");
        const cid = group.dataset.customerId;
        if (!cid) return;
        if (collapsed) expandedTimeGroups.delete(cid);
        else expandedTimeGroups.add(cid);
      };
      head.addEventListener("click", (ev) => {
        if (ev.target.closest(".skald-select-cust-open")) return;
        toggle();
      });
      head.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          ev.preventDefault();
          toggle();
        }
      });
    });
    list.querySelectorAll(".skald-select-cust-open").forEach((btn) =>
      btn.addEventListener("click", (ev) => {
        ev.stopPropagation();
        const cid = btn.dataset.customerId;
        const group = btn.closest(".skald-te-group");
        if (group?.classList.contains("is-collapsed")) {
          group.classList.remove("is-collapsed");
          group.querySelector(".skald-te-group-head")?.setAttribute("aria-expanded", "true");
        }
        if (cid) expandedTimeGroups.add(cid);
        list.querySelectorAll(`.skald-te-pick[data-customer-id="${cid}"]`).forEach((el) => {
          el.checked = true;
        });
      })
    );
    document.getElementById("skaldBillPicked")?.addEventListener("click", async () => {
      const ids = [...list.querySelectorAll(".skald-te-pick:checked")].map((el) => el.value);
      if (!ids.length) {
        alert(t("skaldSelectUnbilled"));
        return;
      }
      try {
        const inv = await api("/invoices/from-times", {
          method: "POST",
          body: JSON.stringify({ time_entry_ids: ids }),
        });
        setPanel("invoices");
        openInvoice(inv.id);
      } catch (err) {
        alert(err.message);
      }
    });
    const openTeEdit = (id) => {
      const e = entries.find((x) => x.id === id);
      if (e && !e.invoice_id) editTimeEntry(e, tasks, projects || [], articlesCache);
    };
    list.querySelectorAll(".skald-te-entry.is-editable").forEach((row) => {
      row.addEventListener("click", (ev) => {
        if (ev.target.closest("button, input, label, a")) return;
        openTeEdit(row.dataset.id);
      });
      row.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          if (ev.target.closest("button, input, label, a")) return;
          ev.preventDefault();
          openTeEdit(row.dataset.id);
        }
      });
    });
    list.querySelectorAll(".skald-edit-te").forEach((btn) =>
      btn.addEventListener("click", (ev) => {
        ev.stopPropagation();
        openTeEdit(btn.dataset.id);
      })
    );
    startTaskLiveTicker();
  }

  function editTimeEntry(e, tasks, projects, articles) {
    const drawerRoot = document.getElementById("drawerRoot");
    const task = tasks.find((x) => x.id === e.task_id);
    const title = e.title || task?.title || t("skaldEditTimeEntry");
    const serviceId = e.service_article_id || task?.service_article_id || "";
    if (e.customer_id) expandedTimeGroups.add(e.customer_id);
    document.getElementById("drawerTitle").textContent = title;
    document.getElementById("drawerBody").innerHTML = `
      <div class="skald-editor">
        <label class="skald-field"><span>${esc(t("skaldTaskTitle"))}</span>
          <input id="te_title" value="${esc(e.title || task?.title || "")}" /></label>
        <label class="skald-field"><span>${esc(t("skaldServiceRate"))}</span>
          <select id="te_service">${buildServiceOptionsHTML(articles, projects, e.project_id || task?.project_id || "", serviceId)}</select></label>
        <label class="skald-field"><span>${esc(t("skaldStartedAt"))}</span>
          <input type="datetime-local" id="te_start" value="${esc(toLocalInput(e.started_at))}" /></label>
        <label class="skald-field"><span>${esc(t("skaldStoppedAt"))}</span>
          <input type="datetime-local" id="te_stop" value="${esc(toLocalInput(e.stopped_at))}" /></label>
        <label class="skald-field"><span>${esc(t("skaldNote"))}</span>
          <input id="te_notes" value="${esc(e.notes || "")}" /></label>
        <div class="drawer-actions">
          <button type="button" class="btn btn-primary" id="te_save">${esc(t("skaldSave"))}</button>
          <button type="button" class="btn btn-danger" id="te_del">${esc(t("skaldDelete"))}</button>
        </div>
        <span id="te_status" class="meta"></span>
      </div>`;
    drawerRoot.classList.add("is-open");
    drawerRoot.setAttribute("aria-hidden", "false");
    if (serviceId) te_service.value = serviceId;
    document.getElementById("te_save").onclick = async () => {
      try {
        const start = new Date(te_start.value);
        const stop = new Date(te_stop.value);
        if (Number.isNaN(start.getTime()) || Number.isNaN(stop.getTime())) {
          throw new Error(t("skaldStartedAt") + " / " + t("skaldStoppedAt"));
        }
        if (!te_service.value) throw new Error(t("skaldPickService"));
        await api(`/time-entries/${e.id}`, {
          method: "PUT",
          body: JSON.stringify({
            id: e.id,
            task_id: e.task_id,
            service_article_id: te_service.value,
            title: te_title.value,
            started_at: start.toISOString(),
            stopped_at: stop.toISOString(),
            billable: e.billable !== false,
            notes: te_notes.value,
          }),
        });
        document.getElementById("closeDrawer")?.click();
        load();
      } catch (err) {
        document.getElementById("te_status").textContent = err.message;
      }
    };
    document.getElementById("te_del").onclick = async () => {
      if (!confirm(t("skaldConfirmDelete"))) return;
      try {
        await api(`/time-entries/${e.id}`, { method: "DELETE" });
        document.getElementById("closeDrawer")?.click();
        load();
      } catch (err) {
        document.getElementById("te_status").textContent = err.message;
      }
    };
  }

  function isServiceArticle(a) {
    if (!a) return false;
    if (a.kind === "service") return true;
    const u = NormalizeUnitClient(a.unit || "");
    return u === "HUR" || u === "DAY" || u === "MON";
  }

  function serviceOptionHTML(a, selectedId) {
    const sel = selectedId && a.id === selectedId ? " selected" : "";
    return `<option value="${esc(a.id)}"${sel}>${esc(a.description)} (${esc(a.unit_price)}/${esc(unitLabel(a.unit))})</option>`;
  }

  function buildServiceOptionsHTML(articles, projects, projectId, selectedId) {
    const services = (articles || []).filter(isServiceArticle);
    const proj = (projects || []).find((p) => p.id === projectId);
    const onProject = new Set(proj?.article_ids || []);
    const primary = [];
    const other = [];
    for (const a of services) {
      if (onProject.has(a.id)) primary.push(a);
      else other.push(a);
    }
    const sortByDesc = (x, y) => String(x.description || "").localeCompare(String(y.description || ""), undefined, { sensitivity: "base" });
    primary.sort(sortByDesc);
    other.sort(sortByDesc);
    let html = `<option value="">${esc(t("skaldPickService"))}</option>`;
    if (primary.length) {
      html += `<optgroup label="${esc(t("skaldServicesOnProject"))}">${primary.map((a) => serviceOptionHTML(a, selectedId)).join("")}</optgroup>`;
    }
    if (other.length) {
      html += `<optgroup label="${esc(t("skaldServicesOther"))}">${other.map((a) => serviceOptionHTML(a, selectedId)).join("")}</optgroup>`;
    }
    return html;
  }

  function showTaskTimer(task, projects, articles) {
    const drawerRoot = document.getElementById("drawerRoot");
    const proj = (projects || []).find((p) => p.id === task.project_id);
    const art = (articles || []).find((a) => a.id === task.service_article_id);
    const customerName =
      customersCache.find((c) => c.id === task.customer_id)?.name ||
      customersCache.find((c) => c.id === proj?.customer_id)?.name ||
      "";
    document.getElementById("drawerTitle").textContent = task.title || t("skaldNewTask");
    document.getElementById("drawerBody").innerHTML = `
      <div class="skald-editor">
        <p class="meta">${esc(t("skaldTaskReady"))}</p>
        ${taskMainHTML(task, customerName, art?.description || "")}
        <div class="skald-timer-panel" id="st_timer">
          ${taskControlsHTML(task)}
        </div>
        <span id="st_status" class="meta"></span>
      </div>`;
    drawerRoot.classList.add("is-open");
    drawerRoot.setAttribute("aria-hidden", "false");
    startTaskLiveTicker();

    const paint = (next) => {
      showTaskTimer(next, projects, articles);
      load();
    };
    bindTaskTimerActions(document.getElementById("st_timer"), {
      onAfter: paint,
      onComplete: () => {
        document.getElementById("closeDrawer")?.click();
        load();
      },
    });
  }

  const TASK_COMBO_STORE = "heimdall.skald.taskCombos.v2";
  const TASK_COMBO_MAX = 4;
  const TASK_COMBO_HALF_LIFE_DAYS = 10;
  const TASK_COMBO_FORGET_DAYS = 45;

  function taskLastActivityMs(task) {
    let latest = new Date(task.updated_at || task.created_at || 0).getTime();
    if (Number.isNaN(latest)) latest = 0;
    for (const seg of task.segments || []) {
      const a = new Date(seg.started_at).getTime();
      if (!Number.isNaN(a) && a > latest) latest = a;
      if (seg.stopped_at) {
        const b = new Date(seg.stopped_at).getTime();
        if (!Number.isNaN(b) && b > latest) latest = b;
      }
    }
    return latest;
  }

  function normalizeTaskTitle(title) {
    return String(title || "")
      .trim()
      .replace(/\s+/g, " ");
  }

  function taskComboKey(projectId, serviceId, title) {
    return `${projectId}\0${serviceId}\0${normalizeTaskTitle(title).toLowerCase()}`;
  }

  function readTaskComboStore() {
    try {
      const raw = localStorage.getItem(TASK_COMBO_STORE);
      if (!raw) return {};
      const parsed = JSON.parse(raw);
      return parsed && typeof parsed === "object" ? parsed : {};
    } catch (_) {
      return {};
    }
  }

  function writeTaskComboStore(map) {
    try {
      localStorage.setItem(TASK_COMBO_STORE, JSON.stringify(map));
    } catch (_) {
      /* ignore quota / private mode */
    }
  }

  function rememberTaskCombo(task) {
    const title = normalizeTaskTitle(task?.title);
    if (!task?.project_id || !task?.service_article_id || !title) return;
    const key = taskComboKey(task.project_id, task.service_article_id, title);
    const map = readTaskComboStore();
    const now = Date.now();
    const prev = map[key] || { count: 0, last_used: 0, title: "" };
    const activity = Math.max(taskLastActivityMs(task), now);
    map[key] = {
      project_id: task.project_id,
      service_article_id: task.service_article_id,
      title,
      count: Math.min(99, (Number(prev.count) || 0) + 1),
      last_used: Math.max(Number(prev.last_used) || 0, activity),
    };
    // Drop stale combos so the store stays lean and self-forgetting.
    for (const [k, v] of Object.entries(map)) {
      const days = (now - (Number(v.last_used) || 0)) / 86400000;
      if (days > TASK_COMBO_FORGET_DAYS || !normalizeTaskTitle(v.title)) delete map[k];
    }
    writeTaskComboStore(map);
  }

  function rankTaskCombos(tasks, projects, articles) {
    const projOk = new Set((projects || []).map((p) => p.id));
    const artById = new Map((articles || []).filter(isServiceArticle).map((a) => [a.id, a]));
    const map = new Map();

    const bump = (projectId, serviceId, when, title, weight) => {
      const normalized = normalizeTaskTitle(title);
      if (!projectId || !serviceId || !normalized) return;
      if (!projOk.has(projectId) || !artById.has(serviceId)) return;
      const key = taskComboKey(projectId, serviceId, normalized);
      let e = map.get(key);
      if (!e) {
        e = {
          project_id: projectId,
          service_article_id: serviceId,
          title: normalized,
          count: 0,
          last: 0,
        };
        map.set(key, e);
      }
      e.count += weight;
      if (when >= e.last) {
        e.last = when;
        e.title = normalized; // keep latest casing/spacing
      }
    };

    for (const task of tasks || []) {
      bump(task.project_id, task.service_article_id, taskLastActivityMs(task), task.title, 1);
    }

    // Local learning layer: recent starts reinforce combos beyond task history alone.
    const stored = readTaskComboStore();
    for (const v of Object.values(stored)) {
      bump(
        v.project_id,
        v.service_article_id,
        Number(v.last_used) || 0,
        v.title,
        Math.max(0.5, Number(v.count) || 0) * 0.35
      );
    }

    const now = Date.now();
    const scored = [];
    for (const e of map.values()) {
      const days = Math.max(0, (now - e.last) / 86400000);
      if (days > TASK_COMBO_FORGET_DAYS) continue;
      const score = e.count * Math.pow(0.5, days / TASK_COMBO_HALF_LIFE_DAYS);
      if (score <= 0) continue;
      const proj = (projects || []).find((p) => p.id === e.project_id);
      const art = artById.get(e.service_article_id);
      const customerName =
        proj?.customer_name ||
        customersCache.find((c) => c.id === proj?.customer_id)?.name ||
        "";
      scored.push({
        ...e,
        score,
        customer_name: customerName,
        project_name: proj?.name || e.project_id,
        service_name: art?.description || e.service_article_id,
      });
    }
    scored.sort((a, b) => b.score - a.score || b.last - a.last);
    if (!scored.length) return [];
    const best = scored[0].score;
    // Keep only combos that still matter relative to the current top set.
    return scored.filter((e) => e.score >= best * 0.12).slice(0, TASK_COMBO_MAX);
  }

  function taskComboSuggestionsHTML(combos) {
    if (!combos.length) return "";
    return `<div class="skald-combo-block">
      <span class="skald-combo-heading">${esc(t("skaldRecentCombos"))}</span>
      <p class="meta">${esc(t("skaldRecentCombosHint"))}</p>
      <div class="skald-combo-list">
        ${combos
          .map(
            (c) => `<div class="skald-combo-chip" role="button" tabindex="0"
              data-project-id="${esc(c.project_id)}"
              data-service-id="${esc(c.service_article_id)}"
              data-title="${esc(c.title || "")}">
            <div class="skald-combo-text skald-task-main">
              <span class="skald-task-customer">${esc(c.customer_name || c.project_name || "")}</span>
              <span class="skald-task-title">${esc(c.title)}</span>
              <span class="skald-task-service">${esc(c.service_name || "")}</span>
            </div>
            <button type="button" class="icon-btn skald-icon-btn is-primary skald-combo-go" data-project-id="${esc(c.project_id)}" data-service-id="${esc(c.service_article_id)}" data-title="${esc(c.title || "")}" aria-label="${esc(t("skaldQuickStartCombo"))}" title="${esc(t("skaldQuickStartCombo"))}">${iconPlay()}</button>
          </div>`
          )
          .join("")}
      </div>
    </div>`;
  }

  async function editTask(id, projects, articles) {
    const drawerRoot = document.getElementById("drawerRoot");
    const tasks = await api("/tasks").catch(() => []);
    const combos = rankTaskCombos(tasks, projects, articles);
    document.getElementById("drawerTitle").textContent = t("skaldNewTask");
    document.getElementById("drawerBody").innerHTML = `
      <div class="skald-editor">
        ${taskComboSuggestionsHTML(combos)}
        <label class="skald-field"><span>${esc(t("skaldProject"))}</span>
          <select id="st_project">
            <option value="">${esc(t("skaldPickProject"))}</option>
            ${(projects || [])
              .map((p) => `<option value="${esc(p.id)}">${esc(p.name)}</option>`)
              .join("")}
          </select></label>
        <label class="skald-field"><span>${esc(t("skaldServiceRate"))}</span>
          <select id="st_service">${buildServiceOptionsHTML(articles, projects, "", "")}</select></label>
        <label class="skald-field"><span>${esc(t("skaldTaskTitle"))}</span><input id="st_title" /></label>
        <div class="drawer-actions">
          <button type="button" class="btn btn-primary" id="st_save">${esc(t("skaldSave"))}</button>
        </div>
        <span id="st_status" class="meta"></span>
      </div>`;
    drawerRoot.classList.add("is-open");
    drawerRoot.setAttribute("aria-hidden", "false");

    const refreshServices = () => {
      const prev = st_service.value;
      const pid = st_project.value;
      st_service.innerHTML = buildServiceOptionsHTML(articles, projects, pid, prev);
      const proj = (projects || []).find((p) => p.id === pid);
      const onProj = (proj?.article_ids || []).filter((aid) => {
        const a = (articles || []).find((x) => x.id === aid);
        return a && isServiceArticle(a);
      });
      if (pid && onProj.length && (!prev || !onProj.includes(prev))) {
        st_service.value = onProj[0];
      }
    };
    document.getElementById("st_project").onchange = refreshServices;

    const applyCombo = (projectId, serviceId, title) => {
      st_project.value = projectId || "";
      refreshServices();
      if (serviceId) st_service.value = serviceId;
      if (title) st_title.value = title;
      st_title.focus();
      st_title.select?.();
    };

    const createFromCombo = async (projectId, serviceId, title) => {
      const art = (articles || []).find((a) => a.id === serviceId);
      const finalTitle = String(title || art?.description || "").trim();
      if (!projectId || !serviceId || !finalTitle) {
        applyCombo(projectId, serviceId, finalTitle);
        document.getElementById("st_status").textContent = t("skaldTaskTitle");
        return;
      }
      try {
        const created = await api("/tasks", {
          method: "POST",
          body: JSON.stringify({
            project_id: projectId,
            service_article_id: serviceId,
            title: finalTitle,
            status: "open",
          }),
        });
        const started = await api(`/tasks/${created.id}/start`, { method: "POST", body: "{}" });
        rememberTaskCombo(started);
        document.getElementById("closeDrawer")?.click();
        load();
      } catch (err) {
        document.getElementById("st_status").textContent = err.message;
      }
    };

    document.querySelectorAll(".skald-combo-chip").forEach((chip) => {
      const fill = () => applyCombo(chip.dataset.projectId, chip.dataset.serviceId, chip.dataset.title);
      chip.addEventListener("click", (ev) => {
        if (ev.target.closest(".skald-combo-go")) return;
        fill();
      });
      chip.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" || ev.key === " ") {
          if (ev.target.closest(".skald-combo-go")) return;
          ev.preventDefault();
          fill();
        }
      });
    });
    document.querySelectorAll(".skald-combo-go").forEach((btn) =>
      btn.addEventListener("click", (ev) => {
        ev.stopPropagation();
        createFromCombo(btn.dataset.projectId, btn.dataset.serviceId, btn.dataset.title);
      })
    );

    document.getElementById("st_save").onclick = async () => {
      try {
        const created = await api("/tasks", {
          method: "POST",
          body: JSON.stringify({
            project_id: st_project.value,
            service_article_id: st_service.value,
            title: st_title.value,
            status: "open",
          }),
        });
        rememberTaskCombo(created);
        showTaskTimer(created, projects, articles);
        load();
      } catch (err) {
        document.getElementById("st_status").textContent = err.message;
      }
    };
  }

  async function openEntity(entity, id) {
    if (!id) return;
    const panelMap = {
      invoice: "invoices",
      customer: "customers",
      project: "projects",
      article: "articles",
      task: "time",
      time: "time",
    };
    panel = panelMap[entity] || "invoices";
    syncChrome(true);
    await load();
    try {
      if (entity === "invoice") {
        await openInvoice(id);
        return;
      }
      if (entity === "customer") {
        await editCustomer(id);
        return;
      }
      if (entity === "project") {
        await editProject(id);
        return;
      }
      if (entity === "article") {
        await editArticle(id);
        return;
      }
      if (entity === "task") {
        const task = await api(`/tasks/${id}`);
        const [projects, articles] = await Promise.all([api("/projects"), api("/articles")]);
        articlesCache = articles || [];
        if (task.status === "done") await editTask(id, projects || [], articles || []);
        else showTaskTimer(task, projects || [], articles || []);
        return;
      }
      if (entity === "time") {
        const entries = await api("/time-entries");
        const e = (entries || []).find((x) => x.id === id);
        if (!e) throw new Error("time entry not found");
        const [tasks, projects, articles] = await Promise.all([
          api("/tasks"),
          api("/projects"),
          api("/articles"),
        ]);
        articlesCache = articles || [];
        editTimeEntry(e, tasks || [], projects || [], articles || []);
      }
    } catch (err) {
      const list = document.getElementById("list");
      if (list) {
        const note = document.createElement("p");
        note.className = "empty";
        note.textContent = err.message || String(err);
        list.prepend(note);
      }
    }
  }

  window.HeimdallSkald = {
    load,
    setPanel,
    syncChrome,
    openInvoice,
    openEntity,
    isEditing: () => editorOpen,
  };
})();
