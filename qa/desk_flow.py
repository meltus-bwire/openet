"""Local subprocess checks. The fake runtime and review CLI never access a remote."""
import json
import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory
from urllib.request import Request, urlopen
from time import sleep

binary=Path(os.environ.get("BITCREW","./bitcrew")).resolve()
with TemporaryDirectory() as tmp:
    root=Path(tmp)
    repo=root/"project"
    sp.run(["git","init","-qb","main",repo],check=True)
    (repo/"base").write_text("seed")
    sp.run(["git","-C",repo,"add","."],check=True)
    sp.run(["git","-C",repo,"-c","user.name=Test","-c","user.email=test@example.com","-c","commit.gpgsign=false","commit","-qm","Seed"],check=True)

    def fixture(name,body):
        exe=root/name
        exe.write_text("#!/usr/bin/env python3\nimport os,sys,json,pathlib\n"
                       "root=pathlib.Path(os.environ['FIXTURE']);a=sys.argv[1:]\n"+body)
        exe.chmod(0o700)
        return str(exe)

    fixture("sbx",r"""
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
    fixture("coderabbit",r"""
assert a[0]=="review" and "--committed" in a
print(json.dumps(dict(type="finding",comment="Fix the test",fileName="change",startLine=1)))
print(json.dumps(dict(type="complete",outcome="completed",status="review_completed")))
""")
    adapter=fixture("example",r"""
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
    definitions=root/"adapters.json"
    definitions.write_text(json.dumps([dict(id="ext-"+k,kind=k,executable=adapter) for k in
                                        ("runtime","provider","forge","review","deploy")]))
    def start():
        server=sp.Popen([binary,"--repo",repo,"--state-dir",root/"db","--adapters",definitions,
                         "--no-open","--port","0"],stdout=sp.PIPE,text=True,
                        env={**os.environ,"FIXTURE":str(root),"PATH":str(root)+os.pathsep+os.environ["PATH"]})
        server.stdout.readline()
        url,token=server.stdout.readline().strip().split("#")
        return server,url,token

    def api(path,body=None):
        request=Request(url+"api/"+path,data=json.dumps(body).encode() if body else None,
                        headers={"Content-Type":"application/json","X-Bitcrew":token})
        with urlopen(request,timeout=8) as r:return json.load(r)
    def act(**body):return api("action",body)["id"]
    def until(test):
        for i in range(200):
            rows=api("state")["tasks"]
            if test(rows):return rows
            sleep(.08)
        raise AssertionError(rows)

    server,url,token=start()
    try:
        profile=dict(name="Rin",role="Engineer",timeout=2,provider="claude",gender="woman",tone=1,
                     desk=1,access="edit",sandbox=dict(mode="sbx",network="policy",reuse=True))
        who=act(action="agent",profile=profile)
        act(action="workflow",workflow=dict(reviewer="CodeRabbit",reviewNew=True,correct=True))
        act(action="task",agent=who,title="Build a feature")
        rows=until(lambda x:len(x)==2 and x[-1]["reportStatus"]=="Completed")
        assert rows[0]["next"]==rows[1]["id"] and rows[1]["state"]=="review"
        t=api("tasks/"+rows[1]["id"])
        assert "corrected" in t["diff"] and "first version" not in t["diff"]
        assert (root/"calls").read_text().splitlines()==["create","exec","stop","exec","stop"]
        assert not (repo/"change").exists()
        act(action="done",id=t["id"])
        for k in ["deploy","forge","review"]:
            assert api("extension",dict(confirm=True,id="ext-"+k,task=t["id"],commit=t["commit"]))["result"]=="Ran "+k
        act(action="workflow",workflow=dict(reviewer="You"))
        server.terminate()
        server.wait(timeout=8)
        server,url,token=start()
        act(action="task",agent=who,title="Another task")
        until(lambda x:len(x)==3 and x[-1]["state"]=="review")
        assert (root/"calls").read_text().splitlines()[-2:]==["exec","stop"]
        for i,kind in enumerate(["provider","runtime"],start=2):
            agent=act(action="agent",profile={**profile,"name":kind,"desk":i,
                "provider":"ext-provider" if kind=="provider" else "codex",
                "sandbox":{"mode":"native" if kind=="provider" else "ext-runtime"}})
            task=act(action="task",agent=agent,title="Check adapter")
            until(lambda x:x[-1]["id"]==task and x[-1]["state"]=="review")
            assert api("tasks/"+task)["result"]=="Ran "+kind
        print("Dedicated workspace reuse, one correction, restart and five extension types passed.")
    finally:
        server.terminate()
        server.wait(timeout=8)
