"""Exercise registry discovery, SBX authorization and per-speaker models offline."""
import json
import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory
from playwright.sync_api import expect, sync_playwright

binary = Path(os.environ.get("BITCREW","./bitcrew")).resolve()
with TemporaryDirectory() as folder:
    root=Path(folder)
    repo=root/"api"
    sp.run(["git","init","-qb","main",repo],check=True)
    (repo/"package.json").write_text(json.dumps({"dependencies":{"custom-widget":"^3.1"}}))
    (repo/"skills").mkdir()
    (repo/"skills/SKILL.md").write_text("Always check the service contract.")
    (repo/".bitcrew").mkdir()
    (repo/".bitcrew/stack.json").write_text(json.dumps({"format":1,"stack":[{
        "name":"River SDK","category":"Geospatial","version":"4.2","skills":["skills/SKILL.md"],
        "domains":["api.example.com"],"mcp":["dev-server"],"credentials":["github=BITCREW_SECRET_DEVELOPMENT"],
        "agents":[1],"grants":[1]
    }]}))
    sp.run(["git","-C",repo,"add","."],check=True)
    sp.run(["git","-C",repo,"-c","user.email=test@example.org","-c","user.name=Test","-c","commit.gpgsign=false","commit","-qm","Seed"],check=True)
    scan=json.loads(sp.check_output([binary,"--repo",repo,"--scan-stack"]))
    assert {"custom-widget","River SDK","skills"}.issubset({t["name"] for t in scan["found"]})
    assert "grants" not in scan["found"][0]

    def executable(name, body):
        program=root/name
        program.write_text("#!/usr/bin/env python3\nimport json,os,sys,pathlib\n"
                           "root=pathlib.Path(os.environ['FIXTURE'])\na=sys.argv[1:]\n"
                           "assert not os.environ.get('BITCREW_SECRET_DEVELOPMENT')\n"+body)
        program.chmod(0o700)

    executable("sbx",r"""
cmd=a[1]
if cmd=="create":
    (root/"box").write_text(a[a.index("--name")+1])
    read=a[-1].endswith(":/project:ro")
    assert a[a.index("--static-mcp")+1]==("none" if read else "dev-server")
elif cmd=="policy":
    assert a[2:]==["allow","network","--sandbox",(root/"box").read_text(),"api.example.com"]
    (root/"grant").touch()
elif cmd=="secret":
    assert a[2:]==["set","--sandbox",(root/"box").read_text(),"github"]
    assert sys.stdin.read().strip()=="fake-secret-only"
    (root/"secret").touch()
elif cmd=="exec":
    prompt=sys.stdin.read()
    assert "BITCREW_SECRET" not in prompt and "fake-secret" not in prompt
    if "Read-only office conversation." in prompt:
        assert "--workdir" in a and "--dangerously-skip-permissions" not in a
        assert a[a.index("--tools")+1]==""
        assert "cache invalidation" in prompt
        print(json.dumps(dict(type="result",result="What happens to the cache on a failed write?")))
    else:
        assert "--dangerously-skip-permissions" in a
        assert "Always check the service contract." in prompt and "River SDK" in prompt
        assert (root/"secret").exists() and (root/"grant").exists()
        pathlib.Path("source/feature.txt").write_text("done")
        print(json.dumps(dict(type="result",result="SDK work complete.")))
elif cmd!="rm":raise AssertionError(a)
""")
    executable("codex",r"""
prompt=sys.stdin.read()
assert "read-only" in a and "What happens to the cache on a failed write?" in prompt
assert "Always check the service contract." not in prompt
print(json.dumps(dict(type="item.completed",item=dict(type="agent_message",text="The old value stays until the write succeeds."))))
""")
    env={**os.environ,"FIXTURE":str(root),"PATH":str(root)+os.pathsep+os.environ["PATH"],"BITCREW_SECRET_DEVELOPMENT":"fake-secret-only"}
    server=sp.Popen([binary,"--repo",repo,"--no-open","--state-dir",root/"db","--port","0"],env=env,stdout=sp.PIPE,text=True)
    try:
        server.stdout.readline()
        url=server.stdout.readline().strip()
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=os.getenv("CHROMIUM","/usr/bin/chromium"))
            p=browser.new_page(viewport={"width":1366,"height":820})
            errors=[]
            p.on("pageerror",lambda err:errors.append(str(err)))
            p.set_default_timeout(9500)
            p.goto(url)
            def shot(name):
                if os.environ.get("CAPTURE"):
                    p.screenshot(path=str(Path(os.environ["CAPTURE"])/(name+".png")))
            for name,provider in [("Ari","claude"),("Lee","codex")]:
                p.click(".team [data-do=add]")
                p.fill("[name=name]",name)
                p.fill("[name=role]","Engineer")
                p.select_option("[name=provider]",provider)
                if provider=="claude":p.select_option("[name=runtime]","sbx")
                p.click("#agent-form [type=submit]")
                expect(p.locator("#agents")).to_contain_text(name)
            p.click("nav [data-view=projects]")
            p.click("[data-do=stack]")
            expect(p.locator("#tech-list")).to_contain_text("custom-widget")
            shot("registry")
            p.locator(".tech-item",has_text="River SDK").locator("button").click()
            expect(p.locator("[name=members]").first).not_to_be_checked()
            expect(p.locator("[name=grants]")).to_be_disabled()
            p.locator("[name=members]").first.check()
            p.check("[name=grants]")
            p.click("#tech-form [type=submit]")
            assert not (root/"secret").exists()
            p.click("[data-stack=allow]")
            expect(p.locator("#tech-list")).to_contain_text("1 SBX grant")
            p.click("[data-stack=add]")
            p.fill("[name=name]","Private Tool")
            p.fill("[name=category]","New category")
            p.click("#tech-form [type=submit]")
            expect(p.locator("#tech-list")).to_contain_text("New category")
            with p.expect_download() as download:
                p.click("[data-stack=export]")
            bundle=json.loads(download.value.path().read_text())
            assert len(bundle["stack"])==2 and not any("agents" in x or "grants" in x for x in bundle["stack"])
            p.keyboard.press("Escape")
            p.click("nav [data-view=office]")
            p.click("#team-talk")
            p.fill("[name=topic]","cache invalidation")
            p.select_option("[name=turns]","2")
            p.click("#talk-form [type=submit]")
            expect(p.locator("#messages")).to_contain_text("The old value stays")
            assert not (root/"grant").exists()
            p.click(".new")
            p.fill("#task-form [name=title]","Update the SDK")
            p.select_option("#task-form [name=agent]","1")
            p.click("#task-form [type=submit]")
            expect(p.locator("#detail")).to_contain_text("SDK work complete.")
            assert not (repo/"feature.txt").exists()
            assert not errors,errors
            assert not any(b"fake-secret-only" in x.read_bytes() for x in (root/"db").rglob("*.json"))
            print("Stack, scoped grants, skills, model exchange, read-only restrictions and file import passed.")
            browser.close()
    finally:
        server.terminate()
        server.wait(timeout=8)
