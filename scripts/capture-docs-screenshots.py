#!/usr/bin/env python3
"""Capture handbook screenshots against a demo Heimdall on :8788 (fake data only).

Prereq:
  1) python3 scripts/seed-docs-demo-data.py
  2) ./bin/heimdall -config /tmp/heimdall-demo-config.yaml
     (or: go run ./cmd/heimdall -config /tmp/heimdall-demo-config.yaml)
  3) pip/venv with playwright + browsers
"""
from pathlib import Path
from playwright.sync_api import sync_playwright

OUT = Path("/Users/bbu/projects/github/heimdall/docs/images")
BASE = "http://127.0.0.1:8788"
OUT.mkdir(parents=True, exist_ok=True)

with sync_playwright() as p:
    browser = p.chromium.launch(headless=True)
    page = browser.new_page(
        viewport={"width": 1440, "height": 900},
        device_scale_factor=2,
    )
    page.add_init_script(
        """
        localStorage.setItem('heimdall_locale', 'de');
        localStorage.removeItem('heimdall_ui_state');
        """
    )
    page.goto(BASE + "/", wait_until="networkidle", timeout=60000)
    page.wait_for_timeout(1500)

    # Default is folders — capture that first
    page.locator('[data-view="folders"]').click()
    page.wait_for_timeout(1000)
    page.wait_for_selector(".folder-row, .doc-row", timeout=20000)
    page.wait_for_timeout(500)
    page.screenshot(path=str(OUT / "02-folders.png"))

    # Activity
    page.locator('[data-view="stream"]').click()
    page.wait_for_selector(".doc-row", timeout=20000)
    page.wait_for_timeout(800)
    page.screenshot(path=str(OUT / "01-activity.png"))

    # Search invoices
    page.fill("#searchInput", "type:invoice")
    page.keyboard.press("Enter")
    page.wait_for_timeout(2500)
    page.screenshot(path=str(OUT / "03-search.png"))
    page.fill("#searchInput", "")
    page.keyboard.press("Escape")
    page.wait_for_timeout(500)

    page.locator('[data-view="stream"]').click()
    page.wait_for_timeout(600)

    page.locator("#helpBtn").click()
    page.wait_for_selector(".help-doc", timeout=20000)
    page.wait_for_timeout(700)
    page.screenshot(path=str(OUT / "04-help.png"))
    page.locator("#closeDrawer").click()
    page.wait_for_timeout(400)

    # Prefer an invoice row for the detail drawer
    if page.locator(".doc-row:has-text('Rechnung') .info-btn").count() > 0:
        page.locator(".doc-row:has-text('Rechnung') .info-btn").first.click()
    else:
        page.locator(".doc-row .info-btn").first.click()
    page.wait_for_selector("#drawerRoot.is-open #drawerBody", timeout=20000)
    page.wait_for_timeout(1000)
    page.screenshot(path=str(OUT / "05-document.png"))
    page.locator("#closeDrawer").click()
    page.wait_for_timeout(400)

    # Archive view (shelved demo docs + rule buttons)
    page.locator('[data-view="archive"]').click()
    page.wait_for_selector(".doc-row, .empty-state, #archiveRulesPreviewBtn", timeout=20000)
    page.wait_for_timeout(1000)
    page.screenshot(path=str(OUT / "06-archive.png"))

    # Settings drawer (archive rules)
    page.locator("#settingsBtn").click()
    page.wait_for_selector("#drawerRoot.is-open .settings-panel, #settingsSaveBtn", timeout=20000)
    page.wait_for_timeout(800)
    page.screenshot(path=str(OUT / "07-settings.png"))

    browser.close()

for f in sorted(OUT.glob("*.png")):
    print(f.name, f.stat().st_size)
