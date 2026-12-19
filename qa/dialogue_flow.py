"""Verify actual two-turn GGUF dialogue in a demo started with --dialogue-model."""
import os
from pathlib import Path
from playwright.sync_api import expect, sync_playwright

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM","/usr/bin/chromium"))
    page = browser.new_page(viewport={"width":1440,"height":900})
    page.set_default_timeout(12000)
    errors=[]
    page.on("pageerror",lambda e:errors.append(str(e)))
    page.goto(os.getenv("UI_URL","http://127.0.0.1:7453/"))
    page.click("#team-talk")
    page.select_option("#talk-form [name=scene]", "coffee")
    page.select_option("#talk-form [name=turns]", "2")
    page.fill("#talk-form [name=topic]", "how to make the sign-in page less frustrating when people forget their password")
    page.click("#talk-form [type=submit]")
    expect(page.locator("#messages .model-label").first).to_be_visible(timeout=65000)
    expect(page.locator("#progress.live-dialogue b")).to_contain_text("Nova",timeout=12000)
    if os.getenv("CAPTURE"):
        page.screenshot(path=str(Path(os.environ["CAPTURE"])/"dialogue.png"))
    expect(page.locator("#messages .model-label")).to_have_count(2,timeout=65000)
    expect(page.locator("#progress.live-dialogue b")).to_contain_text("Kai",timeout=20000)
    lines=page.locator(".message:has(.model-label) p").all_text_contents()
    assert len(set(lines))==2 and all(0<len(x)<=500 for x in lines),lines
    print("Two local inference turns and two different speakers:",lines)
    expect(page.locator("#stop-talk")).to_be_hidden()
    page.click("#team-talk")
    page.click("#talk-form [type=submit]")
    page.click("#stop-talk")
    expect(page.locator("#stop-talk")).to_be_hidden()
    assert not errors,errors
    browser.close()
