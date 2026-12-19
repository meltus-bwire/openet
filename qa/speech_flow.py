"""Check actual Web Audio playback with no local browser voices in an isolated demo."""
import os
from pathlib import Path
from playwright.sync_api import expect, sync_playwright

def wait_for(page, expression):
    for _ in range(80):
        if page.evaluate(expression):
            return
        page.wait_for_timeout(90)
    raise AssertionError((expression, page.evaluate("played"), page.locator("#speech-info").all_text_contents()))


with sync_playwright() as pw:
    b = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM", "/usr/bin/chromium"))
    p = b.new_page(viewport={"width": 1366, "height": 768})
    p.set_default_timeout(10000)
    errors, calls = [], []
    p.on("pageerror", lambda e: errors.append(str(e)))
    p.on("request", lambda req: calls.append(req.url))
    p.add_init_script("""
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
    p.goto(os.getenv("UI_URL","http://127.0.0.1:7432/"))
    expect(p.locator("#mode")).to_have_text("Demo mode")
    click = p.click
    click("[data-do=settings]")
    expect(p.locator("#speak")).not_to_be_checked()
    assert not any(url.endswith("/voices.mp3") for url in calls)
    p.check("#speak")
    expect(p.locator("#speak")).to_be_checked()
    expect(p.locator("#speech-info")).to_contain_text("Built-in voices")
    click("#test-woman")
    wait_for(p, "played.length===1")
    click("#test-man")
    wait_for(p, "played.length===2")
    assert p.evaluate("played[0].offset !== played[1].offset")
    if os.getenv("CAPTURE"):
        p.screenshot(path=str(Path(os.environ["CAPTURE"]) / "speech-settings.png"))
    p.select_option("#speech-engine","browser")
    expect(p.locator("#voice-picks")).to_be_hidden()
    p.evaluate("""() => {
      speechSynthesis.getVoices=()=>[
        {name:'English test',voiceURI:'one',lang:'en_US',localService:true},
        {name:'Remote only',voiceURI:'two',lang:'en',localService:false}];
      speechSynthesis.dispatchEvent(new Event('voiceschanged'));
    }""")
    expect(p.locator("#pick-woman option")).to_have_count(1)
    p.select_option("#speech-engine","pack")
    p.keyboard.press("Escape")
    for index, scene in enumerate(["coffee","talk","stand"], 3):
        click('[data-scene="'+scene+'"]')
        wait_for(p, f"played.length>={index}")
        expect(p.locator("#progress")).to_be_visible()
    click("#motion")
    wait_for(p, "!Speech.busy")
    assert p.evaluate("played.every(x=>x.peak>.01 && x.state==='running' && x.duration>1)")
    assert sum(url.endswith("/voices.mp3") for url in calls)==1
    assert not any(url.endswith("/api/speech") for url in calls)
    click("[data-do=settings]")
    p.uncheck("#speak")
    p.reload()
    click("[data-do=settings]")
    expect(p.locator("#speak")).not_to_be_checked()
    assert not errors, errors
    print("Offline voice tests, late browser voices, dialogue, stand-up, pause and saved mute passed.")
    b.close()
