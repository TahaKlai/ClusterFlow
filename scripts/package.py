"""Run after npm ci and npm run build in frontend. Only allowlisted assets enter the archive."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import zipfile

def go(*args):
    return subprocess.check_output(["go", *args], text=True).strip()

system = go("env", "GOOS")
assert system in ("linux", "windows") and go("env","GOARCH") == "amd64"
out = Path("bin")
out.mkdir(exist_ok=True)
archive = out / f"ClusterFlow-v0.1.0-{system}-x86_64.zip"
os.environ["CGO_ENABLED"] = "0"
files = {}
for name in ["scripts/cluster.mjs","scripts/stop.ps1","scripts/start.sh","scripts/stop.sh",
             "benchmarks/runs.json","QUICKSTART.md","RELEASE.md","config.example"]:
    files[name] = Path(name).read_bytes().replace(b"\r\n",b"\n")
files["scripts/start.ps1"] = b'node "$PSScriptRoot/cluster.mjs"\nexit $LASTEXITCODE\n'
for path in Path("frontend/dist").rglob("*"):
    if path.is_file():
        assert not path.is_symlink() and (path.name in ("index.html","logo.svg") or
            path.parent.name=="assets" and path.suffix in (".js",".css",".woff2"))
        files[path.as_posix()] = path.read_bytes()
assert "frontend/dist/index.html" in files
notices = []
def notice(label, folder):
    notices.append("\n"+label+"\n")
    for path in sorted(folder.iterdir()):
        if path.is_file() and path.name.lower().startswith(("license","notice","copying","ofl.")):
            notices.append(path.read_text(encoding="utf8",errors="replace"))
notice("Go standard library", Path(go("env","GOROOT")))
mods=go("list","-deps","-f","{{if .Module}}{{if not .Module.Main}}{{.Module.Path}} {{.Module.Version}}|{{.Module.Dir}}{{end}}{{end}}","./cmd/coordinator","./cmd/worker")
for item in sorted(set(mods.splitlines())):
    if item:
        name,folder = item.split("|")
        notice(name,Path(folder))
for key,dep in sorted(json.loads(Path("frontend/package-lock.json").read_text())["packages"].items()):
    if key and not dep.get("dev") and (Path("frontend")/key).is_dir():
        notice(key.split("node_modules/")[-1]+" "+dep["version"]+" "+dep.get("license",""),Path("frontend")/key)
files["THIRD_PARTY.txt"]="\n".join(notices).encode()
with tempfile.TemporaryDirectory() as tmp:
    for app in ["coordinator","worker"]:
        name=app+(".exe" if system=="windows" else "")
        binary=Path(tmp)/name
        go("build","-trimpath","-buildvcs=false","-ldflags=-s -w","-o",str(binary),"./cmd/"+app)
        files["bin/"+name]=binary.read_bytes()
with zipfile.ZipFile(archive,"w") as z:
    for name,data in sorted(files.items()):
        info=zipfile.ZipInfo(name)
        info.create_system=3
        info.external_attr=(0o100755 if name.startswith("bin/") or name.endswith(".sh") else 0o100644)<<16
        z.writestr(info,data,zipfile.ZIP_DEFLATED,compresslevel=6)
digest=hashlib.sha256(archive.read_bytes()).hexdigest()
print(digest,archive.name)
archive.with_suffix(".sha256").write_bytes((digest+"  "+archive.name+"\n").encode())

