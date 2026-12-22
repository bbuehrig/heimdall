#!/usr/bin/env python3
"""Capture handbook screenshots against a demo Heimdall on :8788 (fake data only).

Prereq:
  1) python3 scripts/seed-docs-demo-data.py
  2) ./bin/heimdall -config /tmp/heimdall-demo-config.yaml
  3) venv with playwright; Google Chrome is preferred because PDF iframes
     stay blank in Playwright's bundled Chromium headless shell.
"""
from pathlib import Path
from playwright.sync_api import sync_playwright

OUT = Path(__file__).resolve().parents[1] / "docs" / "images"
BASE = "http://127.0.0.1:8788"
OUT.mkdir(parents=True, exist_ok=True)


def shot(page, name: str, wait_ms: int = 600) -> None:
    page.wait_for_timeout(wait_ms)
    page.screenshot(path=str(OUT / name))
    print("wrote", name)


def launch_browser(playwright):
    try:
        return playwright.chromium.launch(channel="chrome", headless=True)
    except Exception as err:
        print("chrome channel unavailable, falling back to chromium:", err)
        return playwright.chromium.launch(headless=True)


def set_folder_mode(page, mode: str) -> None:
    page.locator(f'[data-folder-mode="{mode}"]').click()
    page.wait_for_timeout(700)


with sync_playwright() as p:
    browser = launch_browser(p)
    page = browser.new_page(
        viewport={"width": 1440, "height": 900},
        device_scale_factor=2,
        locale="de-DE",
    )
    page.add_init_script(
        """
        localStorage.setItem('heimdall_locale', 'de');
        localStorage.removeItem('heimdall_ui_state');
        """
    )
    page.goto(BASE + "/", wait_until="networkidle", timeout=60000)
    page.wait_for_timeout(1500)

    # 02 Folders — Contents (default)
    page.locator('[data-view="folders"]').click()
    page.wait_for_timeout(800)
    set_folder_mode(page, "browse")
    page.wait_for_selector(".folder-row, .doc-row", timeout=20000)
    shot(page, "02-folders.png")

    # 14 Folders — Columns
    set_folder_mode(page, "columns")
    page.wait_for_timeout(900)
    shot(page, "14-folders-columns.png")

    # 01 Folders — Latest (formerly Activity)
    set_folder_mode(page, "recent")
    page.wait_for_selector(".doc-row", timeout=20000)
    shot(page, "01-activity.png", 800)

    # 03 Search (type filters above field; Everywhere includes files)
    page.fill("#searchInput", "type:invoice")
    page.keyboard.press("Enter")
    page.wait_for_timeout(2200)
    shot(page, "03-search.png")
    page.fill("#searchInput", "")
    page.keyboard.press("Escape")
    page.wait_for_timeout(400)

    page.locator('[data-view="folders"]').click()
    set_folder_mode(page, "recent")
    page.wait_for_timeout(500)

    # 05 Document drawer
    if page.locator(".doc-row:has-text('Rechnung') .info-btn").count() > 0:
        page.locator(".doc-row:has-text('Rechnung') .info-btn").first.click()
    else:
        page.locator(".doc-row .info-btn").first.click()
    page.wait_for_selector("#drawerRoot.is-open #drawerBody", timeout=20000)
    shot(page, "05-document.png", 900)
    page.locator("#closeDrawer").click()
    page.wait_for_timeout(400)

    # 06 Archive
    page.locator('[data-view="archive"]').click()
    page.wait_for_selector(".doc-row, .empty, #archiveRulesPreviewBtn", timeout=20000)
    shot(page, "06-archive.png", 900)

    # 15 Mail — receipts (taller so HTML mail + PDF preview both fit)
    page.locator('[data-view="post"]').click()
    page.wait_for_selector(".post-receipt-item, .post-receipts", timeout=20000)
    page.wait_for_selector(".post-receipt-preview, .post-receipt-html, .post-receipt-body", timeout=20000)
    page.set_viewport_size({"width": 1440, "height": 1200})
    shot(page, "15-post-receipts.png", 2200)
    page.set_viewport_size({"width": 1440, "height": 900})

    # 16 Mail — journal
    page.locator('[data-post-tab="journal"]').click()
    page.wait_for_selector(".post-journal table", timeout=20000)
    shot(page, "16-post-journal.png", 900)

    # 07 Settings — E-mail (SMTP + IMAP)
    page.locator("#settingsBtn").click()
    page.wait_for_selector("#drawerRoot.is-open #localeSelect", timeout=20000)
    page.locator('[data-settings-tab="mail"]').click()
    page.wait_for_selector("#imapRuleList, #set_imap_enabled", timeout=20000)
    page.wait_for_timeout(500)
    shot(page, "07-settings.png", 800)
    page.evaluate(
        """() => {
          const rule = document.querySelector('#imapRuleList [data-post-rule]');
          if (rule) rule.scrollIntoView({ block: 'start' });
        }"""
    )
    page.wait_for_timeout(400)
    shot(page, "17-settings-mail-rules.png", 700)
    page.evaluate(
        """() => {
          const box = document.getElementById('imapMailboxList');
          if (box) box.scrollIntoView({ block: 'start' });
        }"""
    )
    page.wait_for_timeout(400)
    shot(page, "18-settings-mailboxes.png", 700)
    page.locator("#closeDrawer").click()
    page.wait_for_timeout(400)

    # 04 Contextual help from Mail
    page.locator('[data-view="post"]').click()
    page.wait_for_timeout(600)
    page.locator("#helpBtn").click()
    page.wait_for_selector("#help-post, .help-doc, .help-context", timeout=20000)
    page.evaluate(
        """() => {
          const target = document.getElementById('help-post');
          if (target) target.scrollIntoView({ block: 'start' });
        }"""
    )
    shot(page, "04-help.png", 900)
    page.locator("#closeDrawer").click()
    page.wait_for_timeout(400)

    # --- SKALD ---
    page.locator('[data-view="skald"]').click()
    page.wait_for_selector("#skaldChrome:not([hidden])", timeout=20000)
    page.wait_for_timeout(1200)

    page.locator('#skaldChrome [data-skald-panel="invoices"]').click()
    page.wait_for_timeout(1000)
    shot(page, "08-skald-invoices.png")

    page.locator('#skaldChrome [data-skald-panel="time"]').click()
    page.wait_for_timeout(1200)
    shot(page, "09-skald-time.png")

    page.locator('#skaldChrome [data-skald-panel="projects"]').click()
    page.wait_for_timeout(1000)
    shot(page, "10-skald-projects.png")

    page.locator('#skaldChrome [data-skald-panel="customers"]').click()
    page.wait_for_timeout(1000)
    shot(page, "11-skald-customers.png")

    page.locator('#skaldChrome [data-skald-panel="articles"]').click()
    page.wait_for_timeout(1000)
    shot(page, "12-skald-articles.png")

    # Invoice editor (draft)
    page.locator('#skaldChrome [data-skald-panel="invoices"]').click()
    page.wait_for_timeout(800)
    draft_row = page.locator(".skald-inv-row", has_text="Entwurf")
    target = draft_row.first if draft_row.count() > 0 else page.locator(".skald-inv-row").first
    if page.locator(".skald-inv-row").count() > 0:
        target.click()
        page.wait_for_selector(".skald-editor-group", timeout=20000)
        page.wait_for_timeout(1500)
        shot(page, "13-skald-invoice-editor.png", 800)
        page.locator("#skaldEditorBack").click()
        page.wait_for_timeout(500)

    browser.close()

for f in sorted(OUT.glob("*.png")):
    print(f.name, f.stat().st_size)
