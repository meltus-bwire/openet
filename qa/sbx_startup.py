import json
import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory
import time
from urllib.request import Request, urlopen

ACCESS_EDIT = "edit"
ACTION_AGENT = "agent"
ACTION_CONVERSATION = "conversation"
API_TIMEOUT = 5
ASSIGNMENTS_Y = 2
BASE_API_ACTION = "api/action"
BASE_API_STATE = "api/state"
CHMOD_ARGUMENT_1 = 0o700
CONTENT_TYPE_APPLICATION_JSON = "application/json"
DELAY_OFFSET = 12
ENVIRON_PATH = "PATH"
FACTOR = 2
GENDER_MAN = "man"
GET_1 = "1"
GET_AGENT = "agent"
GET_CONVERSATION = "conversation"
GET_OPENET = "OPENET"
GET_SBX_TEST_DELAY = "SBX_TEST_DELAY"
GET_STARTING_SBX = "startingSBX"
GLOB_OPENET = "openet-*"
KEY_CONTENT_TYPE = "Content-Type"
KEY_DELAY = "DELAY"
KEY_PATH = "PATH"
KEY_TEST_DIR = "TEST_DIR"
KEY_X_OPENET = "X-Openet"
LIMIT_Y = 2
MODE_SBX = "sbx"
M_BODY = "body"
NETWORK_POLICY = "policy"
PERMISSIONS_FULL = "full"
POPEN_0 = "0"
POPEN_NO_OPEN = "--no-open"
POPEN_PORT = "--port"
POPEN_REPO = "--repo"
POPEN_STATE_DIR = "--state-dir"
PRINT_SECONDS = "seconds"
PROVIDER_CLAUDE = "claude"
ROLE_ENGINEER = "Engineer"
ROOT_REPO = "repo"
ROOT_SBX = "sbx"
ROOT_STORE = "store"
ROOT_TRACE = "trace"
ROUND_ARGUMENT_2 = 2
RUN_ALLOW_EMPTY = "--allow-empty"
RUN_C = "-C"
RUN_COMMIT = "commit"
RUN_COMMIT_GPGSIGN_FALSE = "commit.gpgsign=false"
RUN_C_2 = "-c"
RUN_GIT = "git"
RUN_INIT = "init"
RUN_MAIN = "main"
RUN_QB = "-qb"
RUN_QM = "-qm"
RUN_TEST = "Test"
RUN_USER_EMAIL_TEST_EXAMPLE_COM = "user.email=test@example.com"
RUN_USER_NAME_TEST = "user.name=Test"
SCENE_TALK = "talk"
SLEEP_ARGUMENT_1 = 0.2
STATE_CONVERSATION = "conversation"
STATE_MESSAGES = "messages"
TEXT_CREATE = "create"
TEXT_EXEC = "exec"
TEXT_KAI = "Kai"
TEXT_NOVA = "Nova"
TEXT_RM = "rm"
TIMEOUT = 5
TIMEOUT_2 = 8
TURNS = 2


