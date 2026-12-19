"""Linux/macOS. Simulate a slow Claude kit, then a warm second speaker.
Set SBX_TEST_DELAY=125 to cross the old two-minute cutoff. No real providers.
"""
import json
import os
from pathlib import Path
import subprocess as sp
from tempfile import TemporaryDirectory
import time
from urllib.request import Request, urlopen

exe = Path(os.environ.get("BITCREW", "./bitcrew")).resolve()
delay = float(os.environ.get("SBX_TEST_DELAY", "1"))
with TemporaryDirectory() as directory:
    root = Path(directory)
    repo = root / "repo"
    sp.run(["git", "init", "-qb", "main", repo], check=True)
    sp.run(["git", "-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com",
            "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-qm", "Test"], check=True)
    stub = root / "sbx"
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
    stub.chmod(0o700)
    env = {**os.environ, "TEST_DIR":str(root), "DELAY":str(delay),
           "PATH":str(root)+os.pathsep+os.environ["PATH"]}
    server = sp.Popen([exe, "--no-open", "--port", "0", "--repo", repo,
                       "--state-dir", root / "store"], stdout=sp.PIPE, text=True, env=env)
    try:
        print(server.stdout.readline().strip(), flush=True)
        base, token = server.stdout.readline().strip().split("#")
        def api(**action):
            req = Request(base + ("api/action" if action else "api/state"),
                          data=json.dumps(action).encode() if action else None,
                          headers={"Content-Type":"application/json", "X-Bitcrew":token})
            with urlopen(req, timeout=5) as response:
                return json.load(response)
        for name in ["Nova", "Kai"]:
            api(action="agent", profile=dict(name=name, role="Engineer", gender="man", tone=1,
                avatar=1, access="edit", provider="claude", timeout=5,
                sandbox=dict(mode="sbx", network="policy", claudePermissions="full")))
        start = time.monotonic()
        api(action="conversation", scene="talk", assignments=[1,2], turns=2)
        stages = set()
        while True:
            state = api()
            if not state.get("conversation"):
                break
            stages.add(state["conversation"].get("startingSBX", False))
            assert time.monotonic()-start < delay+12
            time.sleep(0.2)
        print(round(time.monotonic()-start, 2), "seconds", [m["body"] for m in state["messages"]], flush=True)
        assert [m.get("agent") for m in state["messages"]] == [1, 2], state["messages"]
        assert (root / "trace").read_text().splitlines() == ["create","exec","rm"]*2
        assert True in stages
        assert not list(root.glob("bitcrew-*"))
        print("Both read-only turns completed and both sandboxes were removed.")
    finally:
        server.terminate()
        server.wait(timeout=8)
