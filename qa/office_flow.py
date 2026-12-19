import os
from playwright.sync_api import expect, sync_playwright

BRAND_PROJECT = "project"
BRAND_TEMPORARY = "Temporary"
FILL_1000001 = "1000001"
FILL_17 = "17"
FILL_20 = "20"
FILL_DEVELOPER = "Developer"
FILL_TEAM_ARGUMENT_1 = 5
FILL_TEAM_ARGUMENT_1_2 = 18
FILL_TEAM_ARGUMENT_2 = 16
FILL_TEAM_ARGUMENT_2_2 = 83
GETENV_CHROMIUM = "CHROMIUM"
GETENV_HTTP_127_0_0_1_7432 = "http://127.0.0.1:7432/"
GETENV_UI_URL = "UI_URL"
HEIGHT = 900
HEIGHT_2 = 844
KEY_HEIGHT = "height"
KEY_WIDTH = "width"
ON_PAGEERROR = "pageerror"
PRESS_ESCAPE = "Escape"
PROJECT_ORBIT = "orbit-"
SELECT_API = "api"
SELECT_OPTION_BRAND = "brand"
SELECT_OPTION_CUSTOM = "custom"
SELECT_WEB = "web"
SET_DEFAULT_TIMEOUT_ARGUMENT_1 = 9000
TEXT_OFFICE = "office"
TO_HAVE_COUNT_ARGUMENT_1 = 20
TO_HAVE_COUNT_ARGUMENT_1_2 = 3
TO_HAVE_TEXT_83 = "83"
TO_HAVE_VALUE_17 = "17"
TO_HAVE_VALUE_62 = "62"
WIDTH = 1440
WIDTH_2 = 390


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv(GETENV_CHROMIUM, "/usr/bin/chromium"))
    page = browser.new_page(viewport={KEY_WIDTH:WIDTH, KEY_HEIGHT:HEIGHT})
    errors = []
    page.on(ON_PAGEERROR, lambda error: errors.append(str(error)))
    page.set_default_timeout(SET_DEFAULT_TIMEOUT_ARGUMENT_1)
    page.goto(os.getenv(GETENV_UI_URL, GETENV_HTTP_127_0_0_1_7432))
    expect(page.locator("#mode")).to_have_text("Demo mode")
    click = page.click

    def brand(name, scope=TEXT_OFFICE):
        click("[data-do=settings]")
        click("[data-do=brand]")
        page.fill("[name=company]", name)
        page.select_option("[name=scope]", scope)
        page.select_option("[name=finish]", SELECT_OPTION_BRAND)
        click("[title=Jade]")
        page.check("[name=uniform]")
        click("#brand-form button[type=submit]")
        expect(page.locator("#wall-name")).to_have_text(name)
        expect(page.locator("#brand-name")).to_have_text(name)
        assert page.title().startswith(name)

    def select(project):
        click("nav [data-view=projects]")
        click('[data-do=select-repo][data-id="'+project+'"]')
        expect(page.locator("#repo")).to_have_text(PROJECT_ORBIT+project)
        expect(page.locator("#office")).to_be_visible()

    brand("Juniper Labs")
    select(SELECT_API)
    expect(page.locator("#brand-name")).to_have_text("Juniper Labs")
    brand("Local appearance", BRAND_PROJECT)
    select(SELECT_WEB)
    expect(page.locator("#brand-name")).to_have_text("Juniper Labs")
    brand("Juniper Studio")
    select(SELECT_API)
    expect(page.locator("#brand-name")).to_have_text("Juniper Studio")
    brand(BRAND_TEMPORARY, BRAND_PROJECT)
    click("[data-do=settings]")
    click("[data-do=brand]")
    click("[data-do=inherit-brand]")
    expect(page.locator("#brand-name")).to_have_text("Juniper Studio")
    select(SELECT_WEB)

    def fill_team(start, end):
        page.evaluate("""async ([start,end])=>{
          if(!state.demo) throw Error("Use an isolated demo");
          for(let i=start;i<=end;i++){
            const profile={...state.agents[0],id:0,lead:false,name:"Engineer "+i,
              desk:0,role:"Developer",avatar:0};
            await api("action",{action:"agent",profile});
          }
          await update(true);
        }""",[start,end])

    fill_team(FILL_TEAM_ARGUMENT_1,FILL_TEAM_ARGUMENT_2)
    click(".team [data-do=add]")
    expect(page.locator("[name=desk]")).to_have_value(TO_HAVE_VALUE_17)
    page.fill("[name=name]","Engineer 17")
    page.fill("[name=role]",FILL_DEVELOPER)
    click("#agent-form [type=submit]")
    expect(page.locator("#level")).to_have_text("Floor 5")
    expect(page.locator("#tags [data-id='17']")).to_have_count(1)
    fill_team(FILL_TEAM_ARGUMENT_1_2,FILL_TEAM_ARGUMENT_2_2)
    expect(page.locator("#nagents")).to_have_text(TO_HAVE_TEXT_83)
    expect(page.locator("#agents .agent")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1)
    click("#agent-next")
    expect(page.locator("#agent-range")).to_have_text("21–40 of 83")
    click("#floor")
    page.fill("#floor-form input",FILL_20)
    click("#floor-form [type=submit]")
    expect(page.locator("#level")).to_have_text("Floor 20")
    expect(page.locator("#tags [data-id='78']")).to_have_count(1)
    click("#floor-next")
    expect(page.locator("#level")).to_have_text("Floor 21")
    page.fill("#agent-search","Engineer 62")
    expect(page.locator("#agents .agent")).to_have_count(1)
    click("#agents .agent")
    expect(page.locator("#focus-bar")).to_contain_text("Engineer 62")
    expect(page.locator("#level")).to_have_text("Floor 16")
    expect(page.locator("#shoulder .screen")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1_2)
    click("#focus-bar [data-do=profile]")
    click("[data-do=edit]")
    page.select_option("[name=desk]",SELECT_OPTION_CUSTOM)
    page.fill("[name=customDesk]",FILL_1000001)
    click("#agent-form [type=submit]")
    expect(page.locator("#level")).to_have_text("Floor 250001")
    click("#floor-next")
    expect(page.locator("#level")).to_have_text("Floor 1")
    click(".team [data-do=add]")
    expect(page.locator("[name=desk]")).to_have_value(TO_HAVE_VALUE_62)
    page.keyboard.press(PRESS_ESCAPE)
    click("#recipient")
    page.fill("#recipient-search","Engineer 81")
    click("#recipients [data-id='81']")
    expect(page.locator("#recipient")).to_contain_text("Engineer 81")
    page.reload()
    expect(page.locator("#nagents")).to_have_text(TO_HAVE_TEXT_83)
    expect(page.locator("#brand-name")).to_have_text("Juniper Studio")
    page.set_viewport_size({KEY_WIDTH:WIDTH_2,KEY_HEIGHT:HEIGHT_2})
    click("#floor")
    page.fill("#floor-form input",FILL_17)
    click("#floor-form [type=submit]")
    expect(page.locator("#tags [data-id='68']")).to_have_count(1)
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    assert not errors, errors
    browser.close()
    print("Office branding, overrides, 83 agents, desk reuse, sparse floor jumps, chat and mobile passed.")
