import json
import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory
from urllib.request import Request, urlopen
from time import sleep

ACCESS_EDIT = "edit"
ACTION_AGENT = "agent"
ACTION_DONE = "done"
ACTION_TASK = "task"
ACTION_WORKFLOW = "workflow"
API_ACTION = "action"
API_EXTENSION = "extension"
API_ID = "id"
API_RESULT = "result"
API_STATE = "state"
API_TASKS = "tasks"
API_TIMEOUT = 8
CONTENT_TYPE_APPLICATION_JSON = "application/json"
ENUMERATE_PROVIDER = "provider"
ENUMERATE_RUNTIME = "runtime"
ENVIRON_PATH = "PATH"
FIXTURE_CHMOD_ARGUMENT_1 = 0o700
FIXTURE_CODERABBIT = "coderabbit"
FIXTURE_EXAMPLE = "example"
FIXTURE_SBX = "sbx"
GENDER_WOMAN = "woman"
GET_OPENET = "OPENET"
KEY_CONTENT_TYPE = "Content-Type"
KEY_DESK = "desk"
KEY_FIXTURE = "FIXTURE"
KEY_MODE = "mode"
KEY_NAME = "name"
KEY_PATH = "PATH"
KEY_PROVIDER = "provider"
KEY_SANDBOX = "sandbox"
KEY_X_OPENET = "X-Openet"
KIND_PROVIDER = "provider"
K_EXT = "ext-"
LEN_LIMIT = 2
LEN_LIMIT_2 = 3
MODE_EXT_RUNTIME = "ext-runtime"
MODE_NATIVE = "native"
MODE_SBX = "sbx"
NAME_RIN = "Rin"
NETWORK_POLICY = "policy"
POPEN_0 = "0"
POPEN_ADAPTERS = "--adapters"
POPEN_NO_OPEN = "--no-open"
POPEN_PORT = "--port"
POPEN_REPO = "--repo"
POPEN_STATE_DIR = "--state-dir"
PROVIDER_CLAUDE = "claude"
PROVIDER_CODEX = "codex"
PROVIDER_EXT_PROVIDER = "ext-provider"
REPO_BASE = "base"
REPO_CHANGE = "change"
REVIEWER_CODE_RABBIT = "CodeRabbit"
REVIEWER_YOU = "You"
ROLE_ENGINEER = "Engineer"
ROOT_ADAPTERS_JSON = "adapters.json"
ROOT_CALLS = "calls"
ROOT_DB = "db"
ROOT_PROJECT = "project"
ROWS_ID = "id"
ROWS_NEXT = "next"
ROWS_REVIEW = "review"
ROWS_STATE = "state"
ROWS_TASKS = "tasks/"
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
RUN_USER_EMAIL_TEST_EXAMPLE_COM = "user.email=test@example.com"
RUN_USER_NAME_TEST = "user.name=Test"
SPLITLINES_BOUND = 2
SPLITLINES_CREATE = "create"
SPLITLINES_EXEC = "exec"
SPLITLINES_STOP = "stop"
START = 2
TASK_TASKS = "tasks/"
TEXT_DEPLOY = "deploy"
TEXT_FORGE = "forge"
TEXT_PROVIDER = "provider"
TEXT_REVIEW = "review"
TEXT_RUNTIME = "runtime"
TIMEOUT = 2
TIMEOUT_2 = 8
T_COMMIT = "commit"
T_CORRECTED = "corrected"
T_DIFF = "diff"
T_ID = "id"
UNTIL_RANGE_ARGUMENT_1 = 200
UNTIL_SLEEP_ARGUMENT_1 = .08
URL_API = "api/"
WRITE_TEXT_SEED = "seed"
X_COMPLETED = "Completed"
X_ID = "id"
X_REPORT_STATUS = "reportStatus"
X_REVIEW = "review"
X_STATE = "state"


