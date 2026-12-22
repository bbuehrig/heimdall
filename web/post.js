(() => {
  let lastSettings = null;
  let postTab = "receipts";
  let selectedReceipt = "";

  function lines(value) {
    return String(value || "")
      .split(/\n|,/)
      .map((s) => s.trim())
      .filter(Boolean);
  }

  function mailboxHTML(mb, idx) {
    const port = mb.port || (mb.tls === false ? 143 : 993);
    const passPh = mb.password_set ? t("smtpPasswordKeep") : "";
    return `<div class="post-mailbox" data-post-mailbox="${idx}">
      <input type="hidden" data-mb="id" value="${escapeHtml(mb.id || "")}" />
      <div class="settings-skald-grid">
        <label class="settings-field"><span>${escapeHtml(t("postMailboxName"))}</span>
          <input data-mb="name" value="${escapeHtml(mb.name || "")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("smtpHost"))}</span>
          <input data-mb="host" value="${escapeHtml(mb.host || "")}" autocomplete="off" /></label>
        <label class="settings-field"><span>${escapeHtml(t("smtpPort"))}</span>
          <input data-mb="port" type="number" min="1" max="65535" value="${escapeHtml(String(port))}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("smtpUser"))}</span>
          <input data-mb="user" value="${escapeHtml(mb.user || "")}" autocomplete="username" /></label>
        <label class="settings-field"><span>${escapeHtml(t("smtpPassword"))}</span>
          <input data-mb="password" type="password" value="" placeholder="${escapeHtml(passPh)}" autocomplete="new-password" /></label>
        <label class="settings-field"><span>${escapeHtml(t("postInbox"))}</span>
          <input data-mb="inbox" value="${escapeHtml(mb.inbox || "INBOX")}" /></label>
      </div>
      <label class="settings-check"><input data-mb="tls" type="checkbox" ${mb.tls !== false ? "checked" : ""} /><span>${escapeHtml(t("postTLS"))}</span></label>
      <label class="settings-check"><input data-mb="enabled" type="checkbox" ${mb.enabled !== false ? "checked" : ""} /><span>${escapeHtml(t("postMailboxEnabled"))}</span></label>
    </div>`;
  }

  function ruleHTML(rule, idx) {
    const action = rule.action || "overview";
    return `<div class="post-rule" data-post-rule="${idx}">
      <input type="hidden" data-rule="id" value="${escapeHtml(rule.id || "")}" />
      <div class="settings-skald-grid">
        <label class="settings-field"><span>${escapeHtml(t("imapRuleName"))}</span>
          <input data-rule="name" value="${escapeHtml(rule.name || "")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapRuleFrom"))}</span>
          <input data-rule="from" value="${escapeHtml(rule.from || "")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapRuleDomain"))}</span>
          <input data-rule="domain" value="${escapeHtml(rule.domain || "")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapRuleSubject"))}</span>
          <input data-rule="subject" value="${escapeHtml(rule.subject || "")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapRuleBody"))}</span>
          <input data-rule="body" value="${escapeHtml(rule.body || "")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapRuleAction"))}</span>
          <select data-rule="action">
            <option value="file" ${action === "file" ? "selected" : ""}>${escapeHtml(t("imapRuleActionFile"))}</option>
            <option value="delete" ${action === "delete" ? "selected" : ""}>${escapeHtml(t("imapRuleActionDelete"))}</option>
            <option value="overview" ${action === "overview" ? "selected" : ""}>${escapeHtml(t("imapRuleActionOverview"))}</option>
          </select></label>
        <label class="settings-field"><span>${escapeHtml(t("imapRuleFolder"))}</span>
          <input data-rule="folder" value="${escapeHtml(rule.folder || "")}" /></label>
      </div>
      <label class="settings-check"><input data-rule="enabled" type="checkbox" ${rule.enabled !== false ? "checked" : ""} /><span>${escapeHtml(t("imapRuleEnabled"))}</span></label>
      <label class="settings-check"><input data-rule="else_overview" type="checkbox" ${rule.else_overview ? "checked" : ""} /><span>${escapeHtml(t("imapRuleElseOverview"))}</span></label>
      <button type="button" class="btn" data-rule-remove="${idx}">${escapeHtml(t("imapRuleRemove"))}</button>
    </div>`;
  }

  function settingsHTML(st) {
    lastSettings = st || {};
    const s = lastSettings;
    const dirs = s.dirs || {};
    const folders = s.folders || {};
    const boxes = Array.isArray(s.mailboxes) ? s.mailboxes : [];
    const rules = Array.isArray(s.rules) ? s.rules : [];
    return `
      <h4>${escapeHtml(t("imapHeading"))}</h4>
      <p class="meta">${escapeHtml(t("imapSettingsHint"))}</p>
      <label class="settings-check"><input type="checkbox" id="set_imap_enabled" ${s.enabled ? "checked" : ""} /><span>${escapeHtml(t("imapEnabled"))}</span></label>
      <label class="settings-check"><input type="checkbox" id="set_imap_mailcopy" ${s.save_mail_copy !== false ? "checked" : ""} /><span>${escapeHtml(t("imapSaveMailCopy"))}</span></label>
      <div class="settings-skald-grid">
        <label class="settings-field"><span>${escapeHtml(t("imapPollEvery"))}</span>
          <input id="set_imap_poll" value="${escapeHtml(s.poll_every || "5m")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapDirRoot"))}</span>
          <input id="set_imap_dir_root" value="${escapeHtml(dirs.root || "Mail")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapDirReceipts"))}</span>
          <input id="set_imap_dir_receipts" value="${escapeHtml(dirs.receipts || "Belege")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapDirReceiptMails"))}</span>
          <input id="set_imap_dir_receipt_mails" value="${escapeHtml(dirs.receipt_mails || "Belege/Mails")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapFolderReceipts"))}</span>
          <input id="set_imap_folder_receipts" value="${escapeHtml(folders.receipts || "Belege")}" /></label>
        <label class="settings-field"><span>${escapeHtml(t("imapFolderDelete"))}</span>
          <input id="set_imap_folder_delete" value="${escapeHtml(folders.delete || "Gelöscht")}" /></label>
      </div>
      <p class="meta">${escapeHtml(t("imapReceiptHint"))}</p>
      <h4>${escapeHtml(t("imapRules"))}</h4>
      <p class="meta">${escapeHtml(t("imapRulesHint"))}</p>
      <div id="imapRuleList">${rules.map(ruleHTML).join("")}</div>
      <div class="drawer-actions settings-actions">
        <button type="button" class="btn" id="imapAddRule">${escapeHtml(t("imapAddRule"))}</button>
      </div>
      <h4>${escapeHtml(t("imapMailboxes"))}</h4>
      <div id="imapMailboxList">${boxes.map(mailboxHTML).join("")}</div>
      <div class="drawer-actions settings-actions">
        <button type="button" class="btn" id="imapAddMailbox">${escapeHtml(t("imapAddMailbox"))}</button>
      </div>`;
  }

  function collectRules() {
    const list = document.getElementById("imapRuleList");
    if (!list) return null;
    return [...list.querySelectorAll("[data-post-rule]")].map((el) => ({
      id: el.querySelector('[data-rule="id"]')?.value || "",
      name: (el.querySelector('[data-rule="name"]')?.value || "").trim(),
      from: (el.querySelector('[data-rule="from"]')?.value || "").trim(),
      domain: (el.querySelector('[data-rule="domain"]')?.value || "").trim(),
      subject: (el.querySelector('[data-rule="subject"]')?.value || "").trim(),
      body: (el.querySelector('[data-rule="body"]')?.value || "").trim(),
      action: el.querySelector('[data-rule="action"]')?.value || "overview",
      folder: (el.querySelector('[data-rule="folder"]')?.value || "").trim(),
      enabled: !!el.querySelector('[data-rule="enabled"]')?.checked,
      else_overview: !!el.querySelector('[data-rule="else_overview"]')?.checked,
    }));
  }

  function collectSettings() {
    const mailboxes = [...document.querySelectorAll("[data-post-mailbox]")].map((el) => ({
      id: el.querySelector('[data-mb="id"]')?.value || "",
      name: (el.querySelector('[data-mb="name"]')?.value || "").trim(),
      host: (el.querySelector('[data-mb="host"]')?.value || "").trim(),
      port: Number(el.querySelector('[data-mb="port"]')?.value || 993),
      user: (el.querySelector('[data-mb="user"]')?.value || "").trim(),
      password: el.querySelector('[data-mb="password"]')?.value || "",
      inbox: (el.querySelector('[data-mb="inbox"]')?.value || "INBOX").trim(),
      tls: !!el.querySelector('[data-mb="tls"]')?.checked,
      enabled: !!el.querySelector('[data-mb="enabled"]')?.checked,
    }));
    const prev = lastSettings || {};
    const out = {
      ...prev,
      enabled: !!document.getElementById("set_imap_enabled")?.checked,
      save_mail_copy: !!document.getElementById("set_imap_mailcopy")?.checked,
      poll_every: (document.getElementById("set_imap_poll")?.value || "5m").trim(),
      dirs: {
        ...(prev.dirs || {}),
        root: (document.getElementById("set_imap_dir_root")?.value || "Mail").trim(),
        receipts: (document.getElementById("set_imap_dir_receipts")?.value || "Belege").trim(),
        receipt_mails: (document.getElementById("set_imap_dir_receipt_mails")?.value || "Belege/Mails").trim(),
      },
      folders: {
        ...(prev.folders || {}),
        receipts: (document.getElementById("set_imap_folder_receipts")?.value || "Belege").trim(),
        delete: (document.getElementById("set_imap_folder_delete")?.value || "Gelöscht").trim(),
      },
      mailboxes,
    };
    const rules = collectRules();
    if (rules) out.rules = rules;
    return out;
  }

  function resultLabel(entry) {
    const key = "postResult_" + (entry.result || entry.action || "");
    return t(key) || entry.result || entry.action || "";
  }

  function journalTable(journal) {
    const rows = (journal || [])
      .map((e) => {
        const paths = (e.paths || []).map((p) => escapeHtml(p)).join("<br>");
        const err = e.error ? `<div class="meta">${escapeHtml(e.error)}</div>` : "";
        const when = e.date
          ? new Date(e.date).toLocaleString(undefined, { dateStyle: "short", timeStyle: "short" })
          : "";
        const rule = e.rule ? `<div>${escapeHtml(e.rule)}</div>` : "";
        const result = `<div class="meta">${escapeHtml(resultLabel(e))}</div>`;
        return `<tr>
          <td data-label="${escapeHtml(t("postColDate"))}">${escapeHtml(when)}</td>
          <td data-label="${escapeHtml(t("postColMail"))}">
            <button type="button" class="post-open-mail" data-journal-open="${escapeHtml(e.id)}">${escapeHtml(e.subject || t("postNoSubject"))}</button>
            <div class="meta">${escapeHtml(e.from || "")}</div>
          </td>
          <td data-label="${escapeHtml(t("postColRuleResult"))}">${rule}${result}${err}</td>
          <td data-label="${escapeHtml(t("postColPaths"))}">${paths}</td>
        </tr>`;
      })
      .join("");
    return `<div class="post-journal">
      <table>
        <thead><tr>
          <th>${escapeHtml(t("postColDate"))}</th>
          <th>${escapeHtml(t("postColMail"))}</th>
          <th>${escapeHtml(t("postColRuleResult"))}</th>
          <th>${escapeHtml(t("postColPaths"))}</th>
        </tr></thead>
        <tbody>${rows || `<tr><td colspan="4" class="meta">${escapeHtml(t("postJournalEmpty"))}</td></tr>`}</tbody>
      </table>
    </div>`;
  }

  function bindJournal(root) {
    root.querySelectorAll("[data-journal-open]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        try {
          await fetchJSON(`/api/post/journal/${encodeURIComponent(btn.dataset.journalOpen)}/open`, { method: "POST", body: "{}" });
        } catch (err) {
          const st = document.getElementById("postFetchStatus");
          if (st) st.textContent = err.message || String(err);
        }
      });
    });
  }

  function bindFetch() {
    document.getElementById("postFetchBtn")?.addEventListener("click", async () => {
      const btn = document.getElementById("postFetchBtn");
      const rulesBtn = document.getElementById("postApplyRulesBtn");
      const st = document.getElementById("postFetchStatus");
      if (btn) btn.disabled = true;
      if (rulesBtn) rulesBtn.disabled = true;
      if (st) st.textContent = t("postFetching");
      try {
        const res = await fetchJSON("/api/post/fetch", { method: "POST", body: "{}" });
        if (st) st.textContent = t("postFetched", { count: String(res.processed || 0) });
        await load();
      } catch (err) {
        if (st) st.textContent = err.message || String(err);
      } finally {
        if (btn) btn.disabled = false;
        if (rulesBtn) rulesBtn.disabled = false;
      }
    });
    document.getElementById("postApplyRulesBtn")?.addEventListener("click", async () => {
      const btn = document.getElementById("postApplyRulesBtn");
      const fetchBtn = document.getElementById("postFetchBtn");
      const st = document.getElementById("postFetchStatus");
      if (btn) btn.disabled = true;
      if (fetchBtn) fetchBtn.disabled = true;
      if (st) st.textContent = t("postApplyingRules");
      try {
        const res = await fetchJSON("/api/post/rules/apply", { method: "POST", body: "{}" });
        if (st) st.textContent = t("postRulesApplied", { count: String(res.processed || 0) });
        await load();
      } catch (err) {
        if (st) st.textContent = err.message || String(err);
      } finally {
        if (btn) btn.disabled = false;
        if (fetchBtn) fetchBtn.disabled = false;
      }
    });
  }

  function bindTabs() {
    document.querySelectorAll("[data-post-tab]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        postTab = btn.dataset.postTab || "journal";
        await load();
      });
    });
  }

  async function renderReceipts(host) {
    const list = await fetchJSON("/api/post/receipts");
    if (!selectedReceipt && list[0]) selectedReceipt = list[0].id;
    if (selectedReceipt && !list.some((item) => item.id === selectedReceipt)) {
      selectedReceipt = list[0]?.id || "";
    }
    const items = (list || [])
      .map((item) => {
        const when = item.date ? new Date(item.date).toLocaleString(undefined, { dateStyle: "short", timeStyle: "short" }) : "";
        const active = item.id === selectedReceipt ? " is-active" : "";
        return `<button type="button" class="post-receipt-item${active}" data-receipt-id="${escapeHtml(item.id)}">
          <strong>${escapeHtml(item.subject || t("postNoSubject"))}</strong>
          <span class="meta">${escapeHtml(item.from || "")} · ${escapeHtml(when)}</span>
        </button>`;
      })
      .join("");
    host.innerHTML = `<div class="post-receipts">
      <div class="post-receipt-list">${items || `<p class="meta">${escapeHtml(t("postReceiptsEmpty"))}</p>`}</div>
      <div class="post-receipt-detail" id="postReceiptDetail"><p class="meta">${escapeHtml(t("postReceiptPick"))}</p></div>
    </div>`;
    host.querySelectorAll("[data-receipt-id]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        selectedReceipt = btn.dataset.receiptId || "";
        host.querySelectorAll("[data-receipt-id]").forEach((el) => el.classList.toggle("is-active", el === btn));
        await showReceiptDetail(selectedReceipt);
      });
    });
    if (selectedReceipt) await showReceiptDetail(selectedReceipt);
  }

  function wrapMailHTML(html) {
    const body = String(html || "");
    return `<!DOCTYPE html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><base target="_blank" rel="noopener noreferrer"><style>
      html,body{margin:0;padding:0;background:#fff;color:#152018;}
      body{padding:12px;font:14px/1.45 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;word-wrap:break-word;overflow-wrap:anywhere;}
      img,table{max-width:100%;height:auto;}
      a{color:#0b57d0;}
    </style></head><body>${body}</body></html>`;
  }

  async function showReceiptDetail(id) {
    const box = document.getElementById("postReceiptDetail");
    if (!box || !id) return;
    box.innerHTML = `<p class="meta">${escapeHtml(t("loading"))}</p>`;
    try {
      const item = await fetchJSON(`/api/post/receipts/${encodeURIComponent(id)}`);
      const files = (item.attachments || [])
        .map((att) => {
          const src = `/api/post/receipts/${encodeURIComponent(id)}/file/${att.index}`;
          const type = String(att.content_type || "");
          if (type.includes("pdf") || String(att.filename || "").toLowerCase().endsWith(".pdf")) {
            return `<iframe class="post-receipt-preview" src="${src}" title="${escapeHtml(att.filename || "PDF")}"></iframe>`;
          }
          if (type.startsWith("image/")) {
            return `<img class="post-receipt-preview" src="${src}" alt="${escapeHtml(att.filename || "")}" />`;
          }
          return `<p><a href="${src}" target="_blank" rel="noopener">${escapeHtml(att.filename || "file")}</a></p>`;
        })
        .join("");
      const hasHTML = Boolean(String(item.html || "").trim());
      box.innerHTML = `
        <div class="post-receipt-actions">
          <button type="button" class="post-yes" id="postReceiptConfirm" title="${escapeHtml(t("postReceiptConfirm"))}" aria-label="${escapeHtml(t("postReceiptConfirm"))}">✓</button>
          <button type="button" class="post-no" id="postReceiptReject" title="${escapeHtml(t("postReceiptReject"))}" aria-label="${escapeHtml(t("postReceiptReject"))}">✕</button>
        </div>
        <button type="button" class="post-open-mail" id="postReceiptOpen">${escapeHtml(item.subject || t("postNoSubject"))}</button>
        <div class="meta">${escapeHtml(item.from || "")}</div>
        ${hasHTML
          ? `<iframe class="post-receipt-html" sandbox="" referrerpolicy="no-referrer" title="${escapeHtml(item.subject || "mail")}"></iframe>`
          : `<pre class="post-receipt-body">${escapeHtml(item.text || "")}</pre>`}
        ${files || `<p class="meta">${escapeHtml(t("postReceiptNoFile"))}</p>`}`;
      const htmlFrame = box.querySelector(".post-receipt-html");
      if (htmlFrame && hasHTML) {
        htmlFrame.srcdoc = wrapMailHTML(item.html);
      }
      document.getElementById("postReceiptOpen")?.addEventListener("click", async () => {
        await fetchJSON(`/api/post/receipts/${encodeURIComponent(id)}/open`, { method: "POST", body: "{}" });
      });
      document.getElementById("postReceiptConfirm")?.addEventListener("click", async () => {
        await fetchJSON(`/api/post/receipts/${encodeURIComponent(id)}/confirm`, { method: "POST", body: "{}" });
        selectedReceipt = "";
        await load();
      });
      document.getElementById("postReceiptReject")?.addEventListener("click", async () => {
        await fetchJSON(`/api/post/receipts/${encodeURIComponent(id)}/reject`, { method: "POST", body: "{}" });
        selectedReceipt = "";
        await load();
      });
    } catch (err) {
      box.innerHTML = `<p class="empty">${escapeHtml(err.message || String(err))}</p>`;
    }
  }

  async function load() {
    const list = document.getElementById("list");
    if (!list) return;
    list.classList.remove("is-folders", "is-columns");
    list.innerHTML = `<p class="empty">${escapeHtml(t("loading"))}</p>`;
    try {
      const [status, journal] = await Promise.all([
        fetchJSON("/api/post/status"),
        fetchJSON("/api/post/journal?limit=200"),
      ]);
      const boxes = (status.mailboxes || [])
        .map((mb) => {
          const err = mb.last_error ? ` · ${escapeHtml(mb.last_error)}` : "";
          const when = mb.last_fetch ? ` · ${escapeHtml(new Date(mb.last_fetch).toLocaleString())}` : "";
          return `<li><strong>${escapeHtml(mb.name || mb.id)}</strong> · ${escapeHtml(t("postInbox"))} ${escapeHtml(String(mb.inbox || 0))}${when}${err}</li>`;
        })
        .join("");
      list.innerHTML = `
        <div class="post-toolbar">
          <button type="button" class="btn" id="postFetchBtn">${escapeHtml(t("postFetchNow"))}</button>
          <button type="button" class="btn" id="postApplyRulesBtn">${escapeHtml(t("postApplyRules"))}</button>
          <span class="meta" id="postFetchStatus">${escapeHtml(status.enabled ? t("postEnabled") : t("postDisabled"))}</span>
        </div>
        <ul class="post-status">${boxes || `<li class="meta">${escapeHtml(t("postNoMailbox"))}</li>`}</ul>
        <div class="post-tabs">
          <button type="button" class="btn${postTab === "receipts" ? " is-active" : ""}" data-post-tab="receipts">${escapeHtml(t("postTabReceipts"))}</button>
          <button type="button" class="btn${postTab === "journal" ? " is-active" : ""}" data-post-tab="journal">${escapeHtml(t("postTabJournal"))}</button>
        </div>
        <div id="postPane"></div>`;
      bindFetch();
      bindTabs();
      const pane = document.getElementById("postPane");
      if (postTab === "journal") {
        pane.innerHTML = journalTable(journal);
        bindJournal(pane);
      } else {
        await renderReceipts(pane);
      }
    } catch (err) {
      list.innerHTML = `<p class="empty">${escapeHtml(err.message || String(err))}</p>`;
    }
  }

  document.addEventListener("click", (ev) => {
    const add = ev.target.closest?.("#imapAddRule");
    if (add) {
      const list = document.getElementById("imapRuleList");
      if (!list) return;
      const idx = list.querySelectorAll("[data-post-rule]").length;
      list.insertAdjacentHTML("beforeend", ruleHTML({ enabled: true, action: "file", else_overview: false }, idx));
      return;
    }
    const remove = ev.target.closest?.("[data-rule-remove]");
    if (remove) {
      remove.closest("[data-post-rule]")?.remove();
    }
  });

  window.HeimdallPost = { settingsHTML, collectSettings, load, mailboxHTML };
})();
