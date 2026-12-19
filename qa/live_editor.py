"""Linux/macOS smoke test for live edits in a silent provider process."""
import json
import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
from urllib.request import Request, urlopen

from playwright.sync_api import expect, sync_playwright

binary = Path(os.environ.get("BITCREW", "./bitcrew")).resolve()
with TemporaryDirectory() as folder:
    root = Path(folder).resolve()
    repo = root / "source"
    repo.mkdir()
    subprocess.run(["git", "init", "-qb", "main", repo], check=True)
    (repo / "message.txt").write_text("original\n")
    subprocess.run(["git", "-C", repo, "add", "message.txt"], check=True)
    subprocess.run(["git", "-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.org",
                    "-c", "commit.gpgsign=false", "commit", "-qm", "Initial"], check=True)

    # No provider account, network call or edits in the original checkout.
    fixture = root / "codex"
    fixture.write_text("""#!/bin/sh
set -eu
cat >/dev/null
echo 'first edit' >message.txt
while [ ! -f "$FIXTURE/continue" ]; do sleep .1; done
echo 'second edit' >message.txt
while [ ! -f "$FIXTURE/done" ]; do sleep .1; done
echo '{"type":"item.completed","item":{"type":"agent_message","text":"Done"}}'
""")
    fixture.chmod(0o700)
    server = subprocess.Popen(
        [binary, "--repo", repo, "--no-open", "--port", "0", "--state-dir", root / "db"],
        env={**os.environ, "PATH": str(root) + os.pathsep + os.environ["PATH"], "FIXTURE": str(root)},
        stdout=subprocess.PIPE, text=True,
    )
    try:
        server.stdout.readline()
        url = server.stdout.readline().strip()
        base, token = url.split("#")

        def action(**body):
            req = Request(base + "api/action", data=json.dumps(body).encode(),
                          headers={"Content-Type": "application/json", "X-Bitcrew": token})
            with urlopen(req, timeout=5) as response:
                return json.load(response)["id"]

        engineer = action(action="agent", profile=dict(
            name="River", role="Engineer", gender="woman", tone=1,
            access="edit", provider="codex", timeout=1, desk=1,
        ))
        action(action="task", agent=engineer, title="Update the message")
        with sync_playwright() as pw:
            browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM", "/usr/bin/chromium"))
            tab = browser.new_page(viewport={"width": 1440, "height": 900})
            tab.set_default_timeout(10000)
            errors = []
            tab.on("pageerror", lambda e: errors.append(str(e)))
            tab.goto(url)
            tab.locator("#agents .agent").first.click()
            tab.locator("#shoulder [data-panel='0']").click()
            editor = tab.locator("#console-output")
            expect(editor).to_contain_text("+first edit", timeout=8000)
            (root / "continue").touch()
            expect(editor).to_contain_text("+second edit", timeout=8000)
            (root / "done").touch()
            expect(tab.locator("#detail")).to_contain_text("Git patch", timeout=8000)
            expect(editor).to_contain_text("+second edit")
            assert not errors, errors
            browser.close()
        assert (repo / "message.txt").read_text() == "original\n"
        print("Live editor refreshed while the provider was silent, then displayed the final patch.")
    finally:
        server.terminate()
        server.wait(timeout=8)
