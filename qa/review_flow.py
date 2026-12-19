import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory

from playwright.sync_api import expect, sync_playwright

BOUNDING_BOX_Y = "y"
ENVIRON_CAPTURE = "CAPTURE"
ENVIRON_PATH = "PATH"
FILL_1536 = "1536"
FILL_2 = "2"
FILL_SAM = "Sam"
FIXTURE_CHMOD_ARGUMENT_1 = 0o700
FIXTURE_CODERABBIT = "coderabbit"
FIXTURE_GH = "gh"
FIXTURE_SBX = "sbx"
GETENV_CAPTURE = "CAPTURE"
GETENV_CHROMIUM = "CHROMIUM"
GETENV_OPENET = "OPENET"
HEIGHT = 900
HEIGHT_2 = 844
KEY_FIXTURE = "FIXTURE"
KEY_HEIGHT = "height"
KEY_PATH = "PATH"
KEY_WIDTH = "width"
NETWORK_LIMIT = 160
NETWORK_WIDTH = "width"
NETWORK_Y = "y"
ON_PAGEERROR = "pageerror"
POPEN_0 = "0"
POPEN_NO_OPEN = "--no-open"
POPEN_PORT = "--port"
POPEN_REPO = "--repo"
POPEN_STATE_DIR = "--state-dir"
PRESS_ESCAPE = "Escape"
REPO_SAMPLE_JS = "sample.js"
ROOT_DB = "db"
ROOT_PROJECT = "project"
ROOT_REMOVED = "removed"
ROOT_REQUESTED = "requested"
RUN_ADD = "add"
RUN_B = "-b"
RUN_C = "-C"
RUN_COMMIT = "commit"
RUN_COMMIT_GPGSIGN_FALSE = "commit.gpgsign=false"
RUN_C_2 = "-c"
RUN_GIT = "git"
RUN_INIT = "init"
RUN_MAIN = "main"
RUN_Q = "-q"
RUN_QM = "-qm"
RUN_SAMPLE_JS = "sample.js"
RUN_SEED = "Seed"
RUN_USER_EMAIL_TEST_EXAMPLE_COM = "user.email=test@example.com"
RUN_USER_NAME_TEST = "user.name=Test"
SELECT_OPTION_ACCEPT_EDITS = "acceptEdits"
SELECT_OPTION_CLAUDE = "claude"
SELECT_OPTION_CODE_RABBIT = "CodeRabbit"
SELECT_OPTION_DOCKER = "docker"
SELECT_OPTION_SBX = "sbx"
SET_DEFAULT_TIMEOUT_ARGUMENT_1 = 9000
SHOT_REVIEW = "review"
SHOT_SETTINGS = "settings"
SUBMIT_AGENT_FORM = "agent-form"
SUBMIT_CONFIRM_RABBIT = "confirm-rabbit"
SUBMIT_TASK_FORM = "task-form"
SUBMIT_WORKFLOW_FORM = "workflow-form"
TEXT_ACCESS = "access"
TEXT_CLAUDE = "claude"
TEXT_CODEX = "codex"
TEXT_DOCKER = "docker"
TEXT_EDIT = "edit"
TEXT_NATIVE = "native"
TEXT_PROVIDER = "provider"
TEXT_READ = "read"
TEXT_RUNTIME = "runtime"
TEXT_SBX = "sbx"
TIMEOUT = 8
TO_CONTAIN_TEXT_SAM = "Sam"
TO_HAVE_COUNT_ARGUMENT_1 = 2
TO_HAVE_VALUE_FULL = "full"
TO_HAVE_VALUE_RESTRICTED = "restricted"
WIDTH = 1440
WIDTH_2 = 390


