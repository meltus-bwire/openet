"""Linux/macOS browser test. No public remote, real provider, or credentials."""
import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory

from playwright.sync_api import expect, sync_playwright

binary = Path(os.getenv("BITCREW", "./bitcrew")).resolve()
with TemporaryDirectory() as folder:
    root = Path(folder).resolve()
    repo = root / "project"
    sp.run(["git", "init", "-q", "-b", "main", repo], check=True)
    (repo / "sample.js").write_text("const answer = 1\n")
    sp.run(["git", "-C", repo, "add", "sample.js"], check=True)
    sp.run(["git", "-C", repo, "-c", "user.email=test@example.com", "-c", "user.name=Test",
            "-c", "commit.gpgsign=false", "commit", "-qm", "Seed"], check=True)
    (repo / ".env").write_text("untracked fixture")

    def fixture(name, body):
        p = root / name
        p.write_text("#!/usr/bin/env python3\nimport json,os,sys,pathlib\n"
                     "root=pathlib.Path(os.environ['FIXTURE'])\na=sys.argv[1:]\n" + body)
        p.chmod(0o700)

    fixture("sbx", r"""
assert a[0]=="--no-input"
if a[1]=="create":
    assert "--cpus" in a and a[a.index("--cpus")+1]=="2"
    assert "--memory" in a and a[a.index("--memory")+1]=="1536m"
    assert "--dangerously-skip-permissions" not in a
    if a[-1].endswith(":/project:ro"):
        assert a[-3]=="claude" and pathlib.Path(a[-2]).name=="scratch"
        assert a[-1].endswith("/source:/project:ro")
    else:
        assert a[-2]=="claude" and pathlib.Path(a[-1]).name=="source"
    (root/"created").write_text(a[a.index("--name")+1])
elif a[1]=="exec":
    prompt=sys.stdin.read()
    name=(root/"created").read_text()
    expected=["--no-input","exec","-i","--no-progress"]
    if "Read-only chat" in prompt:
        expected+=["--workdir","/project"]
        permissions=["--tools","Read,Glob,Grep"]
        result="Read-only planning passed."
    elif "Check opt-out" in prompt:
        permissions=["--permission-mode","acceptEdits"]
        result="Opt-out passed."
    else:
        assert "Change answer" in prompt
        permissions=["--dangerously-skip-permissions"]
        result="Changed answer."
    assert a==expected+[name,"--","claude","-p","--output-format","stream-json","--verbose"]+permissions,a
    src=pathlib.Path("source")
    assert not (src/".git").exists() and not (src/".env").exists()
    if result=="Changed answer.":
        (src/"sample.js").write_text("const answer = 42\n")
    print(json.dumps(dict(type="result",result=result)))
elif a[1]=="rm":
    assert a[2:]==["--force",(root/"created").read_text()]
    (root/"removed").touch()
else: raise AssertionError(a)
""")
    fixture("coderabbit",r"""
import subprocess
assert a==["review","--agent","--committed","--base-commit",subprocess.check_output(["git","rev-parse","HEAD^"],text=True).strip()]
print(json.dumps(dict(type="finding",title="Magic number",severity="minor",fileName="sample.js",startLine=1,comment="Explain the answer.")))
print(json.dumps(dict(type="complete",status="review_completed",outcome="completed")))
""")
    fixture("gh", r"""
import subprocess
sha=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip()
refs=subprocess.check_output(["git","for-each-ref","--format=%(refname:short) %(objectname)","refs/heads/bitcrew/"],text=True).strip()
branch,head=refs.split()
pr=dict(number=17,url="https://github.com/example/one/pull/17",headRefName=branch,headRefOid=head,state="OPEN")
if a[:2]==["pr","list"]:print(json.dumps([pr]))
elif a[:2]==["pr","view"]:print(json.dumps(pr))
elif a[:2]==["pr","comment"]:
    assert a==["pr","comment",pr["url"],"--body","@coderabbitai review"]
    (root/"requested").touch()
elif a[0]=="api":
    print(json.dumps([[dict(user=dict(login="coderabbitai[bot]"),body="Add a test.",path="sample.js",line=1,commit_id=head),dict(user=dict(login="other"),body="Stale note",path="sample.js",line=1,commit_id=sha)]]))
else:raise AssertionError(a)
""")
    env = {**os.environ, "FIXTURE": str(root), "PATH": str(root) + os.pathsep + os.environ["PATH"]}
    server = sp.Popen([binary, "--repo", repo, "--no-open", "--port", "0", "--state-dir", root/"db"],
                      stdout=sp.PIPE, text=True, env=env)
    try:
        server.stdout.readline()
        url=server.stdout.readline().strip()
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=os.getenv("CHROMIUM", "/usr/bin/chromium"))
            tab=browser.new_page(viewport={"width":1440,"height":900})
            tab.set_default_timeout(9000)
            errors=[]
            tab.on("pageerror",lambda e: errors.append(str(e)))
            tab.goto(url)

            def shot(name):
                if os.getenv("CAPTURE"):
                    tab.screenshot(path=str(Path(os.environ["CAPTURE"])/(name+".png")))

            def submit(form):
                tab.click("#"+form+" [type=submit]")

            tab.click(".team [data-do=add]")
            tab.fill("[name=name]","Sam")
            tab.fill("[name=role]","Backend developer")
            tab.select_option("[name=provider]","claude")
            permissions=tab.locator("[name=claudePermissions]")
            expect(permissions).to_be_hidden()
            tab.select_option("[name=runtime]","docker")
            expect(tab.locator("[name=network]")).to_have_value("restricted")
            expect(permissions).to_be_disabled()
            tab.select_option("[name=runtime]","sbx")
            expect(permissions).to_be_visible()
            expect(permissions).to_have_value("full")
            for key, other, original in [("access","read","edit"), ("provider","codex","claude"),
                                         ("runtime","native","sbx"), ("runtime","docker","sbx")]:
                tab.select_option(f"[name={key}]", other)
                expect(permissions).to_be_hidden()
                expect(permissions).to_be_disabled()
                tab.select_option(f"[name={key}]", original)
                expect(permissions).to_be_enabled()
            tab.fill("[name=cpus]","2")
            tab.fill("[name=memory]","1536")
            tab.set_viewport_size({"width":390,"height":844})
            network = tab.locator("[name=network]").bounding_box()
            assert network["width"] >= 160 and network["y"] < tab.locator("[name=cpus]").bounding_box()["y"]
            tab.set_viewport_size({"width":1440,"height":900})
            shot("settings")
            submit("agent-form")
            expect(tab.locator("#agents")).to_contain_text("Sam")
            tab.reload()
            tab.fill("#body","Inspect the project")
            tab.click("#send")
            expect(tab.locator("#messages")).to_contain_text("Read-only planning passed.")
            (root/"removed").unlink()
            tab.click(".new")
            tab.fill("#task-form [name=title]","Change answer")
            submit("task-form")
            expect(tab.locator("#detail")).to_contain_text("1536 MiB")
            expect(tab.locator("#detail")).to_contain_text("Full permissions in SBX")
            expect(tab.locator("#detail")).to_contain_text("Changed answer.")
            expect(tab.locator("#logs")).to_contain_text("SBX permissions · full")
            assert (root/"removed").exists()
            tab.keyboard.press("Escape")
            tab.click("nav [data-view=review]")
            tab.click("#alternate [data-do=workflow]")
            tab.select_option("select[name=reviewer]","CodeRabbit")
            tab.check("[name=github]")
            submit("workflow-form")
            expect(tab.locator("#change .patch .finding")).to_contain_text("Add a test.")
            expect(tab.locator("#change")).not_to_contain_text("Stale note")
            tab.click("#review-cli")
            submit("confirm-rabbit")
            expect(tab.locator("#change .patch")).to_contain_text("Explain the answer.")
            expect(tab.locator("#change .patch .finding")).to_have_count(2)
            tab.click("#rabbit-pr")
            assert not (root/"requested").exists()
            submit("confirm-rabbit")
            expect(tab.locator("#change")).to_contain_text("PR review requested")
            assert (root/"requested").exists()
            shot("review")
            tab.click("nav [data-view=office]")
            tab.click("#agents .agent")
            tab.click("#focus-bar [data-do=profile]")
            tab.click("dialog [data-do=edit]")
            expect(permissions).to_have_value("full")
            permissions.select_option("acceptEdits")
            submit("agent-form")
            expect(tab.locator("#agent-form")).to_be_hidden()
            tab.reload()
            (root/"removed").unlink()
            tab.click(".new")
            tab.fill("#task-form [name=title]","Check opt-out")
            submit("task-form")
            expect(tab.locator("#detail")).to_contain_text("Opt-out passed.")
            expect(tab.locator("#logs")).to_contain_text("SBX permissions · acceptEdits")
            assert (root/"removed").exists()
            assert not errors,errors
            assert (repo/"sample.js").read_text()=="const answer = 1\n"
            browser.close()
            print("SBX full, read-only planning, acceptEdits, cleanup, CodeRabbit CLI, PR and feedback passed.")
    finally:
        server.terminate()
        server.wait(timeout=8)