binary=Path(os.environ.get(GET_OPENET,"./openet")).resolve()
with TemporaryDirectory() as tmp:
    root=Path(tmp)
    repo=root/ROOT_PROJECT
    sp.run([RUN_GIT,RUN_INIT,RUN_QB,RUN_MAIN,repo],check=True)
    (repo/REPO_BASE).write_text(WRITE_TEXT_SEED)
    sp.run([RUN_GIT,RUN_C,repo,RUN_ADD,"."],check=True)
    sp.run([RUN_GIT,RUN_C,repo,RUN_C_2,RUN_USER_NAME_TEST,RUN_C_2,RUN_USER_EMAIL_TEST_EXAMPLE_COM,RUN_C_2,RUN_COMMIT_GPGSIGN_FALSE,RUN_COMMIT,RUN_QM,RUN_SEED],check=True)

    def fixture(name,body):
        exe=root/name
        exe.write_text("#!/usr/bin/env python3\nimport os,sys,json,pathlib\n"
                       "root=pathlib.Path(os.environ['FIXTURE']);a=sys.argv[1:]\n"+body)
        exe.chmod(FIXTURE_CHMOD_ARGUMENT_1)
        return str(exe)

    fixture(FIXTURE_SBX,r"""
with (root/"calls").open("a") as f:f.write(a[1]+"\n")
if a[1]=="create":
    assert not (root/"machine").exists()
    (root/"machine").write_text(a[a.index("--name")+1])
elif a[1]=="exec":
    assert (root/"machine").read_text()==a[4]
    assert "--dangerously-skip-permissions" in a
    prompt=sys.stdin.read()
    source=pathlib.Path("source")
    assert (source/"base").read_text()=="seed"
    if not (source/"change").exists():
        (source/"change").write_text("first version")
    else:
        assert "Fix the test" in prompt and (source/"change").read_text()=="first version"
        (source/"change").write_text("corrected")
    print(json.dumps(dict(type="result",result="Updated.")))
elif a[1]=="stop":
    assert (root/"machine").read_text()==a[-1]
else:raise AssertionError(a)
""")
    fixture(FIXTURE_CODERABBIT,r"""
assert a[0]=="review" and "--committed" in a
print(json.dumps(dict(type="finding",comment="Fix the test",fileName="change",startLine=1)))
print(json.dumps(dict(type="complete",outcome="completed",status="review_completed")))
""")
    adapter=fixture(FIXTURE_EXAMPLE,r"""
data=json.load(sys.stdin)
assert data["protocol"]==1
if data["kind"] in ["provider","runtime"]:
    assert data["write"]
    if data["kind"]=="runtime":assert not pathlib.Path(".git").exists()
    pathlib.Path("example").write_text("test")
else:
    assert data["commit"] and pathlib.Path("change").read_text()=="corrected"
print(json.dumps(dict(type="result",result="Ran "+data["kind"])))
""")
    definitions=root/ROOT_ADAPTERS_JSON
    definitions.write_text(json.dumps([dict(id=K_EXT+adapter_kind,kind=adapter_kind,executable=adapter) for adapter_kind in
                                        (TEXT_RUNTIME,TEXT_PROVIDER,TEXT_FORGE,TEXT_REVIEW,TEXT_DEPLOY)]))
    def start():
        server=sp.Popen([binary,POPEN_REPO,repo,POPEN_STATE_DIR,root/ROOT_DB,POPEN_ADAPTERS,definitions,
                         POPEN_NO_OPEN,POPEN_PORT,POPEN_0],stdout=sp.PIPE,text=True,
                        env={**os.environ,KEY_FIXTURE:str(root),KEY_PATH:str(root)+os.pathsep+os.environ[ENVIRON_PATH]})
        server.stdout.readline()
        url,token=server.stdout.readline().strip().split("#")
        return server,url,token

    def api(path,body=None):
        request=Request(url+URL_API+path,data=json.dumps(body).encode() if body else None,
                        headers={KEY_CONTENT_TYPE:CONTENT_TYPE_APPLICATION_JSON,KEY_X_OPENET:token})
        with urlopen(request,timeout=API_TIMEOUT) as response:return json.load(response)
    def act(**body):return api(API_ACTION,body)[API_ID]
    def until(test):
        for index in range(UNTIL_RANGE_ARGUMENT_1):
            rows=api(API_STATE)[API_TASKS]
            if test(rows):return rows
            sleep(UNTIL_SLEEP_ARGUMENT_1)
        raise AssertionError(rows)

    server,url,token=start()
    try:
        profile=dict(name=NAME_RIN,role=ROLE_ENGINEER,timeout=TIMEOUT,provider=PROVIDER_CLAUDE,gender=GENDER_WOMAN,tone=1,
                     desk=1,access=ACCESS_EDIT,sandbox=dict(mode=MODE_SBX,network=NETWORK_POLICY,reuse=True))
        who=act(action=ACTION_AGENT,profile=profile)
        act(action=ACTION_WORKFLOW,workflow=dict(reviewer=REVIEWER_CODE_RABBIT,reviewNew=True,correct=True))
        act(action=ACTION_TASK,agent=who,title="Build a feature")
        rows=until(lambda task_rows:len(task_rows)==LEN_LIMIT and task_rows[-1][X_REPORT_STATUS]==X_COMPLETED)
        assert rows[0][ROWS_NEXT]==rows[1][ROWS_ID] and rows[1][ROWS_STATE]==ROWS_REVIEW
        details=api(ROWS_TASKS+rows[1][ROWS_ID])
        assert T_CORRECTED in details[T_DIFF] and "first version" not in details[T_DIFF]
        assert (root/ROOT_CALLS).read_text().splitlines()==[SPLITLINES_CREATE,SPLITLINES_EXEC,SPLITLINES_STOP,SPLITLINES_EXEC,SPLITLINES_STOP]
        assert not (repo/REPO_CHANGE).exists()
        act(action=ACTION_DONE,id=details[T_ID])
        for action_kind in [TEXT_DEPLOY,TEXT_FORGE,TEXT_REVIEW]:
            assert api(API_EXTENSION,dict(confirm=True,id=K_EXT+action_kind,task=details[T_ID],commit=details[T_COMMIT]))[API_RESULT]=="Ran "+action_kind
        act(action=ACTION_WORKFLOW,workflow=dict(reviewer=REVIEWER_YOU))
        server.terminate()
        server.wait(timeout=TIMEOUT_2)
        server,url,token=start()
        act(action=ACTION_TASK,agent=who,title="Another task")
        until(lambda task_rows:len(task_rows)==LEN_LIMIT_2 and task_rows[-1][X_STATE]==X_REVIEW)
        assert (root/ROOT_CALLS).read_text().splitlines()[-SPLITLINES_BOUND:]==[SPLITLINES_EXEC,SPLITLINES_STOP]
        for index,kind in enumerate([ENUMERATE_PROVIDER,ENUMERATE_RUNTIME],start=START):
            agent=act(action=ACTION_AGENT,profile={**profile,KEY_NAME:kind,KEY_DESK:index,
                KEY_PROVIDER:PROVIDER_EXT_PROVIDER if kind==KIND_PROVIDER else PROVIDER_CODEX,
                KEY_SANDBOX:{KEY_MODE:MODE_NATIVE if kind==KIND_PROVIDER else MODE_EXT_RUNTIME}})
            task=act(action=ACTION_TASK,agent=agent,title="Check adapter")
            until(lambda task_rows:task_rows[-1][X_ID]==task and task_rows[-1][X_STATE]==X_REVIEW)
            assert api(TASK_TASKS+task)[API_RESULT]=="Ran "+kind
        print("Dedicated workspace reuse, one correction, restart and five extension types passed.")
    finally:
        server.terminate()
        server.wait(timeout=TIMEOUT_2)