binary = Path(os.getenv(GETENV_OPENET, "./openet")).resolve()
with TemporaryDirectory() as folder:
    root = Path(folder).resolve()
    repo = root / ROOT_PROJECT
    sp.run([RUN_GIT, RUN_INIT, RUN_Q, RUN_B, RUN_MAIN, repo], check=True)
    (repo / REPO_SAMPLE_JS).write_text("const answer = 1\n")
    sp.run([RUN_GIT, RUN_C, repo, RUN_ADD, RUN_SAMPLE_JS], check=True)
    sp.run([RUN_GIT, RUN_C, repo, RUN_C_2, RUN_USER_EMAIL_TEST_EXAMPLE_COM, RUN_C_2, RUN_USER_NAME_TEST,
            RUN_C_2, RUN_COMMIT_GPGSIGN_FALSE, RUN_COMMIT, RUN_QM, RUN_SEED], check=True)
    (repo / ".env").write_text("untracked fixture")

    def fixture(name, body):
        script_path = root / name
        script_path.write_text("#!/usr/bin/env python3\nimport json,os,sys,pathlib\n"
                     "root=pathlib.Path(os.environ['FIXTURE'])\na=sys.argv[1:]\n" + body)
        script_path.chmod(FIXTURE_CHMOD_ARGUMENT_1)

    fixture(FIXTURE_SBX, r"""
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
    fixture(FIXTURE_CODERABBIT,r"""
import subprocess
assert a==["review","--agent","--committed","--base-commit",subprocess.check_output(["git","rev-parse","HEAD^"],text=True).strip()]
print(json.dumps(dict(type="finding",title="Magic number",severity="minor",fileName="sample.js",startLine=1,comment="Explain the answer.")))
print(json.dumps(dict(type="complete",status="review_completed",outcome="completed")))
""")
    fixture(FIXTURE_GH, r"""
import subprocess
sha=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip()
refs=subprocess.check_output(["git","for-each-ref","--format=%(refname:short) %(objectname)","refs/heads/openet/"],text=True).strip()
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
    env = {**os.environ, KEY_FIXTURE: str(root), KEY_PATH: str(root) + os.pathsep + os.environ[ENVIRON_PATH]}
    server = sp.Popen([binary, POPEN_REPO, repo, POPEN_NO_OPEN, POPEN_PORT, POPEN_0, POPEN_STATE_DIR, root/ROOT_DB],
                      stdout=sp.PIPE, text=True, env=env)
    try:
        server.stdout.readline()
        url=server.stdout.readline().strip()
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=os.getenv(GETENV_CHROMIUM, "/usr/bin/chromium"))
            tab=browser.new_page(viewport={KEY_WIDTH:WIDTH,KEY_HEIGHT:HEIGHT})
            tab.set_default_timeout(SET_DEFAULT_TIMEOUT_ARGUMENT_1)
            errors=[]
            tab.on(ON_PAGEERROR,lambda error: errors.append(str(error)))
            tab.goto(url)

            def shot(name):
                if os.getenv(GETENV_CAPTURE):
                    tab.screenshot(path=str(Path(os.environ[ENVIRON_CAPTURE])/(name+".png")))

            def submit(form):
                tab.click("#"+form+" [type=submit]")

            tab.click(".team [data-do=add]")
            tab.fill("[name=name]",FILL_SAM)
            tab.fill("[name=role]","Backend developer")
            tab.select_option("[name=provider]",SELECT_OPTION_CLAUDE)
            permissions=tab.locator("[name=permissions]")
            expect(permissions).to_be_hidden()
            tab.select_option("[name=runtime]",SELECT_OPTION_DOCKER)
            expect(tab.locator("[name=network]")).to_have_value(TO_HAVE_VALUE_RESTRICTED)
            expect(permissions).to_be_disabled()
            tab.select_option("[name=runtime]",SELECT_OPTION_SBX)
            expect(permissions).to_be_visible()
            expect(permissions).to_have_value(TO_HAVE_VALUE_FULL)
            for key, other, original in [(TEXT_ACCESS,TEXT_READ,TEXT_EDIT), (TEXT_PROVIDER,TEXT_CODEX,TEXT_CLAUDE),
                                         (TEXT_RUNTIME,TEXT_NATIVE,TEXT_SBX), (TEXT_RUNTIME,TEXT_DOCKER,TEXT_SBX)]:
                tab.select_option(f"[name={key}]", other)
                expect(permissions).to_be_hidden()
                expect(permissions).to_be_disabled()
                tab.select_option(f"[name={key}]", original)
                expect(permissions).to_be_enabled()
            tab.fill("[name=cpus]",FILL_2)
            tab.fill("[name=memory]",FILL_1536)
            tab.set_viewport_size({KEY_WIDTH:WIDTH_2,KEY_HEIGHT:HEIGHT_2})
            network = tab.locator("[name=network]").bounding_box()
            assert network[NETWORK_WIDTH] >= NETWORK_LIMIT and network[NETWORK_Y] < tab.locator("[name=cpus]").bounding_box()[BOUNDING_BOX_Y]
            tab.set_viewport_size({KEY_WIDTH:WIDTH,KEY_HEIGHT:HEIGHT})
            shot(SHOT_SETTINGS)
            submit(SUBMIT_AGENT_FORM)
            expect(tab.locator("#agents")).to_contain_text(TO_CONTAIN_TEXT_SAM)
            tab.reload()
            tab.fill("#body","Inspect the project")
            tab.click("#send")
            expect(tab.locator("#messages")).to_contain_text("Read-only planning passed.")
            (root/ROOT_REMOVED).unlink()
            tab.click(".new")
            tab.fill("#task-form [name=title]","Change answer")
            submit(SUBMIT_TASK_FORM)
            expect(tab.locator("#detail")).to_contain_text("1536 MiB")
            expect(tab.locator("#detail")).to_contain_text("Full permissions in SBX")
            expect(tab.locator("#detail")).to_contain_text("Changed answer.")
            expect(tab.locator("#logs")).to_contain_text("SBX permissions · full")
            assert (root/ROOT_REMOVED).exists()
            tab.keyboard.press(PRESS_ESCAPE)
            tab.click("nav [data-view=review]")
            tab.click("#alternate [data-do=workflow]")
            tab.select_option("select[name=reviewer]",SELECT_OPTION_CODE_RABBIT)
            tab.check("[name=github]")
            submit(SUBMIT_WORKFLOW_FORM)
            expect(tab.locator("#change .patch .finding")).to_contain_text("Add a test.")
            expect(tab.locator("#change")).not_to_contain_text("Stale note")
            tab.click("#review-cli")
            submit(SUBMIT_CONFIRM_RABBIT)
            expect(tab.locator("#change .patch")).to_contain_text("Explain the answer.")
            expect(tab.locator("#change .patch .finding")).to_have_count(TO_HAVE_COUNT_ARGUMENT_1)
            tab.click("#rabbit-pr")
            assert not (root/ROOT_REQUESTED).exists()
            submit(SUBMIT_CONFIRM_RABBIT)
            expect(tab.locator("#change")).to_contain_text("PR review requested")
            assert (root/ROOT_REQUESTED).exists()
            shot(SHOT_REVIEW)
            tab.click("nav [data-view=office]")
            tab.click("#agents .agent")
            tab.click("#focus-bar [data-do=profile]")
            tab.click("dialog [data-do=edit]")
            expect(permissions).to_have_value(TO_HAVE_VALUE_FULL)
            permissions.select_option(SELECT_OPTION_ACCEPT_EDITS)
            submit(SUBMIT_AGENT_FORM)
            expect(tab.locator("#agent-form")).to_be_hidden()
            tab.reload()
            (root/ROOT_REMOVED).unlink()
            tab.click(".new")
            tab.fill("#task-form [name=title]","Check opt-out")
            submit(SUBMIT_TASK_FORM)
            expect(tab.locator("#detail")).to_contain_text("Opt-out passed.")
            expect(tab.locator("#logs")).to_contain_text("SBX permissions · acceptEdits")
            assert (root/ROOT_REMOVED).exists()
            assert not errors,errors
            assert (repo/REPO_SAMPLE_JS).read_text()=="const answer = 1\n"
            browser.close()
            print("SBX full, read-only planning, acceptEdits, cleanup, CodeRabbit CLI, PR and feedback passed.")
    finally:
        server.terminate()
        server.wait(timeout=TIMEOUT)
