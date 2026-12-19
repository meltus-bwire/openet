"""Exercise the animated desk, branding, project routing and review in demo mode."""
import os
import re
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM", "/usr/bin/chromium"))
    tab = browser.new_page(viewport={"width": 1440, "height": 900})
    tab.set_default_timeout(8000)
    errors = []
    tab.on("pageerror", lambda err: errors.append(str(err)))
    tab.goto(os.getenv("UI_URL", "http://127.0.0.1:7432/"))
    def click(selector):
        tab.locator(selector).first.click()

    def shot(filename):
        if os.getenv("CAPTURE"):
            tab.screenshot(path=str(Path(os.environ["CAPTURE"]) / (filename + ".png")))

    def frame(selector):
        return tab.locator(selector).first.evaluate("""canvas => {
          const bytes = canvas.getContext('2d').getImageData(0,0,canvas.width,canvas.height).data;
          let hash=0;
          for(let i=0; i<bytes.length; i+=44)hash = (hash*31+bytes[i])|0;
          return hash;
        }""")

    expect(tab.locator(".desk")).to_have_count(4)
    expect(tab.locator(".screen")).to_have_count(0)
    a = frame("#scene")
    tab.wait_for_timeout(450)
    assert a != frame("#scene")
    click("#motion")
    a = frame("#scene")
    tab.wait_for_timeout(380)
    assert a == frame("#scene")
    click("#motion")
    click("#agents [data-id='2']")
    expect(tab.locator("#shoulder .screen")).to_have_count(3)
    tab.wait_for_timeout(400)
    shot("engineer")
    a = frame("#shoulder canvas")
    tab.wait_for_timeout(450)
    assert a != frame("#shoulder canvas")
    for panel in ["0","1","2"]:
        click(f"#shoulder [data-panel='{panel}']")
        expect(tab.locator("#detail")).to_be_visible()
        expect(tab.locator("#detail")).to_contain_text("Kai")
        tab.keyboard.press("Escape")
        expect(tab.locator("#detail")).not_to_be_visible()
    click("#focus-bar [data-do=handoff]")
    expect(tab.locator("#handoff-form")).to_contain_text("Nova")
    expect(tab.locator("#handoff-form")).to_contain_text("Aria")
    tab.fill("#handoff-form textarea", "Add a session expiry field to GET /session")
    click("#handoff-form [type=submit]")
    expect(tab.locator("#routes")).to_contain_text("Plan ready", timeout=16000)
    shot("routes")
    click("[data-do=visit-route]")
    expect(tab.locator("#repo")).to_have_text("orbit-api")
    click("#routes [data-do=proposal]")
    click("[data-do=accept]")
    expect(tab.locator("#routes")).to_contain_text("BC-101")
    expect(tab.locator("#routes")).to_contain_text("BC-101 · review", timeout=16000)
    click("nav [data-view=review]")
    expect(tab.locator("#change")).to_contain_text("expiry")
    click("#change [data-do=done]")
    expect(tab.locator("#change")).to_contain_text("Done")
    click("nav [data-view=projects]")
    click("#routes [data-do=route-reply]")
    tab.fill("#route-update textarea","The API uses expiresAt.")
    click("#route-update [type=submit]")
    expect(tab.locator("#routes")).to_contain_text("The API uses expiresAt.")
    click("#routes [data-do=visit-route]")
    expect(tab.locator("#repo")).to_have_text("orbit-web")
    expect(tab.locator("#routes")).to_contain_text("BC-101 · done")
    expect(tab.locator("#routes")).to_contain_text("The API uses expiresAt.")
    click("nav [data-view=review]")
    expect(tab.locator(".file")).to_have_count(2)
    click("#revise")
    tab.fill("#changes textarea", "Please test invalid credentials.")
    click("#changes [type=submit]")
    expect(tab.locator("#focus-bar")).to_contain_text("Milo")
    click("#focus-bar [data-do=overview]")
    click("[data-do=settings]")
    click("[data-do=brand]")
    tab.fill("[name=company]", "Juniper Labs")
    click("[title=Jade]")
    logo = Path(__file__).resolve().parents[1] / "web" / "cast1.webp"
    tab.set_input_files("#logo-file", logo)
    click("#brand-form [type=submit]")
    expect(tab.locator("#wall-name")).to_have_text("Juniper Labs")
    expect(tab.locator("#wall-logo")).to_have_attribute("src", re.compile("^data:image/png;"))
    click("nav [data-view=projects]")
    click("[data-do=add-repo]")
    tab.fill("#mount-form input", "orbit-mobile")
    click("#mount-form [type=submit]")
    expect(tab.locator("#repo")).to_have_text("orbit-mobile")
    expect(tab.locator("#brand-name")).to_have_text("Juniper Labs")
    click(".team [data-do=add]")
    tab.fill("[name=name]", "River")
    tab.fill("[name=role]", "Mobile lead")
    tab.select_option("[name=outfit]", "branded")
    tab.select_option("[name=desk]", "6")
    click("#agent-form [type=submit]")
    expect(tab.locator("#level")).to_contain_text("Floor 2")
    tab.reload()
    expect(tab.locator("#agents")).to_contain_text("River")
    expect(tab.locator("#level")).to_contain_text("Floor 2")
    print("Desk movement, camera, screens, cross-project handoff, revision, branding and desk selection passed.")
    assert not errors, errors
    browser.close()
