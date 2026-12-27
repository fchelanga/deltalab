"""Subprocess equivalence and separately counted intentional deviations."""
from __future__ import annotations
import concurrent.futures as cf
import hashlib
import json
import os
import platform
import random
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SEED = 10314
ENV = dict(os.environ, TZ="UTC", LC_ALL="C", COLUMNS="80", PYTHONUTF8="1",
           PYTHONDONTWRITEBYTECODE="1", PYTHON_COLORS="0")


def fixtures():
    for label, a, b in [
        ("empty", "", ""), ("identity", "same\n", "same\n"),
        ("insert", "", "x\ny\n"), ("delete", "x\n", ""),
        ("terminate", "last", "last\n"), ("change", "foo\nabc\n", "foo\nxyz\n"),
        ("crlf", "a\r\nb\rc", "a\nb\nc\n"),
        ("newline", "a\n\n", "\n\n\n"),
        ("escaped", "html <p> & 🐢\n", "html <br> & 🗺\n"),
        ("accents", "café\t  tea\n", "cafe\u0301\t  tea\n"),
        ("align", "alpha\nplus\nomega\n", "beta\nomXga\n"),
        ("similar", "hello world\nbetter\n", "hello worLd\nbetter!\n"),
        ("tab", "\thello\tthere\n", "        hello\tthere\n"),
        ("switch", "one\ntwo\nthree\n", "three\ntwo\none\n"),
        ("spaced", "x\n"+"k\n"*12+"z\n", "y\n"+"k\n"*12+"q\n"),
        ("split", "1\n2\n3\n4\n5\n6\n7\n8\n", "x\n2\n3\n4\n5\n6\n7\ny\n"),
        ("missing-tail", "the end", "the End"),
        ("autojunk199", "x\n"+"a\n"*198, "y\n"+"a\n"*198),
        ("autojunk200", "x\n"+"a\n"*199, "y\n"+"a\n"*199),
        ("threshold", "abCd\n", "abcd\n"),
    ]:
        yield label, a.encode(), b.encode()
    rng = random.Random(SEED)
    for i in range(48):
        words = ["alpha","alpHa","alpha!","\tstamp","  "," ","","ok","x","π","<b>","café"]
        a = rng.choices(words, k=rng.randrange(1,24))
        b = a.copy()
        for _ in range(rng.randrange(1,12)):
            p = rng.randint(0,len(b))
            b[p:p+rng.randrange(3)] = rng.choices(words,k=rng.randrange(3))
        def encode(items):
            return (rng.choice(["\n","\r","\r\n"]).join(items)+rng.choice(["","\n"])).encode()
        yield f"seed-{i}",encode(a),encode(b)


def cases():
    modes = ["", "-u", "-n", "-m", "-cm -l1", "-ul0", "-l 1", "-cm -l0"]
    for label,a,b in fixtures():
        for mode in modes:
            yield label,mode.split()+["before","after"],a,b,"exact"
    for opts in ["--help","-h","","before","-u before after extra","--bad before after",
                 "-l","-l nope before after","--lines=2 before after","-unm before after",
                 "before -u after","-n -- before after","-l 0 before after"]:
        yield "args",opts.split(),b"x",b"y","exact"
    for args in [["absent","after"],["before","absent"],[".","after"],["-m","before","."]]:
        yield "exception",args,b"x",b"y","exception"
    for data in [b"\xff",b"\xc2",b"a\xed\xa0\x80",b"\xf0\x98"]:
        yield "bad-utf8",["before","after"],data,b"ok","class"
    yield "negative-context",["-u","-l","-2","before","after"],b"a",b"b","reject"
    yield "html-path",["-m","<label>","after"],b"a",b"b","escape"


def snapshot(d):
    return {p.name:(p.read_bytes(),p.stat().st_mode,p.stat().st_mtime_ns) for p in d.iterdir()}


def one(case):
    label,args,a,b,policy=case
    with tempfile.TemporaryDirectory() as directory:
        d=Path(directory)
        for i,(name,content) in enumerate([("<label>" if label=="html-path" else "before",a),("after",b)]):
            p=d/name
            p.write_bytes(content)
            os.utime(p,ns=(1700000000000000000,1700000000000000000+i*123456000))
        initial=snapshot(d)
        def run(cmd):
            r=subprocess.run([*cmd,*args],cwd=d,env=ENV,stdin=subprocess.DEVNULL,
                             capture_output=True,timeout=20)
            assert snapshot(d)==initial,"unexpected file edit"
            return r.returncode,r.stdout,r.stderr
        py=run([sys.executable,str(ROOT/"reference/diff.py")])
        go=run([str(ROOT/"bin/pydiff")])
        if policy=="exact":
            ok=py==go
        elif policy=="exception":
            ok=py[:2]==go[:2] and py[2].splitlines(keepends=True)[-1]==go[2]
        elif policy=="class":
            ok=py[:2]==go[:2]==(1,b"") and go[2].startswith(b"UnicodeDecodeError:") and b"UnicodeDecodeError:" in py[2]
        elif policy=="reject":
            ok=go[0]==2 and b"nonnegative" in go[2]
        else:
            ok=py[0]==go[0]==0 and py[1].replace(b"<label>",b"&lt;label&gt;")==go[1]
        row=dict(label=label,argv=args,policy=policy,passed=ok,status=go[0],
                 stdout_sha256=hashlib.sha256(go[1]).hexdigest())
        if not ok:
            import difflib
            row["delta"]="".join(difflib.unified_diff(
                (py[1]+py[2]).decode().splitlines(True),(go[1]+go[2]).decode().splitlines(True),n=0))[:700]
        return row


def main():
    with cf.ThreadPoolExecutor(4) as pool:
        rows=list(pool.map(one,cases()))
    summary={policy:sum(r["policy"]==policy and r["passed"] for r in rows)
             for policy in sorted(set(r["policy"] for r in rows))}
    failures=[r for r in rows if not r["passed"]]
    result=dict(python=platform.python_version(),seed=SEED,total=len(rows),passes=summary,
                failures=len(failures),rows=rows)
    (ROOT/"evidence/compatibility.json").write_text(json.dumps(result,indent=2)+"\n")
    print(summary,len(failures),"failures")
    for r in failures[:3]:
        print(r["label"],r["argv"],r["delta"][:350])
    return bool(failures)


if __name__=="__main__":
    sys.exit(main())
