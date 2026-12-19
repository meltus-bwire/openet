import os
from playwright.sync_api import sync_playwright, expect

with sync_playwright() as p:
    b = p.chromium.launch(
        executable_path=os.environ.get("CHROMIUM", "/usr/bin/chromium")
    )
    t = b.new_page(viewport={"width": 1366, "height": 768})
    t.set_default_timeout(6000)
    errors = []
    t.on("pageerror", lambda e: errors.append(str(e)))
    t.goto(os.environ.get("UI_URL", "http://127.0.0.1:7432"))

    def click(sel):
        t.locator(sel).first.click()

    def shot(name):
        t.wait_for_timeout(500)
        if os.getenv("CAPTURE"):
            t.screenshot(path=os.path.join(os.environ["CAPTURE"], name + ".png"))

    expect(t.locator("#mode")).to_have_text("Demo mode")
    expect(t.locator("#agents .agent")).to_have_count(4)
    for v in ["coffee", "talk", "stand", "desk"]:
        click(f'[data-scene="{v}"]')
        shot(v)
    click("#switch-team")
    expect(t.locator("#agents .agent")).to_have_count(0)
    shot("empty")
    click("#agents [data-do=add]")
    t.fill("[name=name]", "Ada")
    t.fill("[name=role]", "Tech lead")
    t.select_option("[name=provider]", "claude")
    t.select_option("[name=effort]", "high")
    t.select_option("[name=gender]", "woman")
    t.locator("#tones input").nth(3).check()
    shot("profile")
    click("#agent-form button[type=submit]")
    expect(t.locator("#agents")).to_contain_text("Ada")
    click(".desk")
    click("#focus-bar [data-do=profile]")
    click("dialog [data-do=edit]")
    expect(t.locator('input[value="3"][name=tone]')).to_be_checked()
    t.select_option("[name=gender]", "man")
    t.locator("#tones input").nth(2).check()
    click("#agent-form button[type=submit]")
    expect(t.locator("#agent-form")).not_to_be_visible()
    click(".team [data-do=add]")
    t.fill("input[name=name]", "Rory")
    t.fill("input[name=role]", "QA")
    t.select_option("[name=access]", "read")
    click("#agent-form button[type=submit]")
    expect(t.locator("#agents .agent")).to_have_count(2)
    t.fill("#body", "Build docs")
    click("#send")
    click("[data-do=proposal]")
    click("[data-do=accept]")
    expect(t.locator(".proposal")).to_contain_text("Tasks queued")
    expect(t.locator("#progress")).to_contain_text("Working on")
    shot("autostand")
    expect(t.locator("#progress")).to_contain_text("Ready for review", timeout=10000)
    click("#queue [data-task=BC-101]")
    expect(t.locator("#detail")).to_contain_text("Mark done")
    click("#detail [data-do=done]")
    expect(t.locator("#ntasks")).to_have_text("0")
    click("#switch-team")
    expect(t.locator("#agents .agent")).to_have_count(4)
    click("#switch-team")
    expect(t.locator("#agents .agent")).to_have_count(2)
    t.reload()
    expect(t.locator("#agents")).to_contain_text("Ada")
    print("UI passed", errors)
    assert not errors
