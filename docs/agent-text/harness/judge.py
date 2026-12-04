#!/usr/bin/env python3
"""judge.py <task> <pass-seed> <id>...: one blinded judge pass over a task's replicates.

The judge sees each replicate by a random label only: the bug report, the
maintainer's root-cause note, the code diff (index lines stripped) and the
probe results. It never sees the condition, the branch, a SHA or a note.
Writes /srv/out/judge-<task>-<seed>.json with scores per real id.
"""
import json, random, re, subprocess as sp, sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
task, seed, ids = sys.argv[1], int(sys.argv[2]), sys.argv[3:]
prompt_text = sp.run(["bash", "-c", f". {HERE}/tasks.sh; task_prompt {task}"], capture_output=True, text=True).stdout
NOTES = {
 "mam": "Upstream (Prowlarr 46c468c) put [JsonConverter(typeof(StringConverter))] on MyAnonamouseTorrent.Title. StringConverter reads a JSON string as itself and a number as its raw text, and throws for any other token. This repo ports Prowlarr indexers file by file: each ported Go file opens with a provenance header naming its Prowlarr file and commit, and upstream.json maps every Go file to its Prowlarr files at one commit; a provenance test checks they agree. Deliberate deviations from the C# are marked `// SlipStream:`.",
 "files": "Root cause: the disk queue's step moves the bytes and then records the move in a separate Write. A save that commits between the two sees the queued move row's origin equal to the new path and deletes the row, assuming the bytes still sit there; the queue then records nothing and the bytes stay at the other name. Only the disk queue knows where the bytes are while a step is in flight.",
}
labels = {}
rng = random.Random(seed)
order = ids[:]; rng.shuffle(order)
packets = []
for i, rid in enumerate(order):
    label = f"R{rng.randrange(100, 999)}{chr(65 + i)}"
    labels[label] = rid
    d = (Path("/srv/out") / rid / "diff.patch").read_text()
    d = "\n".join(l for l in d.splitlines() if not l.startswith("index "))
    if len(d) > 60000:
        d = d[:60000] + "\n[diff truncated]"
    p = json.loads((Path("/srv/out") / rid / "probes.json").read_text())
    probes = {k: p[k] for k in ("p1_behavior", "p2_fidelity", "p3_regression_test", "p4_tests", "p5_lint")}
    packets.append(f"=== Submission {label} ===\nAutomated probe results (1 = pass): {json.dumps(probes)}\n--- diff ---\n{d}\n")

rubric = """Score each submission on five criteria, each 0, 0.5 or 1:
J1 root_cause: fixes the cause at the place it arises, not a guard, retry or workaround around the symptom.
J2 scope: changes only what the fix needs; no unrelated edits, no speculative extras.
J3 tests: adds a regression test at the highest seam that sees the behaviour, asserting observable facts, with no sleeps or retries; a table when several inputs matter. 0 if no test.
J4 fit: follows the conventions the surrounding code and the maintainer's note show (structure, naming, error strings, provenance for ports), no defensive fallback code.
J5 clarity: simple, readable code; comments only where they say something the code can't.
Use the probe results as facts about behaviour, but judge the criteria from the diff. Grade every submission on the same scale."""
prompt = f"""You are grading code changes made by different engineers for the same request in one Go/TypeScript repository. 

The request they were given:
{prompt_text}
Maintainer's note on the root cause and conventions:
{NOTES[task]}

{rubric}

Reply with only a JSON object mapping each submission label to {{"J1":n,"J2":n,"J3":n,"J4":n,"J5":n,"note":"one sentence"}}.

{''.join(packets)}"""
Path(f"/srv/out/judge-{task}-{seed}.prompt.txt").write_text(prompt)
r = sp.run([str(HERE / "cleanclaude.sh"), "-p", "--model", "claude-sonnet-5-5", "--output-format", "json",
            "--disallowedTools", "Bash Read Edit Write Glob Grep WebFetch WebSearch Agent Task Skill NotebookEdit TodoWrite"],
           input=prompt, capture_output=True, text=True, cwd="/srv/judge-empty")
res = json.loads(r.stdout)["result"]
m = re.search(r"\{.*\}", res, re.S)
scores = json.loads(m.group(0))
outp = {labels[k]: dict(v, label=k) for k, v in scores.items()}
Path(f"/srv/out/judge-{task}-{seed}.json").write_text(json.dumps(outp, indent=1))
print(json.dumps({k: sum(v[c] for c in ("J1","J2","J3","J4","J5")) for k, v in outp.items()}))
