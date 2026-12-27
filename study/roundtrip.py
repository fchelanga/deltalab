"""Exercise the patch executable across process boundaries."""
from pathlib import Path
import json
import subprocess
import tempfile

TOOL=Path(__file__).resolve().parents[1]/"bin/deltapatch"


def run(*args,fail=False):
    result=subprocess.run([str(TOOL),*args],capture_output=True,timeout=15)
    if result.stdout or bool(result.returncode)!=fail:
        raise ValueError((args,result.returncode,result.stderr))


def main():
    with tempfile.TemporaryDirectory() as temp:
        a,b,p,x,y,z=[Path(temp)/s for s in ("a","b","data.json","x","y","z")]
        a.write_bytes(b"before\r\n"+b"\xff\x00\n"*80+b"tail")
        b.write_bytes(b"after\n"+b"\xff\x00\n"*80+b"tail\n")
        run("make",a,b,p)
        run("apply",a,p,x)
        run("reverse",x,p,y)
        if x.read_bytes()!=b.read_bytes() or y.read_bytes()!=a.read_bytes():
            raise ValueError("byte mismatch")
        run("apply",a,p,y,fail=True)
        if y.read_bytes()!=a.read_bytes(): raise ValueError("overwrote an existing file")
        run("apply",b,p,z,fail=True)
        doc=json.loads(p.read_text())
        doc["after_sha256"]="0"*64
        p.write_text(json.dumps(doc))
        run("apply",a,p,z,fail=True)
        if z.exists():raise ValueError("unexpected output")
        print("Forward, inverse, wrong-source, no-overwrite and corrupt-target checks passed")


if __name__=="__main__":
    main()
