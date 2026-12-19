import os
from pathlib import Path
from playwright.sync_api import expect, sync_playwright

ENVIRON_CAPTURE = "CAPTURE"
GETENV_CAPTURE = "CAPTURE"
GETENV_CHROMIUM = "CHROMIUM"
GETENV_HTTP_127_0_0_1_7453 = "http://127.0.0.1:7453/"
GETENV_UI_URL = "UI_URL"
HEIGHT = 900
KEY_HEIGHT = "height"
KEY_WIDTH = "width"
LEN_LIMIT = 2
LIMIT = 500
ON_PAGEERROR = "pageerror"
PATH_DIALOGUE_PNG = "dialogue.png"
SELECT_OPTION_2 = "2"
SELECT_OPTION_COFFEE = "coffee"
SET_DEFAULT_TIMEOUT_ARGUMENT_1 = 12000
TIMEOUT = 65000
TIMEOUT_2 = 12000
TIMEOUT_3 = 20000
TO_CONTAIN_TEXT_KAI = "Kai"
TO_CONTAIN_TEXT_NOVA = "Nova"
TO_HAVE_COUNT_ARGUMENT_1 = 2
WIDTH = 1440


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv(GETENV_CHROMIUM,"/usr/bin/chromium"))
    page = browser.new_page(viewport={KEY_WIDTH:WIDTH,KEY_HEIGHT:HEIGHT})
    page.set_default_timeout(SET_DEFAULT_TIMEOUT_ARGUMENT_1)
    errors=[]
    page.on(ON_PAGEERROR,lambda error:errors.append(str(error)))
    page.goto(os.getenv(GETENV_UI_URL,GETENV_HTTP_127_0_0_1_7453))
    page.click("#team-talk")
    page.select_option("#talk-form [name=scene]", SELECT_OPTION_COFFEE)
    page.select_option("#talk-form [name=turns]", SELECT_OPTION_2)
    page.fill("#talk-form [name=topic]", "how to make the sign-in page less frustrating when people forget their password")
    page.click("#talk-form [type=submit]")
    expect(page.locator("#messages .model-label").first).to_be_visible(timeout=TIMEOUT)
    expect(page.locator("#progress.live-dialogue b")).to_contain_text(TO_CONTAIN_TEXT_NOVA,timeout=TIMEOUT_2)
    if os.getenv(GETENV_CAPTURE):
        page.screenshot(path=str(Path(os.environ[ENVIRON_CAPTURE])/PATH_DIALOGUE_PNG))
    expect(page.locator("#messages .model-label")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1,timeout=TIMEOUT)
    expect(page.locator("#progress.live-dialogue b")).to_contain_text(TO_CONTAIN_TEXT_KAI,timeout=TIMEOUT_3)
    lines=page.locator(".message:has(.model-label) p").all_text_contents()
    assert len(set(lines))==LEN_LIMIT and all(0<len(line)<=LIMIT for line in lines),lines
    print("Two local inference turns and two different speakers:",lines)
    expect(page.locator("#stop-talk")).to_be_hidden()
    page.click("#team-talk")
    page.click("#talk-form [type=submit]")
    page.click("#stop-talk")
    expect(page.locator("#stop-talk")).to_be_hidden()
    assert not errors,errors
    browser.close()