exe = Path(os.environ.get(GET_OPENET, "./openet")).resolve()
delay = float(os.environ.get(GET_SBX_TEST_DELAY, GET_1))
with TemporaryDirectory() as directory:
    root = Path(directory)
    repo = root / ROOT_REPO
    sp.run([RUN_GIT, RUN_INIT, RUN_QB, RUN_MAIN, repo], check=True)
    sp.run([RUN_GIT, RUN_C, repo, RUN_C_2, RUN_USER_NAME_TEST, RUN_C_2, RUN_USER_EMAIL_TEST_EXAMPLE_COM,
            RUN_C_2, RUN_COMMIT_GPGSIGN_FALSE, RUN_COMMIT, RUN_ALLOW_EMPTY, RUN_QM, RUN_TEST], check=True)
    stub = root / ROOT_SBX
    stub.write_text("""#!/usr/bin/env python3
import json, os, sys, time
from pathlib import Path
root = Path(os.environ["TEST_DIR"])
args = sys.argv[1:]
assert args[0] == "--no-input"
op = args[1]
with (root / "trace").open("a") as log:
    print(op, file=log)
if op == "create":
    name = args[args.index("--name")+1]
    assert args[-3] == "claude" and args[-1].endswith(":/project:ro")
    if not (root / "cached").exists():
        print('info: "claude" now ships as a kit; resolving docker.io/sbx/claude:latest', file=sys.stderr, flush=True)
        time.sleep(float(os.environ["DELAY"]))
        (root / "cached").touch()
    (root / name).touch()
elif op == "exec":
    assert "--tools" in args and args[args.index("--tools")+1] == ""
    assert "--dangerously-skip-permissions" not in args
    assert "Read-only office conversation." in sys.stdin.read()
    name = args[args.index("--")-1]
    assert (root / name).exists()
    print(json.dumps({"type":"result", "result":"Reply from " + name}))
elif op == "rm":
    assert args[2] == "--force"
    name = args[3]
    if not (root / name).exists():
        sys.exit("error: sandbox '" + name + "' not found")
    (root / name).unlink()
else:
    raise AssertionError(args)
""")
    stub.chmod(CHMOD_ARGUMENT_1)
    env = {**os.environ, KEY_TEST_DIR:str(root), KEY_DELAY:str(delay),
           KEY_PATH:str(root)+os.pathsep+os.environ[ENVIRON_PATH]}
    server = sp.Popen([exe, POPEN_NO_OPEN, POPEN_PORT, POPEN_0, POPEN_REPO, repo,
                       POPEN_STATE_DIR, root / ROOT_STORE], stdout=sp.PIPE, text=True, env=env)
    try:
        print(server.stdout.readline().strip(), flush=True)
        base, token = server.stdout.readline().strip().split("#")
        def api(**action):
            req = Request(base + (BASE_API_ACTION if action else BASE_API_STATE),
                          data=json.dumps(action).encode() if action else None,
                          headers={KEY_CONTENT_TYPE:CONTENT_TYPE_APPLICATION_JSON, KEY_X_OPENET:token})
            with urlopen(req, timeout=API_TIMEOUT) as response:
                return json.load(response)
        for name in [TEXT_NOVA, TEXT_KAI]:
            api(action=ACTION_AGENT, profile=dict(name=name, role=ROLE_ENGINEER, gender=GENDER_MAN, tone=1,
                avatar=1, access=ACCESS_EDIT, provider=PROVIDER_CLAUDE, timeout=TIMEOUT,
                sandbox=dict(mode=MODE_SBX, network=NETWORK_POLICY, permissions=PERMISSIONS_FULL)))
        start = time.monotonic()
        api(action=ACTION_CONVERSATION, scene=SCENE_TALK, assignments=[1,ASSIGNMENTS_Y], turns=TURNS)
        stages = set()
        while True:
            state = api()
            if not state.get(GET_CONVERSATION):
                break
            stages.add(state[STATE_CONVERSATION].get(GET_STARTING_SBX, False))
            assert time.monotonic()-start < delay+DELAY_OFFSET
            time.sleep(SLEEP_ARGUMENT_1)
        print(round(time.monotonic()-start, ROUND_ARGUMENT_2), PRINT_SECONDS, [message[M_BODY] for message in state[STATE_MESSAGES]], flush=True)
        assert [message.get(GET_AGENT) for message in state[STATE_MESSAGES]] == [1, LIMIT_Y], state[STATE_MESSAGES]
        assert (root / ROOT_TRACE).read_text().splitlines() == [TEXT_CREATE,TEXT_EXEC,TEXT_RM]*FACTOR
        assert True in stages
        assert not list(root.glob(GLOB_OPENET))
        print("Both read-only turns completed and both sandboxes were removed.")
    finally:
        server.terminate()
        server.wait(timeout=TIMEOUT_2)
