"""Record docs/demo.gif by driving the demo-mode app in a headless browser.

    docker compose down -v && docker compose up -d --build
    pip install playwright pillow && playwright install chromium
    python scripts/record_demo.py

Set CHROMIUM_PATH to use an already-installed Chromium instead.
"""

import io
import os
import sys
from datetime import date, timedelta
from pathlib import Path

from PIL import Image
from playwright.sync_api import Page, sync_playwright

BASE = os.environ.get("JONGME_URL", "http://localhost:8080")
OUT = Path(__file__).resolve().parent.parent / "docs" / "demo.gif"
VIEWPORT = {"width": 390, "height": 720}

frames: list[tuple[Image.Image, int]] = []


def snap(page: Page, hold_ms: int = 1200) -> None:
    png = page.screenshot()
    frames.append((Image.open(io.BytesIO(png)).convert("RGB"), hold_ms))


def main() -> None:
    with sync_playwright() as p:
        browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM_PATH"))
        page = browser.new_page(viewport=VIEWPORT)

        # 1. The shop owner logs in (demo mode skips Facebook) and picks their page.
        page.goto(f"{BASE}/login")
        page.wait_for_timeout(800)
        snap(page, 1800)
        page.get_by_text("เข้าใช้งานผ่าน FACEBOOK").click()
        page.wait_for_url("**/select")
        page.wait_for_timeout(500)
        snap(page)
        page.get_by_text("JongMe Demo Salon").first.click()
        page.wait_for_url("**/setting/page")
        page.wait_for_timeout(800)
        snap(page, 1800)

        # 2. A customer books through the Messenger bot.
        page.goto(f"{BASE}/demo/chat")
        page.wait_for_timeout(600)
        snap(page)
        page.get_by_text("จองบริการ · Book").click()
        page.wait_for_selector(".sim_chip")
        page.wait_for_timeout(300)
        snap(page, 1800)
        page.locator(".sim_chip", has_text="ตัดผม").click()
        page.wait_for_selector(".sim_button")
        page.wait_for_timeout(300)
        snap(page, 1500)
        page.locator(".sim_button").last.click()

        webview = page.frame_locator("iframe.sim_webview")
        webview.locator(".ant-calendar-picker").wait_for()
        page.wait_for_timeout(800)
        snap(page)
        day = date.today() + timedelta(days=2)
        webview.locator(".ant-calendar-picker").click()
        webview.locator(".ant-calendar-input").fill(day.isoformat())
        webview.locator(".ant-calendar-input").press("Enter")
        page.wait_for_timeout(400)
        snap(page)
        webview.get_by_role("button", name="Next").click()
        page.wait_for_timeout(800)
        webview.locator("label[for='checkbox2_14:00']").click()
        page.wait_for_timeout(300)
        snap(page, 1800)
        webview.get_by_role("button", name="Next").click()
        webview.get_by_placeholder("Enter your name").fill("Beam")
        webview.get_by_placeholder("Enter your phone number").fill("0891234567")
        page.wait_for_timeout(300)
        snap(page)
        webview.get_by_role("button", name="Done").click()

        # 3. The bot confirms in chat; the customer accepts.
        page.locator(".sim_chip", has_text="Yes").wait_for()
        page.wait_for_timeout(400)
        snap(page, 2200)
        page.locator(".sim_chip", has_text="Yes").click()
        page.get_by_text("ยืนยันสำเร็จ").wait_for()
        page.wait_for_timeout(300)
        snap(page, 1800)

        # 4. The booking shows up on the owner's dashboard.
        page.goto(f"{BASE}/")
        page.wait_for_timeout(1500)
        snap(page, 3000)

        browser.close()

    images = [f for f, _ in frames]
    OUT.parent.mkdir(exist_ok=True)
    images[0].save(
        OUT,
        save_all=True,
        append_images=images[1:],
        duration=[ms for _, ms in frames],
        loop=0,
        optimize=True,
    )
    print(f"wrote {OUT} ({len(frames)} frames)", file=sys.stderr)


if __name__ == "__main__":
    main()
