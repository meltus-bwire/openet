import os
from playwright.sync_api import sync_playwright, expect

ENVIRON_CAPTURE = "CAPTURE"
FILL_ADA = "Ada"
FILL_QA = "QA"
FILL_RORY = "Rory"
GETENV_CAPTURE = "CAPTURE"
GET_CHROMIUM = "CHROMIUM"
GET_HTTP_127_0_0_1_7432 = "http://127.0.0.1:7432"
GET_UI_URL = "UI_URL"
HEIGHT = 768
KEY_HEIGHT = "height"
KEY_WIDTH = "width"
NTH_ARGUMENT_1 = 3
NTH_ARGUMENT_1_2 = 2
ON_PAGEERROR = "pageerror"
SELECT_OPTION_CLAUDE = "claude"
SELECT_OPTION_HIGH = "high"
SELECT_OPTION_MAN = "man"
SELECT_OPTION_READ = "read"
SELECT_OPTION_WOMAN = "woman"
SET_DEFAULT_TIMEOUT_ARGUMENT_1 = 6000
SHOT_AUTOSTAND = "autostand"
SHOT_EMPTY = "empty"
SHOT_PROFILE = "profile"
SHOT_WAIT_FOR_TIMEOUT_ARGUMENT_1 = 500
TEXT_COFFEE = "coffee"
TEXT_DESK = "desk"
TEXT_STAND = "stand"
TEXT_TALK = "talk"
TIMEOUT = 10000
TO_CONTAIN_TEXT_ADA = "Ada"
TO_HAVE_COUNT_ARGUMENT_1 = 4
TO_HAVE_COUNT_ARGUMENT_1_2 = 2
TO_HAVE_TEXT_0 = "0"
WIDTH = 1366


with sync_playwright() as playwright:
    browser = playwright.chromium.launch(
        executable_path=os.environ.get(GET_CHROMIUM, "/usr/bin/chromium")
    )
    page = browser.new_page(viewport={KEY_WIDTH: WIDTH, KEY_HEIGHT: HEIGHT})
    page.set_default_timeout(SET_DEFAULT_TIMEOUT_ARGUMENT_1)
    errors = []
    page.on(ON_PAGEERROR, lambda error: errors.append(str(error)))
    page.goto(os.environ.get(GET_UI_URL, GET_HTTP_127_0_0_1_7432))

    def click(sel):
        page.locator(sel).first.click()

    def shot(name):
        page.wait_for_timeout(SHOT_WAIT_FOR_TIMEOUT_ARGUMENT_1)
        if os.getenv(GETENV_CAPTURE):
            page.screenshot(path=os.path.join(os.environ[ENVIRON_CAPTURE], name + ".png"))

    expect(page.locator("#mode")).to_have_text("Demo mode")
    expect(page.locator("#agents .agent")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1)
    for scene in [TEXT_COFFEE, TEXT_TALK, TEXT_STAND, TEXT_DESK]:
        click(f'[data-scene="{scene}"]')
        shot(scene)
    click("#switch-team")
    expect(page.locator("#agents .agent")).to_have_count(0)
    shot(SHOT_EMPTY)
    click("#agents [data-do=add]")
    page.fill("[name=name]", FILL_ADA)
    page.fill("[name=role]", "Tech lead")
    page.select_option("[name=provider]", SELECT_OPTION_CLAUDE)
    page.select_option("[name=effort]", SELECT_OPTION_HIGH)
    page.select_option("[name=gender]", SELECT_OPTION_WOMAN)
    page.locator("#tones input").nth(NTH_ARGUMENT_1).check()
    shot(SHOT_PROFILE)
    click("#agent-form button[type=submit]")
    expect(page.locator("#agents")).to_contain_text(TO_CONTAIN_TEXT_ADA)
    click(".desk")
    click("#focus-bar [data-do=profile]")
    click("dialog [data-do=edit]")
    expect(page.locator('input[value="3"][name=tone]')).to_be_checked()
    page.select_option("[name=gender]", SELECT_OPTION_MAN)
    page.locator("#tones input").nth(NTH_ARGUMENT_1_2).check()
    click("#agent-form button[type=submit]")
    expect(page.locator("#agent-form")).not_to_be_visible()
    click(".team [data-do=add]")
    page.fill("input[name=name]", FILL_RORY)
    page.fill("input[name=role]", FILL_QA)
    page.select_option("[name=access]", SELECT_OPTION_READ)
    click("#agent-form button[type=submit]")
    expect(page.locator("#agents .agent")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1_2)
    page.fill("#body", "Build docs")
    click("#send")
    click("[data-do=proposal]")
    click("[data-do=accept]")
    expect(page.locator(".proposal")).to_contain_text("Tasks queued")
    expect(page.locator("#progress")).to_contain_text("Working on")
    shot(SHOT_AUTOSTAND)
    expect(page.locator("#progress")).to_contain_text("Ready for review", timeout=TIMEOUT)
    click("#queue [data-task=BC-101]")
    expect(page.locator("#detail")).to_contain_text("Mark done")
    click("#detail [data-do=done]")
    expect(page.locator("#ntasks")).to_have_text(TO_HAVE_TEXT_0)
    click("#switch-team")
    expect(page.locator("#agents .agent")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1)
    click("#switch-team")
    expect(page.locator("#agents .agent")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1_2)
    page.reload()
    expect(page.locator("#agents")).to_contain_text(TO_CONTAIN_TEXT_ADA)
    print("UI passed", errors)
    assert not errors
