import json
import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory
from playwright.sync_api import expect, sync_playwright

BUNDLE_STACK = "stack"
CATEGORY_GEOSPATIAL = "Geospatial"
CHECK_OUTPUT_REPO = "--repo"
CHECK_OUTPUT_SCAN_STACK = "--scan-stack"
CREDENTIALS_GITHUB_OPENET_SECRET_DEVELOPMENT = "github=OPENET_SECRET_DEVELOPMENT"
DOMAINS_API_EXAMPLE_COM = "api.example.com"
ENVIRON_CAPTURE = "CAPTURE"
ENVIRON_PATH = "PATH"
EXECUTABLE_CHMOD_ARGUMENT_1 = 0o700
EXECUTABLE_CODEX = "codex"
EXECUTABLE_SBX = "sbx"
FILL_ENGINEER = "Engineer"
GETENV_CHROMIUM = "CHROMIUM"
GET_CAPTURE = "CAPTURE"
GET_OPENET = "OPENET"
HEIGHT = 820
KEY_AGENTS = "agents"
KEY_CATEGORY = "category"
KEY_CREDENTIALS = "credentials"
KEY_CUSTOM_WIDGET = "custom-widget"
KEY_DEPENDENCIES = "dependencies"
KEY_DOMAINS = "domains"
KEY_FIXTURE = "FIXTURE"
KEY_FORMAT = "format"
KEY_GRANTS = "grants"
KEY_HEIGHT = "height"
KEY_MCP = "mcp"
KEY_NAME = "name"
KEY_OPENET_SECRET_DEVELOPMENT = "OPENET_SECRET_DEVELOPMENT"
KEY_PATH = "PATH"
KEY_SKILLS = "skills"
KEY_STACK = "stack"
KEY_VERSION = "version"
KEY_WIDTH = "width"
LEN_LIMIT = 2
LOCATOR_BUTTON = "button"
MCP_DEV_SERVER = "dev-server"
ON_PAGEERROR = "pageerror"
OPENET_SECRET_DEVELOPMENT_FAKE_SECRET_ONLY = "fake-secret-only"
POPEN_0 = "0"
POPEN_NO_OPEN = "--no-open"
POPEN_PORT = "--port"
POPEN_REPO = "--repo"
POPEN_STATE_DIR = "--state-dir"
PRESS_ESCAPE = "Escape"
PROVIDER_CLAUDE = "claude"
REPO_FEATURE_TXT = "feature.txt"
REPO_PACKAGE_JSON = "package.json"
REPO_SKILLS = "skills"
REPO_SKILLS_SKILL_MD = "skills/SKILL.md"
ROOT_API = "api"
ROOT_DB = "db"
ROOT_GRANT = "grant"
ROOT_SECRET = "secret"
RUN_ADD = "add"
RUN_C = "-C"
RUN_COMMIT = "commit"
RUN_COMMIT_GPGSIGN_FALSE = "commit.gpgsign=false"
RUN_C_2 = "-c"
RUN_GIT = "git"
RUN_INIT = "init"
RUN_MAIN = "main"
RUN_QB = "-qb"
RUN_QM = "-qm"
RUN_SEED = "Seed"
RUN_USER_EMAIL_TEST_EXAMPLE_ORG = "user.email=test@example.org"
RUN_USER_NAME_TEST = "user.name=Test"
SCAN_FOUND = "found"
SCAN_GRANTS = "grants"
SELECT_OPTION_1 = "1"
SELECT_OPTION_2 = "2"
SELECT_OPTION_SBX = "sbx"
SET_DEFAULT_TIMEOUT_ARGUMENT_1 = 9500
SHOT_REGISTRY = "registry"
SKILLS_SKILLS_SKILL_MD = "skills/SKILL.md"
TEXT_ARI = "Ari"
TEXT_CLAUDE = "claude"
TEXT_CODEX = "codex"
TEXT_CUSTOM_WIDGET = "custom-widget"
TEXT_LEE = "Lee"
TEXT_SKILLS = "skills"
TIMEOUT = 8
TO_CONTAIN_TEXT_CUSTOM_WIDGET = "custom-widget"
T_NAME = "name"
VERSION_4_2 = "4.2"
WIDTH = 1366
X_AGENTS = "agents"
X_GRANTS = "grants"


