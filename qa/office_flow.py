"""Demo-only checks for shared branding, large teams and sparse desk numbers."""
import os
from playwright.sync_api import expect, sync_playwright

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM", "/usr/bin/chromium"))
    p = browser.new_page(viewport={"width":1440, "height":900})
    errors = []
    p.on("pageerror", lambda error: errors.append(str(error)))
    p.set_default_timeout(9000)
    p.goto(os.getenv("UI_URL", "http://127.0.0.1:7432/"))
    expect(p.locator("#mode")).to_have_text("Demo mode")
    click = p.click

    def brand(name, scope="office"):
        click("[data-do=settings]")
        click("[data-do=brand]")
        p.fill("[name=company]", name)
        p.select_option("[name=scope]", scope)
        p.select_option("[name=finish]", "brand")
        click("[title=Jade]")
        p.check("[name=uniform]")
        click("#brand-form button[type=submit]")
        expect(p.locator("#wall-name")).to_have_text(name)
        expect(p.locator("#brand-name")).to_have_text(name)
        assert p.title().startswith(name)

    def select(project):
        click("nav [data-view=projects]")
        click('[data-do=select-repo][data-id="'+project+'"]')
        expect(p.locator("#repo")).to_have_text("orbit-"+project)
        expect(p.locator("#office")).to_be_visible()

    brand("Juniper Labs")
    select("api")
    expect(p.locator("#brand-name")).to_have_text("Juniper Labs")
    brand("Local appearance", "project")
    select("web")
    expect(p.locator("#brand-name")).to_have_text("Juniper Labs")
    brand("Juniper Studio")
    select("api")
    expect(p.locator("#brand-name")).to_have_text("Juniper Studio")
    brand("Temporary", "project")
    click("[data-do=settings]")
    click("[data-do=brand]")
    click("[data-do=inherit-brand]")
    expect(p.locator("#brand-name")).to_have_text("Juniper Studio")
    select("web")

    def fill_team(start, end):
        p.evaluate("""async ([start,end])=>{
          if(!state.demo) throw Error("Use an isolated demo");
          for(let i=start;i<=end;i++){
            const profile={...state.agents[0],id:0,lead:false,name:"Engineer "+i,
              desk:0,role:"Developer",avatar:0};
            await api("action",{action:"agent",profile});
          }
          await update(true);
        }""",[start,end])

    fill_team(5,16)
    click(".team [data-do=add]")
    expect(p.locator("[name=desk]")).to_have_value("17")
    p.fill("[name=name]","Engineer 17")
    p.fill("[name=role]","Developer")
    click("#agent-form [type=submit]")
    expect(p.locator("#level")).to_have_text("Floor 5")
    expect(p.locator("#tags [data-id='17']")).to_have_count(1)
    fill_team(18,83)
    expect(p.locator("#nagents")).to_have_text("83")
    expect(p.locator("#agents .agent")).to_have_count(20)
    click("#agent-next")
    expect(p.locator("#agent-range")).to_have_text("21–40 of 83")
    click("#floor")
    p.fill("#floor-form input","20")
    click("#floor-form [type=submit]")
    expect(p.locator("#level")).to_have_text("Floor 20")
    expect(p.locator("#tags [data-id='78']")).to_have_count(1)
    click("#floor-next")
    expect(p.locator("#level")).to_have_text("Floor 21")
    p.fill("#agent-search","Engineer 62")
    expect(p.locator("#agents .agent")).to_have_count(1)
    click("#agents .agent")
    expect(p.locator("#focus-bar")).to_contain_text("Engineer 62")
    expect(p.locator("#level")).to_have_text("Floor 16")
    expect(p.locator("#shoulder .screen")).to_have_count(3)
    click("#focus-bar [data-do=profile]")
    click("[data-do=edit]")
    p.select_option("[name=desk]","custom")
    p.fill("[name=customDesk]","1000001")
    click("#agent-form [type=submit]")
    expect(p.locator("#level")).to_have_text("Floor 250001")
    click("#floor-next")
    expect(p.locator("#level")).to_have_text("Floor 1")
    click(".team [data-do=add]")
    expect(p.locator("[name=desk]")).to_have_value("62")
    p.keyboard.press("Escape")
    click("#recipient")
    p.fill("#recipient-search","Engineer 81")
    click("#recipients [data-id='81']")
    expect(p.locator("#recipient")).to_contain_text("Engineer 81")
    p.reload()
    expect(p.locator("#nagents")).to_have_text("83")
    expect(p.locator("#brand-name")).to_have_text("Juniper Studio")
    p.set_viewport_size({"width":390,"height":844})
    click("#floor")
    p.fill("#floor-form input","17")
    click("#floor-form [type=submit]")
    expect(p.locator("#tags [data-id='68']")).to_have_count(1)
    assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
    assert not errors, errors
    browser.close()
    print("Office branding, overrides, 83 agents, desk reuse, sparse floor jumps, chat and mobile passed.")
