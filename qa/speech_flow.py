import os
from pathlib import Path
from playwright.sync_api import expect, sync_playwright

ENUMERATE_ARGUMENT_2 = 3
ENUMERATE_COFFEE = "coffee"
ENUMERATE_STAND = "stand"
ENUMERATE_TALK = "talk"
ENVIRON_CAPTURE = "CAPTURE"
EVALUATE_PLAYED = "played"
GETENV_CAPTURE = "CAPTURE"
GETENV_HTTP_127_0_0_1_7432 = "http://127.0.0.1:7432/"
GETENV_UI_URL = "UI_URL"
GET_CHROMIUM = "CHROMIUM"
HEIGHT = 768
KEY_HEIGHT = "height"
KEY_WIDTH = "width"
ON_PAGEERROR = "pageerror"
ON_REQUEST = "request"
PATH_SPEECH_SETTINGS_PNG = "speech-settings.png"
PRESS_ESCAPE = "Escape"
SELECT_OPTION_BROWSER = "browser"
SELECT_OPTION_PACK = "pack"
SET_DEFAULT_TIMEOUT_ARGUMENT_1 = 10000
WAIT_FOR_PLAYED_LENGTH_1 = "played.length===1"
WAIT_FOR_PLAYED_LENGTH_2 = "played.length===2"
WAIT_FOR_RANGE_ARGUMENT_1 = 80
WAIT_FOR_WAIT_FOR_TIMEOUT_ARGUMENT_1 = 90
WIDTH = 1366


def wait_for(page, expression):
    for _ in range(WAIT_FOR_RANGE_ARGUMENT_1):
        if page.evaluate(expression):
            return
        page.wait_for_timeout(WAIT_FOR_WAIT_FOR_TIMEOUT_ARGUMENT_1)
    raise AssertionError((expression, page.evaluate(EVALUATE_PLAYED), page.locator("#speech-info").all_text_contents()))


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.environ.get(GET_CHROMIUM, "/usr/bin/chromium"))
    page = browser.new_page(viewport={KEY_WIDTH: WIDTH, KEY_HEIGHT: HEIGHT})
    page.set_default_timeout(SET_DEFAULT_TIMEOUT_ARGUMENT_1)
    errors, calls = [], []
    page.on(ON_PAGEERROR, lambda error: errors.append(str(error)))
    page.on(ON_REQUEST, lambda req: calls.append(req.url))
    page.add_init_script("""
      const voices = new EventTarget();
      voices.getVoices=()=>[{name:"Cloud",lang:"en-US",localService:false}];
      // Reproduce browsers that report their first voice list during startup.
      voices.addEventListener=function(name,fn){
        EventTarget.prototype.addEventListener.call(this,name,fn);
        if (name==="voiceschanged") queueMicrotask(()=>voices.dispatchEvent(new Event(name)));
      };
      Object.defineProperty(window,'speechSynthesis',{value:voices});
      window.played=[];
      const start=AudioBufferSourceNode.prototype.start;
      AudioBufferSourceNode.prototype.start=function(when,offset,duration){
        const data=this.buffer.getChannelData(0);
        const rate=this.buffer.sampleRate;
        let peak=0;
        for(let k=Math.ceil(offset*rate);k<(offset+duration)*rate && k<data.length;k++)
          peak=Math.max(peak,Math.abs(data[k]));
        start.call(this,when,offset,duration);
        played.push({offset,duration,peak,state:this.context.state});
      };
    """)
    page.goto(os.getenv(GETENV_UI_URL,GETENV_HTTP_127_0_0_1_7432))
    expect(page.locator("#mode")).to_have_text("Demo mode")
    click = page.click
    click("[data-do=settings]")
    expect(page.locator("#speak")).not_to_be_checked()
    assert not any(url.endswith("/voices.mp3") for url in calls)
    page.check("#speak")
    expect(page.locator("#speak")).to_be_checked()
    expect(page.locator("#speech-info")).to_contain_text("Built-in voices")
    click("#test-woman")
    wait_for(page, WAIT_FOR_PLAYED_LENGTH_1)
    click("#test-man")
    wait_for(page, WAIT_FOR_PLAYED_LENGTH_2)
    assert page.evaluate("played[0].offset !== played[1].offset")
    if os.getenv(GETENV_CAPTURE):
        page.screenshot(path=str(Path(os.environ[ENVIRON_CAPTURE]) / PATH_SPEECH_SETTINGS_PNG))
    page.select_option("#speech-engine",SELECT_OPTION_BROWSER)
    expect(page.locator("#voice-picks")).to_be_hidden()
    page.evaluate("""() => {
      speechSynthesis.getVoices=()=>[
        {name:'English test',voiceURI:'one',lang:'en_US',localService:true},
        {name:'Remote only',voiceURI:'two',lang:'en',localService:false}];
      speechSynthesis.dispatchEvent(new Event('voiceschanged'));
    }""")
    expect(page.locator("#pick-woman option")).to_have_count(1)
    page.select_option("#speech-engine",SELECT_OPTION_PACK)
    page.keyboard.press(PRESS_ESCAPE)
    for index, scene in enumerate([ENUMERATE_COFFEE,ENUMERATE_TALK,ENUMERATE_STAND], ENUMERATE_ARGUMENT_2):
        click('[data-scene="'+scene+'"]')
        wait_for(page, f"played.length>={index}")
        expect(page.locator("#progress")).to_be_visible()
    click("#motion")
    wait_for(page, "!Speech.busy")
    assert page.evaluate("played.every(x=>x.peak>.01 && x.state==='running' && x.duration>1)")
    assert sum(url.endswith("/voices.mp3") for url in calls)==1
    assert not any(url.endswith("/api/speech") for url in calls)
    click("[data-do=settings]")
    page.uncheck("#speak")
    page.reload()
    click("[data-do=settings]")
    expect(page.locator("#speak")).not_to_be_checked()
    assert not errors, errors
    print("Offline voice tests, late browser voices, dialogue, stand-up, pause and saved mute passed.")
    browser.close()