binary = Path(os.environ.get(GET_OPENET,"./openet")).resolve()
with TemporaryDirectory() as folder:
    root=Path(folder)
    repo=root/ROOT_API
    sp.run([RUN_GIT,RUN_INIT,RUN_QB,RUN_MAIN,repo],check=True)
    (repo/REPO_PACKAGE_JSON).write_text(json.dumps({KEY_DEPENDENCIES:{KEY_CUSTOM_WIDGET:"^3.1"}}))
    (repo/REPO_SKILLS).mkdir()
    (repo/REPO_SKILLS_SKILL_MD).write_text("Always check the service contract.")
    (repo/".openet").mkdir()
    (repo/".openet/stack.json").write_text(json.dumps({KEY_FORMAT:1,KEY_STACK:[{
        KEY_NAME:"River SDK",KEY_CATEGORY:CATEGORY_GEOSPATIAL,KEY_VERSION:VERSION_4_2,KEY_SKILLS:[SKILLS_SKILLS_SKILL_MD],
        KEY_DOMAINS:[DOMAINS_API_EXAMPLE_COM],KEY_MCP:[MCP_DEV_SERVER],KEY_CREDENTIALS:[CREDENTIALS_GITHUB_OPENET_SECRET_DEVELOPMENT],
        KEY_AGENTS:[1],KEY_GRANTS:[1]
    }]}))
    sp.run([RUN_GIT,RUN_C,repo,RUN_ADD,"."],check=True)
    sp.run([RUN_GIT,RUN_C,repo,RUN_C_2,RUN_USER_EMAIL_TEST_EXAMPLE_ORG,RUN_C_2,RUN_USER_NAME_TEST,RUN_C_2,RUN_COMMIT_GPGSIGN_FALSE,RUN_COMMIT,RUN_QM,RUN_SEED],check=True)
    scan=json.loads(sp.check_output([binary,CHECK_OUTPUT_REPO,repo,CHECK_OUTPUT_SCAN_STACK]))
    assert {TEXT_CUSTOM_WIDGET,"River SDK",TEXT_SKILLS}.issubset({technology[T_NAME] for technology in scan[SCAN_FOUND]})
    assert SCAN_GRANTS not in scan[SCAN_FOUND][0]

    def executable(name, body):
        program=root/name
        program.write_text("#!/usr/bin/env python3\nimport json,os,sys,pathlib\n"
                           "root=pathlib.Path(os.environ['FIXTURE'])\na=sys.argv[1:]\n"
                           "assert not os.environ.get('OPENET_SECRET_DEVELOPMENT')\n"+body)
        program.chmod(EXECUTABLE_CHMOD_ARGUMENT_1)

    executable(EXECUTABLE_SBX,r"""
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
    assert "OPENET_SECRET" not in prompt and "fake-secret" not in prompt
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
    executable(EXECUTABLE_CODEX,r"""
prompt=sys.stdin.read()
assert "read-only" in a and "What happens to the cache on a failed write?" in prompt
assert "Always check the service contract." not in prompt
print(json.dumps(dict(type="item.completed",item=dict(type="agent_message",text="The old value stays until the write succeeds."))))
""")
    env={**os.environ,KEY_FIXTURE:str(root),KEY_PATH:str(root)+os.pathsep+os.environ[ENVIRON_PATH],KEY_OPENET_SECRET_DEVELOPMENT:OPENET_SECRET_DEVELOPMENT_FAKE_SECRET_ONLY}
    server=sp.Popen([binary,POPEN_REPO,repo,POPEN_NO_OPEN,POPEN_STATE_DIR,root/ROOT_DB,POPEN_PORT,POPEN_0],env=env,stdout=sp.PIPE,text=True)
    try:
        server.stdout.readline()
        url=server.stdout.readline().strip()
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=os.getenv(GETENV_CHROMIUM,"/usr/bin/chromium"))
            page=browser.new_page(viewport={KEY_WIDTH:WIDTH,KEY_HEIGHT:HEIGHT})
            errors=[]
            page.on(ON_PAGEERROR,lambda err:errors.append(str(err)))
            page.set_default_timeout(SET_DEFAULT_TIMEOUT_ARGUMENT_1)
            page.goto(url)
            def shot(name):
                if os.environ.get(GET_CAPTURE):
                    page.screenshot(path=str(Path(os.environ[ENVIRON_CAPTURE])/(name+".png")))
            for name,provider in [(TEXT_ARI,TEXT_CLAUDE),(TEXT_LEE,TEXT_CODEX)]:
                page.click(".team [data-do=add]")
                page.fill("[name=name]",name)
                page.fill("[name=role]",FILL_ENGINEER)
                page.select_option("[name=provider]",provider)
                if provider==PROVIDER_CLAUDE:page.select_option("[name=runtime]",SELECT_OPTION_SBX)
                page.click("#agent-form [type=submit]")
                expect(page.locator("#agents")).to_contain_text(name)
            page.click("nav [data-view=projects]")
            page.click("[data-do=stack]")
            expect(page.locator("#tech-list")).to_contain_text(TO_CONTAIN_TEXT_CUSTOM_WIDGET)
            shot(SHOT_REGISTRY)
            page.locator(".tech-item",has_text="River SDK").locator(LOCATOR_BUTTON).click()
            expect(page.locator("[name=members]").first).not_to_be_checked()
            expect(page.locator("[name=grants]")).to_be_disabled()
            page.locator("[name=members]").first.check()
            page.check("[name=grants]")
            page.click("#tech-form [type=submit]")
            assert not (root/ROOT_SECRET).exists()
            page.click("[data-stack=allow]")
            expect(page.locator("#tech-list")).to_contain_text("1 SBX grant")
            page.click("[data-stack=add]")
            page.fill("[name=name]","Private Tool")
            page.fill("[name=category]","New category")
            page.click("#tech-form [type=submit]")
            expect(page.locator("#tech-list")).to_contain_text("New category")
            with page.expect_download() as download:
                page.click("[data-stack=export]")
            bundle=json.loads(download.value.path().read_text())
            assert len(bundle[BUNDLE_STACK])==LEN_LIMIT and not any(X_AGENTS in entry or X_GRANTS in entry for entry in bundle[BUNDLE_STACK])
            page.keyboard.press(PRESS_ESCAPE)
            page.click("nav [data-view=office]")
            page.click("#team-talk")
            page.fill("[name=topic]","cache invalidation")
            page.select_option("[name=turns]",SELECT_OPTION_2)
            page.click("#talk-form [type=submit]")
            expect(page.locator("#messages")).to_contain_text("The old value stays")
            assert not (root/ROOT_GRANT).exists()
            page.click(".new")
            page.fill("#task-form [name=title]","Update the SDK")
            page.select_option("#task-form [name=agent]",SELECT_OPTION_1)
            page.click("#task-form [type=submit]")
            expect(page.locator("#detail")).to_contain_text("SDK work complete.")
            assert not (repo/REPO_FEATURE_TXT).exists()
            assert not errors,errors
            assert not any(b"fake-secret-only" in stored_file.read_bytes() for stored_file in (root/ROOT_DB).rglob("*.json"))
            print("Stack, scoped grants, skills, model exchange, read-only restrictions and file import passed.")
            browser.close()
    finally:
        server.terminate()
        server.wait(timeout=TIMEOUT)
