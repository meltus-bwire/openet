import os
import re
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

ENVIRON_CAPTURE = "CAPTURE"
FILL_ORBIT_MOBILE = "orbit-mobile"
FILL_RIVER = "River"
GETENV_CAPTURE = "CAPTURE"
GETENV_CHROMIUM = "CHROMIUM"
GETENV_HTTP_127_0_0_1_7432 = "http://127.0.0.1:7432/"
GETENV_UI_URL = "UI_URL"
HEIGHT = 900
KEY_HEIGHT = "height"
KEY_WIDTH = "width"
ON_PAGEERROR = "pageerror"
PARENTS_WEB = "web"
PRESS_ESCAPE = "Escape"
SELECT_OPTION_6 = "6"
SELECT_OPTION_BRANDED = "branded"
SET_DEFAULT_TIMEOUT_ARGUMENT_1 = 8000
SHOT_ENGINEER = "engineer"
SHOT_ROUTES = "routes"
TEXT_0 = "0"
TEXT_1 = "1"
TEXT_2 = "2"
TEXT_CAST1_WEBP = "cast1.webp"
TIMEOUT = 16000
TO_CONTAIN_TEXT_ARIA = "Aria"
TO_CONTAIN_TEXT_BC_101 = "BC-101"
TO_CONTAIN_TEXT_DONE = "Done"
TO_CONTAIN_TEXT_EXPIRY = "expiry"
TO_CONTAIN_TEXT_KAI = "Kai"
TO_CONTAIN_TEXT_MILO = "Milo"
TO_CONTAIN_TEXT_NOVA = "Nova"
TO_CONTAIN_TEXT_RIVER = "River"
TO_HAVE_ATTRIBUTE_SRC = "src"
TO_HAVE_COUNT_ARGUMENT_1 = 4
TO_HAVE_COUNT_ARGUMENT_1_2 = 3
TO_HAVE_COUNT_ARGUMENT_1_3 = 2
TO_HAVE_TEXT_ORBIT_API = "orbit-api"
TO_HAVE_TEXT_ORBIT_MOBILE = "orbit-mobile"
TO_HAVE_TEXT_ORBIT_WEB = "orbit-web"
WAIT_FOR_TIMEOUT_ARGUMENT_1 = 450
WAIT_FOR_TIMEOUT_ARGUMENT_1_2 = 380
WAIT_FOR_TIMEOUT_ARGUMENT_1_3 = 400
WIDTH = 1440


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv(GETENV_CHROMIUM, "/usr/bin/chromium"))
    tab = browser.new_page(viewport={KEY_WIDTH: WIDTH, KEY_HEIGHT: HEIGHT})
    tab.set_default_timeout(SET_DEFAULT_TIMEOUT_ARGUMENT_1)
    errors = []
    tab.on(ON_PAGEERROR, lambda err: errors.append(str(err)))
    tab.goto(os.getenv(GETENV_UI_URL, GETENV_HTTP_127_0_0_1_7432))
    def click(selector):
        tab.locator(selector).first.click()

    def shot(filename):
        if os.getenv(GETENV_CAPTURE):
            tab.screenshot(path=str(Path(os.environ[ENVIRON_CAPTURE]) / (filename + ".png")))

    def frame(selector):
        return tab.locator(selector).first.evaluate("""canvas => {
          const bytes = canvas.getContext('2d').getImageData(0,0,canvas.width,canvas.height).data;
          let hash=0;
          for(let i=0; i<bytes.length; i+=44)hash = (hash*31+bytes[i])|0;
          return hash;
        }""")

    expect(tab.locator(".desk")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1)
    expect(tab.locator(".screen")).to_have_count(0)
    scene_frame = frame("#scene")
    tab.wait_for_timeout(WAIT_FOR_TIMEOUT_ARGUMENT_1)
    assert scene_frame != frame("#scene")
    click("#motion")
    scene_frame = frame("#scene")
    tab.wait_for_timeout(WAIT_FOR_TIMEOUT_ARGUMENT_1_2)
    assert scene_frame == frame("#scene")
    click("#motion")
    click("#agents [data-id='2']")
    expect(tab.locator("#shoulder .screen")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1_2)
    tab.wait_for_timeout(WAIT_FOR_TIMEOUT_ARGUMENT_1_3)
    shot(SHOT_ENGINEER)
    scene_frame = frame("#shoulder canvas")
    tab.wait_for_timeout(WAIT_FOR_TIMEOUT_ARGUMENT_1)
    assert scene_frame != frame("#shoulder canvas")
    for panel in [TEXT_0,TEXT_1,TEXT_2]:
        click(f"#shoulder [data-panel='{panel}']")
        expect(tab.locator("#detail")).to_be_visible()
        expect(tab.locator("#detail")).to_contain_text(TO_CONTAIN_TEXT_KAI)
        tab.keyboard.press(PRESS_ESCAPE)
        expect(tab.locator("#detail")).not_to_be_visible()
    click("#focus-bar [data-do=handoff]")
    expect(tab.locator("#handoff-form")).to_contain_text(TO_CONTAIN_TEXT_NOVA)
    expect(tab.locator("#handoff-form")).to_contain_text(TO_CONTAIN_TEXT_ARIA)
    tab.fill("#handoff-form textarea", "Add a session expiry field to GET /session")
    click("#handoff-form [type=submit]")
    expect(tab.locator("#routes")).to_contain_text("Plan ready", timeout=TIMEOUT)
    shot(SHOT_ROUTES)
    click("[data-do=visit-route]")
    expect(tab.locator("#repo")).to_have_text(TO_HAVE_TEXT_ORBIT_API)
    click("#routes [data-do=proposal]")
    click("[data-do=accept]")
    expect(tab.locator("#routes")).to_contain_text(TO_CONTAIN_TEXT_BC_101)
    expect(tab.locator("#routes")).to_contain_text("BC-101 · review", timeout=TIMEOUT)
    click("nav [data-view=review]")
    expect(tab.locator("#change")).to_contain_text(TO_CONTAIN_TEXT_EXPIRY)
    click("#change [data-do=done]")
    expect(tab.locator("#change")).to_contain_text(TO_CONTAIN_TEXT_DONE)
    click("nav [data-view=projects]")
    click("#routes [data-do=route-reply]")
    tab.fill("#route-update textarea","The API uses expiresAt.")
    click("#route-update [type=submit]")
    expect(tab.locator("#routes")).to_contain_text("The API uses expiresAt.")
    click("#routes [data-do=visit-route]")
    expect(tab.locator("#repo")).to_have_text(TO_HAVE_TEXT_ORBIT_WEB)
    expect(tab.locator("#routes")).to_contain_text("BC-101 · done")
    expect(tab.locator("#routes")).to_contain_text("The API uses expiresAt.")
    click("nav [data-view=review]")
    expect(tab.locator(".file")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1_3)
    click("#revise")
    tab.fill("#changes textarea", "Please test invalid credentials.")
    click("#changes [type=submit]")
    expect(tab.locator("#focus-bar")).to_contain_text(TO_CONTAIN_TEXT_MILO)
    click("#focus-bar [data-do=overview]")
    click("[data-do=settings]")
    click("[data-do=brand]")
    tab.fill("[name=company]", "Juniper Labs")
    click("[title=Jade]")
    logo = Path(__file__).resolve().parents[1] / PARENTS_WEB / TEXT_CAST1_WEBP
    tab.set_input_files("#logo-file", logo)
    click("#brand-form [type=submit]")
    expect(tab.locator("#wall-name")).to_have_text("Juniper Labs")
    expect(tab.locator("#wall-logo")).to_have_attribute(TO_HAVE_ATTRIBUTE_SRC, re.compile("^data:image/png;"))
    click("nav [data-view=projects]")
    click("[data-do=add-repo]")
    tab.fill("#mount-form input", FILL_ORBIT_MOBILE)
    click("#mount-form [type=submit]")
    expect(tab.locator("#repo")).to_have_text(TO_HAVE_TEXT_ORBIT_MOBILE)
    expect(tab.locator("#brand-name")).to_have_text("Juniper Labs")
    click(".team [data-do=add]")
    tab.fill("[name=name]", FILL_RIVER)
    tab.fill("[name=role]", "Mobile lead")
    tab.select_option("[name=outfit]", SELECT_OPTION_BRANDED)
    tab.select_option("[name=desk]", SELECT_OPTION_6)
    click("#agent-form [type=submit]")
    expect(tab.locator("#level")).to_contain_text("Floor 2")
    tab.reload()
    expect(tab.locator("#agents")).to_contain_text(TO_CONTAIN_TEXT_RIVER)
    expect(tab.locator("#level")).to_contain_text("Floor 2")
    print("Desk movement, camera, screens, cross-project handoff, revision, branding and desk selection passed.")
    assert not errors, errors
    browser.close()
