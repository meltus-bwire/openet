import json
import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
from urllib.request import Request, urlopen

from playwright.sync_api import expect, sync_playwright

ACCESS_EDIT = "edit"
ACTION_AGENT = "agent"
ACTION_TASK = "task"
ACTION_TIMEOUT = 5
BASE_API_ACTION = "api/action"
CHMOD_ARGUMENT_1 = 0o700
CONTENT_TYPE_APPLICATION_JSON = "application/json"
ENVIRON_PATH = "PATH"
GENDER_WOMAN = "woman"
GETENV_CHROMIUM = "CHROMIUM"
GET_OPENET = "OPENET"
HEIGHT = 900
KEY_CONTENT_TYPE = "Content-Type"
KEY_FIXTURE = "FIXTURE"
KEY_HEIGHT = "height"
KEY_PATH = "PATH"
KEY_WIDTH = "width"
KEY_X_OPENET = "X-Openet"
LOAD_ID = "id"
NAME_RIVER = "River"
ON_PAGEERROR = "pageerror"
POPEN_0 = "0"
POPEN_NO_OPEN = "--no-open"
POPEN_PORT = "--port"
POPEN_REPO = "--repo"
POPEN_STATE_DIR = "--state-dir"
PROVIDER_CODEX = "codex"
READ_TEXT_ORIGINAL = "original\n"
REPO_MESSAGE_TXT = "message.txt"
ROLE_ENGINEER = "Engineer"
ROOT_CODEX = "codex"
ROOT_CONTINUE = "continue"
ROOT_DB = "db"
ROOT_DONE = "done"
ROOT_SOURCE = "source"
RUN_ADD = "add"
RUN_C = "-C"
RUN_COMMIT = "commit"
RUN_COMMIT_GPGSIGN_FALSE = "commit.gpgsign=false"
RUN_C_2 = "-c"
RUN_GIT = "git"
RUN_INIT = "init"
RUN_INITIAL = "Initial"
RUN_MAIN = "main"
RUN_MESSAGE_TXT = "message.txt"
RUN_QB = "-qb"
RUN_QM = "-qm"
RUN_USER_EMAIL_TEST_EXAMPLE_ORG = "user.email=test@example.org"
RUN_USER_NAME_TEST = "user.name=Test"
SET_DEFAULT_TIMEOUT_ARGUMENT_1 = 10000
TIMEOUT = 8000
TIMEOUT_2 = 8
WIDTH = 1440
WRITE_TEXT_ORIGINAL = "original\n"


binary = Path(os.environ.get(GET_OPENET, "./openet")).resolve()
with TemporaryDirectory() as folder:
    root = Path(folder).resolve()
    repo = root / ROOT_SOURCE
    repo.mkdir()
    subprocess.run([RUN_GIT, RUN_INIT, RUN_QB, RUN_MAIN, repo], check=True)
    (repo / REPO_MESSAGE_TXT).write_text(WRITE_TEXT_ORIGINAL)
    subprocess.run([RUN_GIT, RUN_C, repo, RUN_ADD, RUN_MESSAGE_TXT], check=True)
    subprocess.run([RUN_GIT, RUN_C, repo, RUN_C_2, RUN_USER_NAME_TEST, RUN_C_2, RUN_USER_EMAIL_TEST_EXAMPLE_ORG,
                    RUN_C_2, RUN_COMMIT_GPGSIGN_FALSE, RUN_COMMIT, RUN_QM, RUN_INITIAL], check=True)

    fixture = root / ROOT_CODEX
    fixture.write_text("""#!/bin/sh
set -eu
cat >/dev/null
echo 'first edit' >message.txt
while [ ! -f "$FIXTURE/continue" ]; do sleep .1; done
echo 'second edit' >message.txt
while [ ! -f "$FIXTURE/done" ]; do sleep .1; done
echo '{"type":"item.completed","item":{"type":"agent_message","text":"Done"}}'
""")
    fixture.chmod(CHMOD_ARGUMENT_1)
    server = subprocess.Popen(
        [binary, POPEN_REPO, repo, POPEN_NO_OPEN, POPEN_PORT, POPEN_0, POPEN_STATE_DIR, root / ROOT_DB],
        env={**os.environ, KEY_PATH: str(root) + os.pathsep + os.environ[ENVIRON_PATH], KEY_FIXTURE: str(root)},
        stdout=subprocess.PIPE, text=True,
    )
    try:
        server.stdout.readline()
        url = server.stdout.readline().strip()
        base, token = url.split("#")

        def action(**body):
            req = Request(base + BASE_API_ACTION, data=json.dumps(body).encode(),
                          headers={KEY_CONTENT_TYPE: CONTENT_TYPE_APPLICATION_JSON, KEY_X_OPENET: token})
            with urlopen(req, timeout=ACTION_TIMEOUT) as response:
                return json.load(response)[LOAD_ID]

        engineer = action(action=ACTION_AGENT, profile=dict(
            name=NAME_RIVER, role=ROLE_ENGINEER, gender=GENDER_WOMAN, tone=1,
            access=ACCESS_EDIT, provider=PROVIDER_CODEX, timeout=1, desk=1,
        ))
        action(action=ACTION_TASK, agent=engineer, title="Update the message")
        with sync_playwright() as pw:
            browser = pw.chromium.launch(executable_path=os.getenv(GETENV_CHROMIUM, "/usr/bin/chromium"))
            tab = browser.new_page(viewport={KEY_WIDTH: WIDTH, KEY_HEIGHT: HEIGHT})
            tab.set_default_timeout(SET_DEFAULT_TIMEOUT_ARGUMENT_1)
            errors = []
            tab.on(ON_PAGEERROR, lambda error: errors.append(str(error)))
            tab.goto(url)
            tab.locator("#agents .agent").first.click()
            tab.locator("#shoulder [data-panel='0']").click()
            editor = tab.locator("#console-output")
            expect(editor).to_contain_text("+first edit", timeout=TIMEOUT)
            (root / ROOT_CONTINUE).touch()
            expect(editor).to_contain_text("+second edit", timeout=TIMEOUT)
            (root / ROOT_DONE).touch()
            expect(tab.locator("#detail")).to_contain_text("Git patch", timeout=TIMEOUT)
            expect(editor).to_contain_text("+second edit")
            assert not errors, errors
            browser.close()
        assert (repo / REPO_MESSAGE_TXT).read_text() == READ_TEXT_ORIGINAL
        print("Live editor refreshed while the provider was silent, then displayed the final patch.")
    finally:
        server.terminate()
        server.wait(timeout=TIMEOUT_2)
