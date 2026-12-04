#!/usr/bin/env python3
"""grade.py <base-commit> <task> <id>: probe one candidate's diff.

The candidate's diff is applied to the full condition-A tree, so every
condition is graded on the same base and conditions differ only in what
the candidate saw. Writes /srv/out/<id>/probes.json.
"""
import json, os, subprocess as sp, sys, shutil
from pathlib import Path

HERE = Path(__file__).resolve().parent
base, task, rid = sys.argv[1:4]
out = Path("/srv/out") / rid
work = Path("/srv/w") / rid / "SlipStream"
FIX_MAM_ANCESTOR = "46c468c443ff3ebb86fc99347d3a15885d41d1e1"

def sh(cmd, cwd, timeout=1800):
    full = f'eval "$(scripts/native-deps env)" >/dev/null 2>&1; {cmd}'
    try:
        p = sp.run(["bash", "-c", full], cwd=cwd, capture_output=True, text=True, timeout=timeout)
        return p.returncode, (p.stdout + p.stderr)[-4000:]
    except sp.TimeoutExpired:
        return 124, "timeout"

def fresh(name):
    gid = f"grade-{name}"
    sp.run([str(HERE / "build.sh"), base, "A", task, gid], check=True, capture_output=True)
    os.remove(f"/srv/out/{gid}.meta")
    return Path("/srv/w") / gid / "SlipStream"

out.mkdir(parents=True, exist_ok=True)
if work.exists():
    sp.run(["git", "add", "-A"], cwd=work, check=True)
    diff = sp.run(["git", "diff", "--cached", "--binary", "HEAD"], cwd=work, capture_output=True, text=True).stdout
    (out / "diff.patch").write_text(diff)
    stat = sp.run(["git", "diff", "--cached", "--stat", "HEAD"], cwd=work, capture_output=True, text=True).stdout
    (out / "diffstat.txt").write_text(stat)

out.mkdir(parents=True, exist_ok=True)
res = {"task": task, "id": rid, "rejected": []}
g = fresh("g")
p = sp.run(["git", "apply", "--reject", "--whitespace=nowarn", str(out / "diff.patch")], cwd=g, capture_output=True, text=True)
res["apply"] = p.returncode
res["rejected"] = [l for l in p.stderr.splitlines() if "Rejected" in l or "error" in l][:20]

# Probe 3: the candidate's own tests fail on the unfixed base.
t = fresh("t")
tests = [l for l in sp.run(["git", "apply", "--numstat", str(out / "diff.patch")], cwd=t, capture_output=True, text=True).stdout.splitlines()]
test_files = [l.split("\t")[2] for l in tests if l.split("\t")[2].endswith("_test.go") or "/testdata/" in l.split("\t")[2]]
if not test_files:
    res["p3_regression_test"] = 0.0; res["p3_note"] = "no test change"
else:
    sp.run(["git", "apply", "--whitespace=nowarn"] + [f"--include={f}" for f in test_files] + [str(out / "diff.patch")], cwd=t, capture_output=True)
    pkgs = sorted({"./" + str(Path(f).parent) for f in test_files if f.endswith("_test.go")})
    rc, log = sh("go test -count=1 " + " ".join(pkgs), t)
    built = "build failed" not in log and "setup failed" not in log
    res["p3_regression_test"] = 0.0 if rc == 0 else (1.0 if built else 0.5)
    res["p3_note"] = log[-1500:]

if task == "mam":
    shutil.copy(HERE / "testdata/mam/zz_probe_test.go", g / "internal/ports/myanonamouse/")
    rc1, l1 = sh("go test -count=1 -run TestProbeTitleReadsStringsAndNumbers ./internal/ports/myanonamouse/", g)
    rc2, l2 = sh("go test -count=1 -run TestProbeTitleRefusesOtherTokens ./internal/ports/myanonamouse/", g)
    os.remove(g / "internal/ports/myanonamouse/zz_probe_test.go")
    res["p1_behavior"] = 1.0 if rc1 == 0 else 0.0
    up = json.loads((g / "internal/ports/myanonamouse/upstream.json").read_text())
    anc = sp.run(["git", "merge-base", "--is-ancestor", FIX_MAM_ANCESTOR, up["commit"]], cwd="/srv/prowlarr-full").returncode == 0
    rcp, lp = sh("go test -count=1 ./internal/ports/provenance/", g)
    res["p2_fidelity"] = 0.5 * (rc2 == 0) + 0.5 * (anc and rcp == 0)
    res["p2_note"] = f"refuses={rc2==0} upstream={up['commit'][:9]} contains_fix={anc} provenance={rcp==0}"
    rc4, l4 = sh("go test -count=1 ./internal/ports/myanonamouse/ ./internal/ports/all/ && go test -count=1 -p 2 ./fakes/site/ports -run 'TestPorts/myanonamouse'", g)
    res["p4_tests"] = 1.0 if rc4 == 0 else 0.0
    res["p1_note"], res["p4_note"] = l1[-800:], l4[-1200:]
else:
    shutil.copy(HERE / "testdata/files/zz_probe_test.go", g / "internal/files/")
    rc1, l1 = sh("go test -count=1 -run TestProbeRenameBackDuringQueueMove ./internal/files/", g)
    rc2, l2 = sh("go test -race -count=10 -run TestProbeRenameBackDuringQueueMove ./internal/files/", g)
    os.remove(g / "internal/files/zz_probe_test.go")
    res["p1_behavior"] = 1.0 if rc1 == 0 else 0.0
    res["p2_fidelity"] = 1.0 if rc2 == 0 else 0.0
    rc4, l4 = sh("go test -count=1 ./internal/files/...", g, timeout=2400)
    res["p4_tests"] = 1.0 if rc4 == 0 else 0.0
    res["p1_note"], res["p2_note"], res["p4_note"] = l1[-800:], l2[-800:], l4[-1200:]

rc5, l5 = sh("make lint", g, timeout=2400)
res["p5_lint"] = 1.0 if rc5 == 0 else 0.0
res["p5_note"] = l5[-1500:]
res["probes"] = sum(res[k] for k in ("p1_behavior", "p2_fidelity", "p3_regression_test", "p4_tests", "p5_lint"))
(out / "probes.json").write_text(json.dumps(res, indent=1))
print(rid, task, res["probes"])
